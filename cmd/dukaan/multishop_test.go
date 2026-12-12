package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/billing"
	"github.com/dhananjay6561/kaya-dukaan/internal/groq"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
	"github.com/dhananjay6561/kaya-dukaan/internal/wa"
)

func (h *hub) balance(shopID int64, name string) int64 {
	h.t.Helper()
	list, err := h.st.Customers(context.Background(), shopID)
	if err != nil {
		h.t.Fatal(err)
	}
	for _, c := range list {
		if strings.HasPrefix(c.Name, name) {
			return c.Balance
		}
	}
	return 0
}

func (h *hub) phoneShops(phone string) []store.Membership {
	h.t.Helper()
	list, err := h.st.PhoneShops(context.Background(), phone)
	if err != nil {
		h.t.Fatal(err)
	}
	return list
}

// secondShop opens another shop for an owner on the same number, the way they would on WhatsApp.
func (h *hub) secondShop(phone, name string) int64 {
	h.t.Helper()
	h.expect(phone, "Nayi dukaan jodo", "*[नई दुकान]* नई दुकान का नाम बोलिए।")
	h.expect(phone, name, "*["+name+"]* "+name, "ठीक है Sharma ji")
	return h.phoneShops(phone)[0].Shop.ID
}

func TestAnOwnerRunsTwoShopsOnOneNumber(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	if got := h.send(ownerA, "Ramesh ne 500 udhaar liya"); strings.HasPrefix(got, "*[") {
		t.Fatalf("a number with one shop got a label: %q", got)
	}
	shopB := h.secondShop(ownerA, "Balaji General Store")
	if shopB == shopA {
		t.Fatal("no second shop was made")
	}
	b, err := h.st.Shop(context.Background(), shopB)
	if err != nil || !b.Onboarded || b.OwnerName != "Sharma ji" || b.Phone != ownerA || b.Billing.Status != billing.Trial {
		t.Fatalf("the second shop after setup: %+v (err %v)", b, err)
	}

	h.expect(ownerA, "Ramesh ne 200 udhaar liya", "*[Balaji General Store]*", "₹200")
	h.expect(ownerA, "Shree Ganesh pe chalo", "*[Shree Ganesh Kirana]* अब Shree Ganesh Kirana का खाता खुला है।")
	h.expect(ownerA, "Suresh ne 50 udhaar liya", "*[Shree Ganesh Kirana]* Suresh नया ग्राहक है।")
	h.expect(ownerA, "haan", "*[Shree Ganesh Kirana]*", "₹50")
	h.expect(ownerA, "Balaji mein Ramesh ne 100 diye", "*[Balaji General Store]*", "₹100")
	h.expect(ownerA, "meri dukaanein", "*[Balaji General Store]* आपकी दुकानें: Balaji General Store, Shree Ganesh Kirana। अभी Balaji General Store खुली है।")
	h.expect(ownerA, "dukaan badlo", "*[Shree Ganesh Kirana]* अब Shree Ganesh Kirana का खाता खुला है।")
	h.expect(ownerA, "Shree Ganesh pe chalo", "आप अभी Shree Ganesh Kirana में ही हैं।")

	for shop, want := range map[int64]map[string]int64{shopA: {"Ramesh": 500, "Suresh": 50}, shopB: {"Ramesh": 100, "Suresh": 0}} {
		for name, owes := range want {
			if got := h.balance(shop, name); got != owes {
				t.Errorf("shop %d: %s owes %d, want %d", shop, name, got, owes)
			}
		}
	}
	msgs, err := h.st.Messages(context.Background(), shopB, 100)
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	for _, m := range msgs {
		if m.Role == "owner" {
			said = append(said, m.Text)
		}
	}
	if strings.Join(said, "|") != "Nayi dukaan jodo|Balaji General Store|Ramesh ne 200 udhaar liya|Balaji mein Ramesh ne 100 diye|meri dukaanein" {
		t.Fatalf("shop B's chat has %q", said)
	}
}

