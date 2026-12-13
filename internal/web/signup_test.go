package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
	"github.com/dhananjay6561/kaya-dukaan/internal/wa"
)

const kayaPhone = "919800000001"

func (f *fakeWA) sentTo(phone string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, m := range f.texts {
		if p, text, _ := strings.Cut(m, "|"); p == phone {
			out = append(out, text)
		}
	}
	return out
}

var sentCode = regexp.MustCompile(`\*(\d{6})\*`)

// otpServer is a server with Kaya's WhatsApp connected and a database.
func otpServer(t *testing.T) (*Server, string, *fakeWA, *store.Store) {
	t.Helper()
	st := testStore(t)
	f := &fakeWA{status: wa.Status{State: "connected", Phone: kayaPhone}}
	s, ts := newTestServer(t, f)
	s.Store = st
	s.Agent = &agent.Agent{Store: st, Fallback: nlu.Rules{}, Sender: f}
	return s, ts.URL, f, st
}

// codeFor asks for a code for phone and reads it from the WhatsApp message Kaya sent.
func codeFor(t *testing.T, url string, f *fakeWA, phone, lang string) string {
	t.Helper()
	resp, out := call(t, "POST", url+"/api/auth/otp/start", `{"phone":"`+phone+`","lang":"`+lang+`"}`, "", nil, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("start %s: %d %v", phone, resp.StatusCode, out)
	}
	p, _ := agent.SignupPhone(phone)
	sent := f.sentTo(p)
	if len(sent) == 0 {
		t.Fatalf("nothing sent to %s", p)
	}
	m := sentCode.FindStringSubmatch(sent[len(sent)-1])
	if m == nil {
		t.Fatalf("no code in %q", sent[len(sent)-1])
	}
	return m[1]
}

func TestOTPStartNeedsKayasWhatsApp(t *testing.T) {
	s, ts := newTestServer(t, nil)
	s.Agent = &agent.Agent{}
	if resp, out := call(t, "POST", ts.URL+"/api/auth/otp/start", `{"phone":"9198000000 42"}`, "", nil, ""); resp.StatusCode != http.StatusServiceUnavailable || out["error"] != "whatsapp_off" {
		t.Fatalf("no whatsapp: %d %v", resp.StatusCode, out)
	}
	f := &fakeWA{status: wa.Status{State: "qr"}}
	s, ts = newTestServer(t, f)
	s.Agent = &agent.Agent{}
	if resp, out := call(t, "POST", ts.URL+"/api/auth/otp/start", `{"phone":"919800000042"}`, "", nil, ""); resp.StatusCode != http.StatusServiceUnavailable || out["error"] != "whatsapp_off" {
		t.Fatalf("whatsapp not linked: %d %v", resp.StatusCode, out)
	}
	if len(f.texts) != 0 {
		t.Fatalf("sent %v", f.texts)
	}
}

func TestOTPStartSendsTheCodeOnWhatsAppAndNotInTheAnswer(t *testing.T) {
	_, url, f, _ := otpServer(t)
	resp, out := call(t, "POST", url+"/api/auth/otp/start", `{"phone":"+91 98000 00043","lang":"en"}`, "", nil, "")
	if resp.StatusCode != http.StatusOK || out["sent"] != true || out["phone"] != "919800000043" || out["resend_after"] != float64(60) || out["expires_at"] == nil {
		t.Fatalf("start: %d %v", resp.StatusCode, out)
	}
	sent := f.sentTo("919800000043")
	if len(sent) != 1 || !strings.Contains(sent[0], "Kaya Dukaan code") || strings.Contains(sent[0], "http") {
		t.Fatalf("sent %q", sent)
	}
	code := sentCode.FindStringSubmatch(sent[0])[1]
	if strings.Contains(fmt.Sprint(out), code) {
		t.Fatalf("the answer carries the code: %v", out)
	}
	resp, out = call(t, "POST", url+"/api/auth/otp/start", `{"phone":"9800000043"}`, "", nil, "")
	if resp.StatusCode != http.StatusTooManyRequests || out["error"] != "wait" || out["retry_after"].(float64) < 1 || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("again at once: %d %v", resp.StatusCode, out)
	}
	for _, body := range []string{`{"phone":"12345"}`, `not json`, `{"phone":"9198000000` + strings.Repeat("4", 2<<10) + `"}`} {
		if resp, out := call(t, "POST", url+"/api/auth/otp/start", body, "", nil, ""); resp.StatusCode != http.StatusBadRequest || out["error"] != "bad_phone" {
			t.Fatalf("%.30q: %d %v", body, resp.StatusCode, out)
		}
	}
}

