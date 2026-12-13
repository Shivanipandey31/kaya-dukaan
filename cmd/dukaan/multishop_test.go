package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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

// addShop asks for a new shop and says yes to Kaya's question, the way an owner would on WhatsApp.
func (h *hub) addShop(phone, text string) {
	h.t.Helper()
	h.expect(phone, text, "नई दुकान जोड़ूँ? हाँ बोलिए तो जोड़ दूँगी।")
	h.expect(phone, "haan", "*[नई दुकान]* नई दुकान का नाम बोलिए।")
}

// secondShop opens another shop for an owner on the same number, the way they would on WhatsApp.
func (h *hub) secondShop(phone, name string) int64 {
	h.t.Helper()
	h.addShop(phone, "Nayi dukaan jodo")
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
	if strings.Join(said, "|") != "haan|Balaji General Store|Ramesh ne 200 udhaar liya|Balaji mein Ramesh ne 100 diye|meri dukaanein" {
		t.Fatalf("shop B's chat has %q", said)
	}
}

func TestANewShopWaitsForItsSetupAndStopsAtFive(t *testing.T) {
	h := newHub(t)
	h.openShop(ownerA, "Shree Ganesh Kirana")
	h.addShop(ownerA, "Nayi dukaan jodo")
	h.expect(ownerA, "Shree Ganesh mein Ramesh ne 100 diye", "*[Shree Ganesh Kirana]*", "₹100")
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
	h.addShop(ownerA, "Nayi dukaan jodo")
	h.expect(ownerA, "nayi dukaan jodo", "*[नई दुकान]* एक नई दुकान का सेटअप बाकी है। उसका नाम बोलिए।")
	h.expect(ownerA, "meri dukaanein", "*[नई दुकान]* आपकी दुकानें: नई दुकान, Shree Ganesh Kirana। अभी नई दुकान खुली है।")
	h.expect(ownerA, "Shree Ganesh mein Ramesh ne 100 diye", "*[Shree Ganesh Kirana]*", "₹100")
	h.expect(ownerA, "dukaan badlo", "*[नई दुकान]* एक नई दुकान का सेटअप बाकी है। उसका नाम बोलिए।")
	if shops := h.phoneShops(ownerA); len(shops) != 2 || shops[1].Shop.ID != shopA || shops[0].Shop.Name != "" {
		t.Fatalf("after the commands: %+v, %+v; want the new shop open and still unnamed", shops[0].Shop, shops[1].Shop)
	}
	// Leaving the new shop before it has a name takes it back, so no unnamed shop is left behind.
	if got := h.send(ownerA, "dusri dukaan pe chalo"); got != "नई दुकान नहीं जोड़ी। अब Shree Ganesh Kirana का खाता खुला है।" {
		t.Fatalf("leaving the unnamed shop got %q", got)
	}
	if shops := h.phoneShops(ownerA); len(shops) != 1 || shops[0].Shop.ID != shopA {
		t.Fatalf("after leaving the unnamed shop the number has %d shops", len(shops))
	}
}

