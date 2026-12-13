package web

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
	"github.com/dhananjay6561/kaya-dukaan/internal/wa"
)

// multi is one number, 919844440001, that owns shop a ("Asha Stores", English) and helps in shop
// b, and a shop c it has nothing to do with.
type multi struct {
	s       *Server
	url     string
	st      *store.Store
	wa      *fakeWA
	a, b, c *store.Shop
	aOwner  *store.Member
	bOwner  *store.Member
	bHelper *store.Member
}

const multiPhone = "919844440001"

func newMulti(t *testing.T) *multi {
	t.Helper()
	ctx := context.Background()
	st := testStore(t)
	w := &fakeWA{}
	w.set(wa.Status{State: "connected", Phone: "919800000999"})
	s, ts := newTestServer(t, w)
	s.Store = st
	s.Agent = &agent.Agent{Store: st, Fallback: nlu.Rules{}, Sender: w}
	s.LoginRequired = true
	m := &multi{s: s, url: ts.URL, st: st, wa: w}
	var err error
	shop := func(phone, name, lang, owner string) (*store.Shop, *store.Member) {
		sh, err := st.CreateShop(ctx, phone)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.FinishOnboarding(ctx, sh.ID, name, owner, lang); err != nil {
			t.Fatal(err)
		}
		o, err := st.Owner(ctx, sh.ID)
		if err != nil {
			t.Fatal(err)
		}
		return sh, o
	}
	m.a, m.aOwner = shop(multiPhone, "Asha Stores", "en", "Asha")
	m.b, m.bOwner = shop("919844440002", "Mehta Kirana", "hi", "Mehta ji")
	m.c, _ = shop("919844440003", "Other Traders", "hi", "Other")
	code, err := st.NewJoinCode(ctx, m.b.ID, &m.bOwner.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, m.bHelper, err = st.Join(ctx, multiPhone, code); err != nil {
		t.Fatal(err)
	}
	// Joining b made it the number's WhatsApp shop; the owner switches back to a there.
	if err := st.SetActive(ctx, multiPhone, m.a.ID); err != nil {
		t.Fatal(err)
	}
	return m
}

// session signs phone in as member of shop, as a verified OTP does, and returns the app's token.
func (m *multi) session(t *testing.T, shopID, memberID int64, phone string) string {
	t.Helper()
	token, hash := newSessionToken()
	if _, err := m.st.CreateSession(context.Background(), shopID, memberID, hash, phone, "app", "Pixel", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	return token
}

func (m *multi) path(format string, args ...any) string { return m.url + fmt.Sprintf(format, args...) }

func (m *multi) whatsAppShop(t *testing.T) int64 {
	t.Helper()
	list, err := m.st.PhoneShops(context.Background(), multiPhone)
	if err != nil || len(list) == 0 {
		t.Fatal(err)
	}
	return list[0].Shop.ID
}

func listShops(t *testing.T, m *multi, token string) []map[string]any {
	t.Helper()
	resp, out := call(t, "GET", m.path("/api/auth/shops"), "", token, nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("shops: %d %v", resp.StatusCode, out)
	}
	var list []map[string]any
	for _, v := range out["shops"].([]any) {
		list = append(list, v.(map[string]any))
	}
	return list
}

func TestOneSignInOpensEveryShopOfTheNumberWithItsOwnRole(t *testing.T) {
	m := newMulti(t)
	tok := m.session(t, m.a.ID, m.aOwner.ID, multiPhone)

	list := listShops(t, m, tok)
	if len(list) != 2 || list[0]["name"] != "Asha Stores" || list[0]["role"] != "owner" || list[0]["whatsapp_active"] != true ||
		list[1]["name"] != "Mehta Kirana" || list[1]["role"] != "helper" || list[1]["whatsapp_active"] != false {
		t.Fatalf("the number's shops: %v", list)
	}
	if strings.Contains(fmt.Sprint(list[1]), "919844440002") {
		t.Fatalf("a helper's list shows the other owner's whole number: %v", list[1])
	}
	if _, arr := callList(t, m.path("/api/shops"), tok); len(arr) != 2 {
		t.Fatalf("/api/shops with login required: %v", arr)
	}

	for _, id := range []int64{m.a.ID, m.b.ID} {
		if resp, out := call(t, "GET", m.path("/api/shops/%d/state", id), "", tok, nil, ""); resp.StatusCode != http.StatusOK {
			t.Fatalf("shop %d: %d %v", id, resp.StatusCode, out)
		}
	}
	if resp, out := call(t, "GET", m.path("/api/shops/%d/state", m.c.ID), "", tok, nil, ""); resp.StatusCode != http.StatusForbidden || out["error"] != "not_your_shop" {
		t.Fatalf("a shop the number is not in: %d %v", resp.StatusCode, out)
	}

	if _, me := call(t, "GET", m.path("/api/me?shop=%d", m.b.ID), "", tok, nil, ""); me["role"] != "helper" || me["shop_name"] != "Mehta Kirana" {
		t.Fatalf("me in the shop it helps: %v", me)
	}
	if _, me := call(t, "GET", m.path("/api/me"), "", tok, nil, ""); me["role"] != "owner" || me["shop_id"] != float64(m.a.ID) {
		t.Fatalf("me without a shop is the one signed in to: %v", me)
	}
	if resp, out := call(t, "GET", m.path("/api/me?shop=%d", m.c.ID), "", tok, nil, ""); resp.StatusCode != http.StatusForbidden || out["error"] != "not_your_shop" {
		t.Fatalf("me in a shop the number is not in: %d %v", resp.StatusCode, out)
	}

	// What only an owner may do follows the role in the shop asked for.
	if resp, _ := call(t, "GET", m.path("/api/shops/%d/members", m.a.ID), "", tok, nil, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("helpers of the shop it owns: %d", resp.StatusCode)
	}
	if resp, out := call(t, "GET", m.path("/api/shops/%d/members", m.b.ID), "", tok, nil, ""); resp.StatusCode != http.StatusForbidden || out["error"] != "owner_only" {
		t.Fatalf("helpers of the shop it only helps: %d %v", resp.StatusCode, out)
	}
	if resp, out := call(t, "POST", m.path("/api/auth/whatsapp/link-code?shop=%d", m.b.ID), "", tok, nil, ""); resp.StatusCode != http.StatusForbidden || out["error"] != "owner_only" {
		t.Fatalf("a link code for the shop it only helps: %d %v", resp.StatusCode, out)
	}

	// Writing in the shop it helps is written as its helper there.
	if resp, out := call(t, "POST", m.path("/api/shops/%d/say", m.b.ID), `{"text":"Ramesh ne 200 udhaar liya"}`, tok, nil, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("say in b: %d %v", resp.StatusCode, out)
	}
	msgs, err := m.st.Messages(context.Background(), m.b.ID, 10)
	byHelper := false
	for _, x := range msgs {
		byHelper = byHelper || x.Role == "owner" && x.MemberID != nil && *x.MemberID == m.bHelper.ID
	}
	if err != nil || !byHelper {
		t.Fatalf("b's chat should say its helper wrote: %+v %v", msgs, err)
	}
}

func TestDashboardAndWhatsAppSwitchOnTheirOwn(t *testing.T) {
	m := newMulti(t)
	tok := m.session(t, m.a.ID, m.aOwner.ID, multiPhone)
	before := m.whatsAppShop(t)
	for _, p := range []string{"/api/shops/%d/state", "/api/me?shop=%d"} {
		if resp, _ := call(t, "GET", m.path(p, m.b.ID), "", tok, nil, ""); resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", p, resp.StatusCode)
		}
	}
	if got := m.whatsAppShop(t); got != before {
		t.Fatalf("opening a shop on the dashboard moved WhatsApp from %d to %d", before, got)
	}
	order := fmt.Sprint(listShops(t, m, tok)[0]["id"], listShops(t, m, tok)[1]["id"])
	if err := m.st.SetActive(context.Background(), multiPhone, m.b.ID); err != nil {
		t.Fatal(err)
	}
	list := listShops(t, m, tok)
	if fmt.Sprint(list[0]["id"], list[1]["id"]) != order || list[1]["whatsapp_active"] != true {
		t.Fatalf("after switching on WhatsApp the list moved or did not mark it: %v", list)
	}
	if _, me := call(t, "GET", m.path("/api/me"), "", tok, nil, ""); me["shop_id"] != float64(m.a.ID) {
		t.Fatalf("switching on WhatsApp moved the dashboard: %v", me)
	}
}

func TestARemovedNumberLosesThatShopAndKeepsItsOthers(t *testing.T) {
	m := newMulti(t)
	ctx := context.Background()
	// Signed in while WhatsApp was in b, the shop it only helps.
	tok := m.session(t, m.b.ID, m.bHelper.ID, multiPhone)
	if err := m.st.RemoveMember(ctx, m.b.ID, m.bHelper.ID); err != nil {
		t.Fatal(err)
	}
	if resp, out := call(t, "GET", m.path("/api/shops/%d/state", m.b.ID), "", tok, nil, ""); resp.StatusCode != http.StatusForbidden || out["error"] != "not_your_shop" {
		t.Fatalf("the shop it was removed from: %d %v", resp.StatusCode, out)
	}
	list := listShops(t, m, tok)
	if len(list) != 1 || list[0]["id"] != float64(m.a.ID) {
		t.Fatalf("the shop it was removed from is still listed: %v", list)
	}
	if resp, _ := call(t, "GET", m.path("/api/shops/%d/state", m.a.ID), "", tok, nil, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("its own shop after being removed from the one it signed in to: %d", resp.StatusCode)
	}
	if _, me := call(t, "GET", m.path("/api/me"), "", tok, nil, ""); me["shop_id"] != float64(m.a.ID) || me["role"] != "owner" {
		t.Fatalf("me falls back to a shop the number is still in: %v", me)
	}

	// A helper with no shop of their own is signed out when removed.
	code, err := m.st.NewJoinCode(ctx, m.c.ID, nil, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, lone, err := m.st.Join(ctx, "919844440009", code)
	if err != nil {
		t.Fatal(err)
	}
	only := m.session(t, m.c.ID, lone.ID, "919844440009")
	if err := m.st.RemoveMember(ctx, m.c.ID, lone.ID); err != nil {
		t.Fatal(err)
	}
	if resp, _ := call(t, "GET", m.path("/api/me"), "", only, nil, ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a number in no shop is still signed in: %d", resp.StatusCode)
	}
}

func TestASuspendedShopIsListedAndOpensButWritesNothing(t *testing.T) {
	m := newMulti(t)
	tok := m.session(t, m.a.ID, m.aOwner.ID, multiPhone)
	if err := m.st.MakeSuspended(context.Background(), m.b.ID); err != nil {
		t.Fatal(err)
	}
	list := listShops(t, m, tok)
	if b := list[1]["billing"].(map[string]any); b["status"] != "suspended" {
		t.Fatalf("the suspended shop should say so in the list: %v", list[1])
	}
	if resp, _ := call(t, "GET", m.path("/api/shops/%d/state", m.b.ID), "", tok, nil, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("a suspended shop's khata, as when signed in to it alone: %d", resp.StatusCode)
	}
	if resp, out := call(t, "POST", m.path("/api/shops/%d/lang", m.b.ID), `{"lang":"en"}`, tok, nil, ""); resp.StatusCode != http.StatusForbidden || out["error"] != "suspended" {
		t.Fatalf("a setting in the suspended shop: %d %v", resp.StatusCode, out)
	}
}

func TestAddingAShopFromTheDashboard(t *testing.T) {
	m := newMulti(t)
	tok := m.session(t, m.a.ID, m.aOwner.ID, multiPhone)
	before := m.whatsAppShop(t)
	add := func(name string) (*http.Response, map[string]any) {
		return call(t, "POST", m.path("/api/auth/shops?shop=%d", m.a.ID), fmt.Sprintf(`{"name":%q}`, name), tok, nil, "")
	}
	resp, out := add("Balaji Kirana")
	if resp.StatusCode != http.StatusCreated || out["name"] != "Balaji Kirana" || out["role"] != "owner" || out["lang"] != "en" || out["owner_name"] != "Asha" || out["onboarded"] != true {
		t.Fatalf("add: %d %v", resp.StatusCode, out)
	}
	id := int64(out["id"].(float64))
	if got := m.whatsAppShop(t); got != before {
		t.Fatalf("adding a shop moved WhatsApp from %d to %d", before, got)
	}
	if resp, _ := call(t, "GET", m.path("/api/shops/%d/state", id), "", tok, nil, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("the same session opens the new shop: %d", resp.StatusCode)
	}
	if resp, _ := call(t, "GET", m.path("/api/shops/%d/members", id), "", tok, nil, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("the number owns the new shop: %d", resp.StatusCode)
	}
	m.wa.mu.Lock()
	texts := append([]string(nil), m.wa.texts...)
	m.wa.mu.Unlock()
	if len(texts) != 1 || !strings.HasPrefix(texts[0], multiPhone+"|🏪 New shop *Balaji Kirana* added!") {
		t.Fatalf("WhatsApp was told %q", texts)
	}

	for _, c := range []struct{ name, code string }{
		{"", "name_empty"}, {"   ", "name_empty"}, {strings.Repeat("x", 61), "name_long"},
		{"<script>", "name_bad"}, {"balaji  kirana", "name_taken"},
	} {
		if resp, out := add(c.name); out["error"] != c.code || resp.StatusCode < 400 {
			t.Errorf("%q: %d %v, want %s", c.name, resp.StatusCode, out, c.code)
		}
	}
	for i := 3; i <= agent.MaxShops; i++ {
		if resp, out := add(fmt.Sprintf("Shop %d", i)); resp.StatusCode != http.StatusCreated {
			t.Fatalf("shop %d: %d %v", i, resp.StatusCode, out)
		}
	}
	if resp, out := add("Sixth Shop"); resp.StatusCode != http.StatusConflict || out["error"] != "too_many_shops" {
		t.Fatalf("a sixth owned shop: %d %v", resp.StatusCode, out)
	}
	_, all := call(t, "GET", m.path("/api/auth/shops"), "", tok, nil, "")
	if all["owned"] != float64(agent.MaxShops) || all["max_owned"] != float64(agent.MaxShops) || len(all["shops"].([]any)) != agent.MaxShops+1 {
		t.Fatalf("after the limit: %v", all)
	}
	// Every refused try above counted, so the next ones are slowed down.
	for range 2 {
		resp, out = add("Seventh Shop")
	}
	if resp.StatusCode != http.StatusTooManyRequests || out["error"] != "too_many" {
		t.Fatalf("adding again and again: %d %v", resp.StatusCode, out)
	}
}

func TestAHelperOnlyNumberAddsAShopOfItsOwn(t *testing.T) {
	m := newMulti(t)
	ctx := context.Background()
	code, err := m.st.NewJoinCode(ctx, m.c.ID, nil, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, h, err := m.st.Join(ctx, "919844440008", code)
	if err != nil {
		t.Fatal(err)
	}
	tok := m.session(t, m.c.ID, h.ID, "919844440008")
	resp, out := call(t, "POST", m.path("/api/auth/shops?shop=%d", m.c.ID), `{"name":"Ravi Stores"}`, tok, nil, "")
	if resp.StatusCode != http.StatusCreated || out["role"] != "owner" || out["lang"] != "hi" {
		t.Fatalf("a helper adding their own shop: %d %v", resp.StatusCode, out)
	}
	if resp, _ := call(t, "GET", m.path("/api/shops/%d/members", m.c.ID), "", tok, nil, ""); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("owning a shop made them an owner in the shop they help: %d", resp.StatusCode)
	}
}

func TestDevicesAndSignOutWorkAcrossShops(t *testing.T) {
	m := newMulti(t)
	mine := m.session(t, m.a.ID, m.aOwner.ID, multiPhone)
	bOwner := m.session(t, m.b.ID, m.bOwner.ID, "919844440002")

	// b's owner sees the number's device, though it signed in to a, as b's helper.
	_, list := callList(t, m.path("/api/auth/sessions"), bOwner)
	var helperSession float64
	for _, v := range list {
		if v["role"] == "helper" {
			helperSession = v["id"].(float64)
		}
	}
	if len(list) != 2 || helperSession == 0 {
		t.Fatalf("b's owner's devices: %v", list)
	}
	// As a helper in b, the number sees only its own device there.
	if _, own := callList(t, m.path("/api/auth/sessions?shop=%d", m.b.ID), mine); len(own) != 1 || own[0]["current"] != true || own[0]["role"] != "helper" {
		t.Fatalf("the number's devices in b: %v", own)
	}
	if resp, _ := call(t, "DELETE", m.path("/api/auth/sessions/%d", int64(helperSession)), "", bOwner, nil, ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("b's owner signing out the helper's lost phone: %d", resp.StatusCode)
	}
	if resp, _ := call(t, "GET", m.path("/api/me"), "", mine, nil, ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a signed-out device still opens a shop: %d", resp.StatusCode)
	}
}

func TestAStreamHearsEveryShopOfTheNumberAndNoOther(t *testing.T) {
	m := newMulti(t)
	tok := m.session(t, m.a.ID, m.aOwner.ID, multiPhone)
	ev := openStreamBearer(t, m.path("/api/events"), tok)
	got := map[float64]bool{}
	deadline := time.After(5 * time.Second)
	for !got[float64(m.a.ID)] || !got[float64(m.b.ID)] {
		m.s.Notify(m.c.ID)
		m.s.Notify(m.a.ID)
		m.s.Notify(m.b.ID)
		select {
		case e := <-ev.events:
			if e["type"] == "shop" {
				if e["shop_id"] == float64(m.c.ID) {
					t.Fatalf("heard a shop the number is not in: %v", e)
				}
				got[e["shop_id"].(float64)] = true
			}
		case <-deadline:
			t.Fatalf("heard only %v", got)
		}
	}
}

func TestAnAppOnAnyOfTheNumbersShopsRegistersItsPushToken(t *testing.T) {
	m := newMulti(t)
	token := m.session(t, m.a.ID, m.aOwner.ID, multiPhone)
	for _, id := range []int64{m.a.ID, m.b.ID} {
		body := fmt.Sprintf(`{"token":"asha-phone","shop_id":%d}`, id)
		if resp, out := call(t, "POST", m.path("/api/push/token"), body, token, nil, ""); resp.StatusCode != http.StatusNoContent {
			t.Fatalf("open in shop %d: %d %v", id, resp.StatusCode, out)
		}
	}
	body := fmt.Sprintf(`{"token":"asha-phone","shop_id":%d}`, m.c.ID)
	if resp, out := call(t, "POST", m.path("/api/push/token"), body, token, nil, ""); resp.StatusCode != http.StatusForbidden || out["error"] != "not_your_shop" {
		t.Fatalf("a shop the number is not in: %d %v", resp.StatusCode, out)
	}
	if got := phoneTokens(t, m.st, m.c.ID); len(got) != 0 {
		t.Fatalf("shop c hears the phone: %v", got)
	}
	if got := phoneTokens(t, m.st, m.a.ID); !slices.Equal(got, []string{"asha-phone"}) {
		t.Fatalf("shop a: %v", got)
	}
}