// The answer is the same for a number with a shop and one without, so it never tells which.
func TestOTPStartAnswersTheSameForAKnownNumber(t *testing.T) {
	_, url, _, st := otpServer(t)
	if _, err := st.CreateShop(context.Background(), "919800000044"); err != nil {
		t.Fatal(err)
	}
	shape := func(phone string) string {
		resp, out := call(t, "POST", url+"/api/auth/otp/start", `{"phone":"`+phone+`"}`, "", nil, "")
		delete(out, "phone")
		delete(out, "expires_at")
		keys := make([]string, 0, len(out))
		for k, v := range out {
			keys = append(keys, fmt.Sprint(k, "=", v))
		}
		sort.Strings(keys)
		return fmt.Sprint(resp.StatusCode, keys)
	}
	if known, unknown := shape("919800000044"), shape("919800000045"); known != unknown {
		t.Fatalf("known %s, unknown %s", known, unknown)
	}
	if known, unknown := shape("919800000044"), shape("919800000045"); known != unknown {
		t.Fatalf("asked again: known %s, unknown %s", known, unknown)
	}
}

func TestACodeWhatsAppCouldNotSendIsDropped(t *testing.T) {
	_, url, f, _ := otpServer(t)
	f.sendErr = errors.New("offline")
	if resp, out := call(t, "POST", url+"/api/auth/otp/start", `{"phone":"919800000046"}`, "", nil, ""); resp.StatusCode != http.StatusServiceUnavailable || out["error"] != "send_failed" {
		t.Fatalf("send failed: %d %v", resp.StatusCode, out)
	}
	for _, c := range []string{"000000", "123456"} {
		if resp, out := call(t, "POST", url+"/api/auth/otp/verify", `{"phone":"919800000046","code":"`+c+`","client":"app"}`, "", nil, ""); resp.StatusCode != http.StatusGone || out["error"] != "code_expired" {
			t.Fatalf("after a failed send: %d %v", resp.StatusCode, out)
		}
	}
}

func TestOneClientGetsTenCodesAnHour(t *testing.T) {
	_, url, _, _ := otpServer(t)
	for i := range codesPerClient {
		if resp, out := call(t, "POST", url+"/api/auth/otp/start", fmt.Sprintf(`{"phone":"9198000001%02d"}`, i), "", nil, ""); resp.StatusCode != http.StatusOK {
			t.Fatalf("code %d: %d %v", i+1, resp.StatusCode, out)
		}
	}
	if resp, out := call(t, "POST", url+"/api/auth/otp/start", `{"phone":"919800000199"}`, "", nil, ""); resp.StatusCode != http.StatusTooManyRequests || out["error"] != "too_many" {
		t.Fatalf("one code too many: %d %v", resp.StatusCode, out)
	}
}