func TestASuspendedShopsOwnerCanStillSwitch(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	shopB := h.secondShop(ownerA, "Balaji General Store")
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
	// Naming the suspended shop for one message is answered, even though its off line was said a
	// moment ago, and does not move the number there: the next message still goes to Balaji.
	h.expect(ownerA, "Shree Ganesh mein Suresh ne 100 diye", "*[Balaji General Store]* Shree Ganesh Kirana की सर्विस अभी बंद है, इसलिए वहाँ कुछ नहीं लिखा। आप अभी Balaji General Store में हैं।")
	h.expect(ownerA, "Ramesh ne 100 udhaar liya", "*[Balaji General Store]*", "₹100")
	if got := h.balance(shopA, "Suresh"); got != 0 {
		t.Fatalf("a message routed to the suspended shop wrote %d", got)
	}
	if got := h.balance(shopB, "Ramesh"); got != 300 {
		t.Fatalf("Balaji: Ramesh owes %d, want 300", got)
	}
	if shop, _ := h.whoIs(ownerA); shop.ID != shopB {
		t.Fatalf("naming the suspended shop moved the number to %d", shop.ID)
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
	h.expect(helperA, "nayi dukaan jodo", "*[Shree Ganesh Kirana]* नई दुकान जोड़ूँ?")
	h.expect(helperA, "haan", "*[नई दुकान]* नई दुकान का नाम बोलिए।")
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

func TestACodeSignInFromANumberWithTwoShopsOpensTheActiveOne(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	shopB := h.secondShop(ownerA, "Balaji General Store")
	in := h.signUpOnWeb(ownerA, "hi")
	if in.ShopID != shopB || in.New || in.Role != "owner" {
		t.Fatalf("signed in as %+v, want shop B as its owner", in)
	}
	h.expect(ownerA, "Shree Ganesh pe chalo", "Shree Ganesh Kirana")
	if in := h.signInAt(ownerA, "hi", time.Now().Add(2*time.Minute)); in.ShopID != shopA || in.New {
		t.Fatalf("after switching, signed in as %+v, want shop A", in)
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
	h.addShop(ownerA, "nayi dukaan jodo")
	h.expect(helperA, "nayi dukaan jodo", "नई दुकान जोड़ूँ?")
	h.expect(helperA, "haan", "*[नई दुकान]* नई दुकान का नाम बोलिए।")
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
	link := &linkedWA{}
	h.srv.WA = link
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.expect(ownerA, "Ramesh ne 500 udhaar liya", "₹500")
	h.secondShop(ownerA, "Balaji General Store")
	h.expect(ownerA, "Suresh ne 200 udhaar liya", "₹200")
	h.openShop(ownerB, "Verma Stores")
	h.backdate()
	var spoken []string
	var mu sync.Mutex
	speak := func(_ context.Context, text string) ([]byte, uint32) {
		mu.Lock()
		defer mu.Unlock()
		spoken = append(spoken, text)
		return nil, 0
	}
	h.summaries("00:00", speak).run(context.Background(), time.Now())
	if link.sent(ownerA) != 1 || link.sent(ownerB) != 1 {
		t.Fatalf("summaries sent: %d to the owner of two shops, %d to the owner of one; want 1 each", link.sent(ownerA), link.sent(ownerB))
	}
	a := link.texts[ownerA][0]
	if !strings.HasPrefix(a, "*[Shree Ganesh Kirana]*\n") || !strings.Contains(a, "\n\n*[Balaji General Store]*\n") || !strings.Contains(a, "₹500") || !strings.Contains(a, "₹200") {
		t.Fatalf("the owner of two shops gets %q", a)
	}
	if strings.Contains(link.texts[ownerB][0], "*[") {
		t.Fatalf("the owner of one shop gets a label: %q", link.texts[ownerB][0])
	}
	joined := false
	for _, sp := range spoken {
		if strings.Contains(sp, "*") {
			t.Fatalf("the spoken summary is %q", sp)
		}
		joined = joined || strings.Contains(sp, "Balaji General Store. ")
	}
	if !joined {
		t.Fatalf("no spoken summary names the second shop: %q", spoken)
	}
	h.summaries("00:00", speak).run(context.Background(), time.Now().Add(time.Minute))
	if link.sent(ownerA) != 1 {
		t.Fatalf("a second run the same day sent again: %d", link.sent(ownerA))
	}
	if msgs, err := h.st.Messages(context.Background(), shopA, 100); err != nil || !strings.Contains(msgs[len(msgs)-1].Text, "₹500") {
		t.Fatalf("shop A's chat does not end with its own summary (err %v)", err)
	}
}

// B1: a remark that mentions a new or another shop is not a command, and a real command only asks.
func TestARemarkAboutAShopMakesNoShop(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	for _, remark := range []string{"pados mein nayi dukaan khuli", "dusri dukaan se maal aaya", "sab dukaanon mein cheeni mehngi hai"} {
		if got := h.send(ownerA, remark); strings.Contains(got, "दुकान") && !strings.Contains(got, "समझ") {
			t.Fatalf("%q was read as a shop command: %q", remark, got)
		}
	}
	h.expect(ownerA, "Ramesh ne 200 udhaar liya", "₹200")
	h.expect(ownerA, "nayi dukaan jodo", "नई दुकान जोड़ूँ?")
	h.expect(ownerA, "nahi", "ठीक है, नई दुकान नहीं जोड़ी।")
	h.expect(ownerA, "nayi dukaan jodo", "नई दुकान जोड़ूँ?")
	h.expect(ownerA, "Ramesh ne 50 diye", "₹50")
	if shops := h.phoneShops(ownerA); len(shops) != 1 {
		t.Fatalf("%d shops, want only the first", len(shops))
	}
	if got := h.balance(shopA, "Ramesh"); got != 150 {
		t.Fatalf("Ramesh owes %d, want 150", got)
	}
}

// B1: a new shop that turns out to be a mistake can be taken back while it has no name, and what
// was said during its setup is not lost silently.
func TestANewShopCanBeTakenBackBeforeItHasAName(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.addShop(ownerA, "nayi dukaan jodo")
	h.expect(ownerA, "Ramesh ne 200 udhaar liya", "*[नई दुकान]*", "Ramesh")
	h.expect(ownerA, "nahi galti se", "नई दुकान नहीं जोड़ी। अब Shree Ganesh Kirana का खाता खुला है।", "सेटअप के बीच कही 1 एंट्री नहीं लिखी")
	if shops := h.phoneShops(ownerA); len(shops) != 1 || shops[0].Shop.ID != shopA {
		t.Fatalf("after taking it back the number has %d shops", len(shops))
	}
	h.expect(ownerA, "Ramesh ne 200 udhaar liya", "₹200")
	if got := h.balance(shopA, "Ramesh"); got != 200 {
		t.Fatalf("Ramesh owes %d in the first shop, want 200", got)
	}
}

// S1: "kaun si dukaan?" can be answered by name or by number, and a second shop cannot take a
// name the number already has.
func TestWhichShopIsAnsweredByNameOrNumber(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.addShop(ownerA, "nayi dukaan jodo")
	h.expect(ownerA, "Shree Ganesh Kirana", "*[नई दुकान]* Shree Ganesh Kirana नाम की दुकान पहले से है।")
	h.expect(ownerA, "Shree Ganesh Kirana Sadar Bazar", "*[Shree Ganesh Kirana Sadar Bazar]*", "ठीक है Sharma ji")
	shopC := h.secondShop(ownerA, "Balaji General Store")
	h.expect(ownerA, "dukaan badlo", "कौन सी दुकान? 1. Balaji General Store, 2. Shree Ganesh Kirana Sadar Bazar, 3. Shree Ganesh Kirana। नाम या नंबर बोलिए।")
	h.expect(ownerA, "3", "*[Shree Ganesh Kirana]* अब Shree Ganesh Kirana का खाता खुला है।")
	if shop, _ := h.whoIs(ownerA); shop.ID != shopA {
		t.Fatalf("after answering 3 the number is in %d", shop.ID)
	}
	h.expect(ownerA, "dukaan badlo", "कौन सी दुकान?")
	h.expect(ownerA, "Balaji General Store", "*[Balaji General Store]* अब Balaji General Store का खाता खुला है।")
	if shop, _ := h.whoIs(ownerA); shop.ID != shopC {
		t.Fatalf("after answering with a name the number is in %d", shop.ID)
	}
	// The question is gone once something else was said.
	h.expect(ownerA, "dukaan badlo", "कौन सी दुकान?")
	h.expect(ownerA, "Ramesh ne 100 udhaar liya", "*[Balaji General Store]*")
	if got := h.send(ownerA, "2"); strings.Contains(got, "खाता खुला है") {
		t.Fatalf("a late answer still switched: %q", got)
	}
}

// S2: a removed helper who still has a shop is told where their messages go now.
func TestARemovedHelperIsToldWhereTheirMessagesGoNow(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	own := h.openShop(helperA, "Verma Store")
	h.addHelper(ownerA, helperA)
	h.expect(helperA, "Ramesh ne 200 udhaar liya", "*[Shree Ganesh Kirana]*", "₹200")
	h.expect(ownerA, "98xxxx12 ko hatao", "98xxxx12 को हटा दिया")
	if got := h.wa.to(helperA); len(got) != 1 || got[0] != "आपको Shree Ganesh Kirana से हटा दिया गया है। अब आपके मैसेज Verma Store में जाएँगे।" {
		t.Fatalf("the removed helper was told %q", got)
	}
	msgs, err := h.st.Messages(context.Background(), own, 100)
	if err != nil || !strings.Contains(msgs[len(msgs)-1].Text, "Shree Ganesh Kirana से हटा दिया गया") {
		t.Fatalf("the helper's own shop's chat does not say it (err %v)", err)
	}
	if got := h.balance(shopA, "Ramesh"); got != 200 {
		t.Fatalf("shop A: Ramesh owes %d", got)
	}
}

// M4: a shop added by an owner whose other shop is suspended starts due, not on a new trial.
func TestAShopAddedWhileAnotherIsSuspendedHasNoTrial(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	if err := h.st.MakeSuspended(context.Background(), shopA); err != nil {
		t.Fatal(err)
	}
	shopB := h.secondShop(ownerA, "Balaji General Store")
	b, err := h.st.Shop(context.Background(), shopB)
	if err != nil || b.Billing.Status != billing.Due {
		t.Fatalf("the shop added while another was suspended: %+v (err %v), want due", b.Billing, err)
	}
	shopC := h.openShop(ownerB, "Verma Stores")
	c, err := h.st.Shop(context.Background(), shopC)
	if err != nil || c.Billing.Status != billing.Trial {
		t.Fatalf("another owner's first shop: %+v (err %v), want a trial", c.Billing, err)
	}
}

// N3: naming a shop that is still being set up never sends a message into it.
func TestAMessageIsNeverRoutedIntoAShopInSetup(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.addHelper(ownerA, helperA)
	h.addShop(helperA, "nayi dukaan jodo")
	h.expect(helperA, "Raju Kirana", "*[Raju Kirana]*", "आपको क्या बुलाऊँ")
	h.expect(helperA, "Shree Ganesh pe chalo", "*[Shree Ganesh Kirana]* अब Shree Ganesh Kirana का खाता खुला है।")
	h.send(helperA, "Raju Kirana mein Ramesh ne 100 diye")
	if shop, _ := h.whoIs(helperA); shop.ID != shopA {
		t.Fatalf("naming the shop in setup moved the number to %d", shop.ID)
	}
	raju := h.phoneShops(helperA)[1].Shop
	if raju.Name != "Raju Kirana" || raju.Onboarded {
		t.Fatalf("the helper's own shop: %+v", raju)
	}
	if n, err := h.st.EntriesEver(context.Background(), raju.ID); err != nil || n != 0 {
		t.Fatalf("the shop in setup got %d entries (err %v)", n, err)
	}
}