func TestANewShopWaitsForItsSetupAndStopsAtFive(t *testing.T) {
	h := newHub(t)
	h.openShop(ownerA, "Shree Ganesh Kirana")
	h.expect(ownerA, "Nayi dukaan jodo", "नई दुकान का नाम बोलिए।")
	h.expect(ownerA, "Shree Ganesh pe chalo", "*[Shree Ganesh Kirana]* अब Shree Ganesh Kirana का खाता खुला है।")
	h.expect(ownerA, "ek aur dukaan kholni hai", "*[नई दुकान]* एक नई दुकान का सेटअप बाकी है। उसका नाम बोलिए।")
	if n := len(h.phoneShops(ownerA)); n != 2 {
		t.Fatalf("asking again during setup made %d shops", n)
	}
	h.expect(ownerA, "Verma Stores", "*[Verma Stores]*", "ठीक है Sharma ji")
	for _, name := range []string{"Gupta Kirana", "Laxmi Bhandar", "Om Provision Store"} {
		h.secondShop(ownerA, name)
	}
	h.expect(ownerA, "Nayi dukaan jodo", "एक नंबर पर 5 दुकानें तक हो सकती हैं।")
	if n := len(h.phoneShops(ownerA)); n != 5 {
		t.Fatalf("%d shops after the cap", n)
	}
}

func TestShopCommandsDuringANewShopsSetupAreNotItsName(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.expect(ownerA, "Nayi dukaan jodo", "नई दुकान का नाम बोलिए।")
	h.expect(ownerA, "nayi dukaan jodo", "*[नई दुकान]* एक नई दुकान का सेटअप बाकी है। उसका नाम बोलिए।")
	h.expect(ownerA, "meri dukaanein", "*[नई दुकान]* आपकी दुकानें: नई दुकान, Shree Ganesh Kirana। अभी नई दुकान खुली है।")
	h.expect(ownerA, "Shree Ganesh mein Ramesh ne 100 diye", "*[Shree Ganesh Kirana]*", "₹100")
	h.expect(ownerA, "dukaan badlo", "*[नई दुकान]* एक नई दुकान का सेटअप बाकी है। उसका नाम बोलिए।")
	h.expect(ownerA, "dusri dukaan pe chalo", "*[Shree Ganesh Kirana]* अब Shree Ganesh Kirana का खाता खुला है।")
	shops := h.phoneShops(ownerA)
	if len(shops) != 2 || shops[0].Shop.ID != shopA || shops[1].Shop.Name != "" {
		t.Fatalf("after the commands: %+v, %+v; want the new shop still unnamed", shops[0].Shop, shops[1].Shop)
	}
}

func TestASuspendedShopsOwnerCanStillSwitch(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.secondShop(ownerA, "Balaji General Store")
	h.expect(ownerA, "Shree Ganesh pe chalo", "अब Shree Ganesh Kirana का खाता खुला है।")
	if err := h.st.MakeSuspended(context.Background(), shopA); err != nil {
		t.Fatal(err)
	}
	h.expect(ownerA, "Ramesh ne 200 udhaar liya", "*[Shree Ganesh Kirana]* सर्विस अभी बंद है")
	h.expect(ownerA, "Balaji pe chalo", "*[Balaji General Store]* अब Balaji General Store का खाता खुला है।")
	h.expect(ownerA, "Ramesh ne 200 udhaar liya", "*[Balaji General Store]*", "₹200")
	if got := h.balance(shopA, "Ramesh"); got != 0 {
		t.Fatalf("the suspended shop wrote %d", got)
	}
	// The off line was already said, so naming the suspended shop again is answered with silence.
	if got := h.send(ownerA, "Shree Ganesh mein Suresh ne 100 diye"); got != "" {
		t.Fatalf("the suspended shop answered again: %q", got)
	}
	if got := h.balance(shopA, "Suresh"); got != 0 {
		t.Fatalf("a message routed to the suspended shop wrote %d", got)
	}
	if shop, _ := h.whoIs(ownerA); shop.ID != shopA {
		t.Fatalf("naming the suspended shop left the number in %d", shop.ID)
	}
}