func TestVerifySignsUpANewNumberAndGivesTheAppASessionOnce(t *testing.T) {
	_, url, f, st := otpServer(t)
	code := codeFor(t, url, f, "9800000047", "en")
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	body := func(c string) string {
		return `{"phone":"919800000047","code":"` + c + `","client":"app","device":"Pixel 7"}`
	}
	if resp, out := call(t, "POST", url+"/api/auth/otp/verify", body(wrong), "", nil, ""); resp.StatusCode != http.StatusBadRequest || out["error"] != "wrong_code" || out["tries_left"] != float64(4) {
		t.Fatalf("wrong code: %d %v", resp.StatusCode, out)
	}
	if resp, out := call(t, "POST", url+"/api/auth/otp/verify", body("12"), "", nil, ""); resp.StatusCode != http.StatusBadRequest || out["error"] != "bad_code" {
		t.Fatalf("short code: %d %v", resp.StatusCode, out)
	}
	resp, out := call(t, "POST", url+"/api/auth/otp/verify", body(code), "", nil, "")
	session, _ := out["session"].(string)
	if resp.StatusCode != http.StatusOK || out["signed_in"] != true || out["new"] != true || out["role"] != "owner" || session == "" || len(resp.Cookies()) != 0 {
		t.Fatalf("right code: %d %v", resp.StatusCode, out)
	}
	shop, _, err := st.MemberByPhone(context.Background(), "919800000047")
	if err != nil || shop == nil || out["shop_id"] != float64(shop.ID) || shop.Lang != "en" {
		t.Fatalf("the new shop: %+v, %v", shop, err)
	}
	resp, me := call(t, "GET", url+"/api/me", "", session, nil, "")
	if resp.StatusCode != http.StatusOK || me["shop_id"] != out["shop_id"] || me["whatsapp_chatted"] != false || me["whatsapp_linked"] != "" {
		t.Fatalf("me: %d %v", resp.StatusCode, me)
	}
	if resp, again := call(t, "POST", url+"/api/auth/otp/verify", body(code), "", nil, ""); resp.StatusCode != http.StatusGone || again["session"] != nil {
		t.Fatalf("the code used twice: %d %v", resp.StatusCode, again)
	}
	resp, list := callList(t, url+"/api/auth/sessions", session)
	if resp.StatusCode != http.StatusOK || len(list) != 1 || list[0]["device"] != "Pixel 7" || list[0]["client"] != "app" {
		t.Fatalf("sessions: %d %v", resp.StatusCode, list)
	}
	for _, b := range []string{`{"phone":"919800000047","code":"123456"}`, `{"phone":"919800000047","code":"123456","client":"tv"}`} {
		if resp, out := call(t, "POST", url+"/api/auth/otp/verify", b, "", nil, ""); resp.StatusCode != http.StatusBadRequest || out["error"] != "bad_client" {
			t.Fatalf("%s: %d %v", b, resp.StatusCode, out)
		}
	}
}

func TestVerifySignsAKnownNumberInToItsShop(t *testing.T) {
	_, url, f, st := otpServer(t)
	x := twoShops(t, st)
	code := codeFor(t, url, f, x.a.Phone, "hi")
	resp, out := call(t, "POST", url+"/api/auth/otp/verify", `{"phone":"`+x.a.Phone+`","code":"`+code+`","client":"app"}`, "", nil, "")
	if resp.StatusCode != http.StatusOK || out["new"] != false || out["shop_id"] != float64(x.a.ID) || out["member_id"] != float64(x.aOwner.ID) {
		t.Fatalf("known owner: %d %v", resp.StatusCode, out)
	}
	code = codeFor(t, url, f, "919833330012", "hi")
	resp, out = call(t, "POST", url+"/api/auth/otp/verify", `{"phone":"919833330012","code":"`+code+`","client":"app"}`, "", nil, "")
	if resp.StatusCode != http.StatusOK || out["new"] != false || out["role"] != "helper" || out["member_id"] != float64(x.aHelper.ID) {
		t.Fatalf("known helper: %d %v", resp.StatusCode, out)
	}
	if n, err := st.Shops(context.Background()); err != nil || len(n) != 2 {
		t.Fatalf("shops: %d, %v", len(n), err)
	}
}

func TestTheWebsiteGetsACookieOnlyOnItsOwnPage(t *testing.T) {
	_, url, f, _ := otpServer(t)
	code := codeFor(t, url, f, "919800000048", "hi")
	body := `{"phone":"919800000048","code":"` + code + `","client":"web"}`
	if resp, got := call(t, "POST", url+"/api/auth/otp/verify", body, "", nil, "https://evil.example"); resp.StatusCode != http.StatusForbidden || got["error"] != "cross_site" {
		t.Fatalf("another site: %d %v", resp.StatusCode, got)
	}
	resp, got := call(t, "POST", url+"/api/auth/otp/verify", body, "", nil, url)
	var cookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == userCookie {
			cookie = c
		}
	}
	if got["signed_in"] != true || got["session"] != nil || cookie == nil || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("own page: %v cookie %+v", got, cookie)
	}
	if resp, me := call(t, "GET", url+"/api/me", "", "", cookie, ""); resp.StatusCode != http.StatusOK || me["role"] != "owner" {
		t.Fatalf("me by cookie: %d %v", resp.StatusCode, me)
	}
	resp, _ = call(t, "POST", url+"/api/auth/logout", "", "", cookie, url)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout: %d", resp.StatusCode)
	}
	if resp, _ := call(t, "GET", url+"/api/me", "", "", cookie, ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("me after logout: %d", resp.StatusCode)
	}
}

func TestFiveWrongCodesLockTheCode(t *testing.T) {
	_, url, f, _ := otpServer(t)
	code := codeFor(t, url, f, "919800000049", "hi")
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	verify := func(c string) (*http.Response, map[string]any) {
		return call(t, "POST", url+"/api/auth/otp/verify", `{"phone":"919800000049","code":"`+c+`","client":"app"}`, "", nil, "")
	}
	for range 4 {
		verify(wrong)
	}
	if resp, out := verify(wrong); resp.StatusCode != http.StatusTooManyRequests || out["error"] != "too_many_tries" {
		t.Fatalf("fifth wrong code: %d %v", resp.StatusCode, out)
	}
	if resp, out := verify(code); resp.StatusCode != http.StatusGone {
		t.Fatalf("the right code after the lock: %d %v", resp.StatusCode, out)
	}
}

func TestOneClientTriesThirtyCodesAnHour(t *testing.T) {
	_, url, _, _ := otpServer(t)
	for i := range verifysPerClient {
		if resp, out := call(t, "POST", url+"/api/auth/otp/verify", fmt.Sprintf(`{"phone":"9198000002%02d","code":"123456","client":"app"}`, i), "", nil, ""); resp.StatusCode != http.StatusGone {
			t.Fatalf("try %d: %d %v", i+1, resp.StatusCode, out)
		}
	}
	if resp, out := call(t, "POST", url+"/api/auth/otp/verify", `{"phone":"919800000299","code":"123456","client":"app"}`, "", nil, ""); resp.StatusCode != http.StatusTooManyRequests || out["error"] != "too_many" {
		t.Fatalf("one try too many: %d %v", resp.StatusCode, out)
	}
}

func TestTheOldSendTheCodeToKayaRoutesAreGone(t *testing.T) {
	_, url, _, _ := otpServer(t)
	for _, path := range []string{"/api/auth/whatsapp/start", "/api/auth/whatsapp/status"} {
		if resp, _ := call(t, "POST", url+path, `{"phone":"919800000050"}`, "", nil, ""); resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("%s: %d", path, resp.StatusCode)
		}
	}
}

func TestOnlyTheOwnerGetsALinkCode(t *testing.T) {
	_, url, f, st := otpServer(t)
	x := twoShops(t, st)
	if err := st.SetLang(context.Background(), x.a.ID, "en"); err != nil {
		t.Fatal(err)
	}
	owner := signIn(t, st, x.a.ID, x.aOwner.ID, "app")
	resp, out := call(t, "POST", url+"/api/auth/whatsapp/link-code", "", owner, nil, "")
	code, _ := out["code"].(string)
	if resp.StatusCode != http.StatusOK || !regexp.MustCompile(`^KAYA-[A-Z0-9]{6}$`).MatchString(code) || out["kaya_number"] != kayaPhone {
		t.Fatalf("owner: %d %v", resp.StatusCode, out)
	}
	if out["message"] != "Hi Kaya 🙏 My link code: "+code || !strings.HasPrefix(out["wa_link"].(string), "https://wa.me/"+kayaPhone+"?text=Hi%20Kaya") || !strings.Contains(out["wa_link"].(string), code) {
		t.Fatalf("message %q link %q", out["message"], out["wa_link"])
	}
	if qr, _ := out["wa_qr"].(string); !strings.HasPrefix(qr, "data:image/png;base64,") {
		t.Fatalf("wa_qr %.40q", qr)
	}
	helper := signIn(t, st, x.a.ID, x.aHelper.ID, "app")
	for _, c := range []struct{ method, path string }{{"POST", "/api/auth/whatsapp/link-code"}, {"DELETE", "/api/auth/whatsapp/link"}} {
		if resp, out := call(t, c.method, url+c.path, "", helper, nil, ""); resp.StatusCode != http.StatusForbidden || out["error"] != "owner_only" {
			t.Fatalf("helper %s: %d %v", c.path, resp.StatusCode, out)
		}
	}
	if resp, _ := call(t, "POST", url+"/api/auth/whatsapp/link-code", "", "", nil, ""); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("signed out: %d", resp.StatusCode)
	}
	f.set(wa.Status{State: "qr"})
	if resp, out := call(t, "POST", url+"/api/auth/whatsapp/link-code", "", owner, nil, ""); resp.StatusCode != http.StatusServiceUnavailable || out["error"] != "whatsapp_off" {
		t.Fatalf("whatsapp off: %d %v", resp.StatusCode, out)
	}
}