func TestAHelperInTwoShops(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	shopB := h.openShop(ownerB, "Balaji Stores")
	h.addHelper(ownerA, helperA)
	h.expect(helperA, h.code(ownerB), "*[Balaji Stores]*", "Balaji Stores में हेल्पर हैं", "Shree Ganesh Kirana पे चलो")
	if got := h.wa.to(ownerB); len(got) != 1 || got[0] != "98xxxx12 अब आपकी दुकान में हेल्पर है।" {
		t.Fatalf("shop B's owner, with one shop, was told %q", got)
	}
	h.expect(helperA, "Ramesh ne 200 udhaar liya", "*[Balaji Stores]*", "₹200")
	h.expect(helperA, "Shree Ganesh Kirana mein Ramesh ne 300 udhaar liya", "*[Shree Ganesh Kirana]*", "₹300")
	h.expect(helperA, "Aaj ka hisaab", "*[Shree Ganesh Kirana]* ये सिर्फ़ मालिक कर सकते हैं।")
	h.expect(helperA, "nayi dukaan jodo", "*[नई दुकान]* नई दुकान का नाम बोलिए।")
	h.expect(helperA, "Raju Kirana", "*[Raju Kirana]*", "आपको क्या बुलाऊँ")
	if got := h.balance(shopA, "Ramesh"); got != 300 {
		t.Fatalf("shop A: Ramesh owes %d", got)
	}
	if got := h.balance(shopB, "Ramesh"); got != 200 {
		t.Fatalf("shop B: Ramesh owes %d", got)
	}
}

func TestAVoiceNoteGoesToTheShopItNames(t *testing.T) {
	h := newHub(t)
	var heard atomic.Value
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"text": heard.Load(), "language": "hindi"})
	}))
	defer fake.Close()
	old := groq.BaseURL
	groq.BaseURL = fake.URL
	defer func() { groq.BaseURL = old }()
	h.srv.Groq = groq.New("test-key", "whisper-large-v3-turbo", "test-model")

	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	shopB := h.secondShop(ownerA, "Balaji General Store")
	h.expect(ownerA, "Ramesh ne 200 udhaar liya", "₹200")
	h.expect(ownerA, "Shree Ganesh pe chalo", "अब Shree Ganesh Kirana का खाता खुला है।")
	voice := func(said string) string {
		t.Helper()
		heard.Store(said)
		out, err := handleWhatsApp(context.Background(), h.srv, h.ag, h.st, "", wa.Incoming{Phone: ownerA, Audio: []byte("OggS fake voice note"), AudioMime: "audio/ogg"})
		if err != nil || out == nil {
			t.Fatalf("%q: %v, %v", said, out, err)
		}
		return out.Text
	}

	if got := voice("Balaji mein Ramesh ne 100 diye"); !strings.HasPrefix(got, "🎙️ Balaji mein Ramesh ne 100 diye\n\n*[Balaji General Store]*") {
		t.Fatalf("the routed voice note got %q", got)
	}
	if got := h.balance(shopB, "Ramesh"); got != 100 {
		t.Fatalf("shop B: Ramesh owes %d, want 100", got)
	}
	if got := voice("Shree Ganesh pe chalo"); got != "🎙️ Shree Ganesh pe chalo\n\n*[Shree Ganesh Kirana]* अब Shree Ganesh Kirana का खाता खुला है।" {
		t.Fatalf("the spoken switch got %q", got)
	}
	var inA, inB int
	if err := h.pool.QueryRow(context.Background(), `SELECT count(*) FILTER (WHERE shop_id = $1), count(*) FILTER (WHERE shop_id = $2) FROM audio`, shopA, shopB).Scan(&inA, &inB); err != nil {
		t.Fatal(err)
	}
	if inA != 0 || inB != 1 {
		t.Fatalf("voice notes kept: %d in shop A, %d in shop B; want the routed one in B only", inA, inB)
	}
}