func TestTheOwnerUnlinksTheLinkedWhatsApp(t *testing.T) {
	_, url, f, st := otpServer(t)
	x := twoShops(t, st)
	owner := signIn(t, st, x.a.ID, x.aOwner.ID, "app")
	if resp, out := call(t, "DELETE", url+"/api/auth/whatsapp/link", "", owner, nil, ""); resp.StatusCode != http.StatusNotFound || out["error"] != "not_linked" {
		t.Fatalf("nothing linked: %d %v", resp.StatusCode, out)
	}
	if _, err := st.LinkWhatsApp(context.Background(), x.a.ID, x.aOwner.ID, "919800000051"); err != nil {
		t.Fatal(err)
	}
	if _, me := call(t, "GET", url+"/api/me", "", owner, nil, ""); me["whatsapp_linked"] != "0051" {
		t.Fatalf("me: %v", me)
	}
	if resp, _ := call(t, "DELETE", url+"/api/auth/whatsapp/link", "", owner, nil, ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("unlink: %d", resp.StatusCode)
	}
	if got := f.sentTo("919800000051"); len(got) != 1 || !strings.Contains(got[0], "no longer linked") && !strings.Contains(got[0], "जुड़ा नहीं") {
		t.Fatalf("notice to the unlinked number: %q", got)
	}
	if _, me := call(t, "GET", url+"/api/me", "", owner, nil, ""); me["whatsapp_linked"] != "" {
		t.Fatalf("me after unlinking: %v", me)
	}
	if shop, _, _ := st.MemberByPhone(context.Background(), "919800000051"); shop != nil {
		t.Fatalf("the unlinked number still finds %+v", shop)
	}
}

func TestVerifyAsksToLinkWhatsAppOnlyForAShopWithNone(t *testing.T) {
	_, url, f, st := otpServer(t)
	ctx := context.Background()
	x := twoShops(t, st)
	if _, err := st.AddMessage(ctx, x.b.ID, store.Message{Role: "owner", Text: "namaste", Source: "whatsapp"}); err != nil {
		t.Fatal(err)
	}
	linked, err := st.CreateShop(ctx, "919800000061")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := st.Owner(ctx, linked.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.LinkWhatsApp(ctx, linked.ID, owner.ID, "919800000062"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, phone string
		link        bool
	}{
		{"a new shop", "919800000048", true},
		{"an owner who never chatted or linked", x.a.Phone, true},
		{"an owner whose shop chatted on WhatsApp", x.b.Phone, false},
		{"an owner with a linked WhatsApp", "919800000061", false},
		{"a helper", "919833330012", false},
	} {
		code := codeFor(t, url, f, c.phone, "hi")
		resp, out := call(t, "POST", url+"/api/auth/otp/verify", `{"phone":"`+c.phone+`","code":"`+code+`","client":"app"}`, "", nil, "")
		if resp.StatusCode != http.StatusOK || out["link_whatsapp"] != c.link {
			t.Errorf("%s: %d %v", c.name, resp.StatusCode, out)
		}
	}
}