func TestASignUpCodeFromANumberWithTwoShopsSignsInToTheOpenOne(t *testing.T) {
	h := newHub(t)
	h.openShop(ownerA, "Shree Ganesh Kirana")
	shopB := h.secondShop(ownerA, "Balaji General Store")
	start, err := h.ag.StartSignup(ownerA, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	h.expect(ownerA, "KAYA "+start.Code, "*[Balaji General Store]*")
	if got := h.ag.SignupStatus(start.Token, time.Now()); got.Status != "verified" || got.ShopID != shopB || got.New || got.Role != "owner" {
		t.Fatalf("sign-in status %+v, want shop B as its owner", got)
	}
	if n := len(h.phoneShops(ownerA)); n != 2 {
		t.Fatalf("signing in made a shop: %d shops", n)
	}
}

func TestWithSignUpCodesOnlyAMemberCanAddAShop(t *testing.T) {
	h := newHub(t)
	h.openShop(ownerA, "Shree Ganesh Kirana")
	h.addHelper(ownerA, helperA)
	h.ag.SignupOnly = true
	h.expect(helper2, "nayi dukaan jodo", "काया दुकान सिर्फ़ रजिस्टर्ड दुकानों के लिए है")
	h.expect(ownerA, "nayi dukaan jodo", "*[नई दुकान]* नई दुकान का नाम बोलिए।")
	h.expect(helperA, "nayi dukaan jodo", "*[नई दुकान]* नई दुकान का नाम बोलिए।")
	if n := h.shops(); n != 3 {
		t.Fatalf("%d shops, want the first and one each for the owner and the helper, none for the stranger", n)
	}
}

func TestTheOwnerHearsWhichShopAHelperJoined(t *testing.T) {
	h := newHub(t)
	h.openShop(ownerA, "Shree Ganesh Kirana")
	h.secondShop(ownerA, "Balaji General Store")
	h.addHelper(ownerA, helperA)
	if got := h.wa.to(ownerA); len(got) != 1 || got[0] != "*[Balaji General Store]* 98xxxx12 अब आपकी दुकान में हेल्पर है।" {
		t.Fatalf("the owner of two shops was told %q", got)
	}
}

func TestOneSummaryPerOwner(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.expect(ownerA, "Ramesh ne 500 udhaar liya", "₹500")
	h.secondShop(ownerA, "Balaji General Store")
	h.expect(ownerA, "Suresh ne 200 udhaar liya", "₹200")
	h.openShop(ownerB, "Verma Stores")
	shops, err := h.st.Shops(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	done := map[int64]string{}
	phones, notes := ownerSummaries(context.Background(), h.ag, shops, done, "2026-12-12", slog.New(slog.NewTextHandler(io.Discard, nil)))
	if len(phones) != 2 || phones[0] != ownerA || phones[1] != ownerB {
		t.Fatalf("summaries go to %v", phones)
	}
	a := notes[ownerA].text
	if !strings.HasPrefix(a, "*[Shree Ganesh Kirana]*\n") || !strings.Contains(a, "\n\n*[Balaji General Store]*\n") || !strings.Contains(a, "₹500") || !strings.Contains(a, "₹200") {
		t.Fatalf("the owner of two shops gets %q", a)
	}
	if !strings.Contains(notes[ownerA].speak, "Balaji General Store. ") || strings.Contains(notes[ownerA].speak, "*") {
		t.Fatalf("the spoken summary is %q", notes[ownerA].speak)
	}
	if strings.Contains(notes[ownerB].text, "*[") {
		t.Fatalf("the owner of one shop gets a label: %q", notes[ownerB].text)
	}
	if again, _ := ownerSummaries(context.Background(), h.ag, shops, done, "2026-12-12", slog.New(slog.NewTextHandler(io.Discard, nil))); len(again) != 0 {
		t.Fatalf("a second run the same day sent to %v", again)
	}
	if msgs, err := h.st.Messages(context.Background(), shopA, 100); err != nil || !strings.Contains(msgs[len(msgs)-1].Text, "₹500") {
		t.Fatalf("shop A's chat does not end with its own summary (err %v)", err)
	}
}
