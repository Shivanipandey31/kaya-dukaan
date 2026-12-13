package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/wa"
)

const (
	stranger  = "919855550056"
	business  = "919800000061"
	business2 = "919800000062"
)

// newCodeHub runs with WHATSAPP_SIGNUP=code: a number with no shop must sign up on the website.
func newCodeHub(t *testing.T) *hub {
	h := newHub(t)
	h.ag.SignupOnly = true
	return h
}

// signUpOnWeb signs phone in on the website with the code Kaya sends it, and returns who it is.
func (h *hub) signUpOnWeb(phone, lang string) *agent.SignIn {
	h.t.Helper()
	return h.signInAt(phone, lang, time.Now())
}

// signInAt is signUpOnWeb at a given time, for a number that asked for a code a minute before.
func (h *hub) signInAt(phone, lang string, now time.Time) *agent.SignIn {
	h.t.Helper()
	o, err := h.ag.StartOTP(phone, lang, now)
	if err != nil {
		h.t.Fatal(err)
	}
	in, err := h.ag.VerifyOTP(context.Background(), phone, o.Code, now, func(agent.SignIn) error { return nil })
	if err != nil {
		h.t.Fatal(err)
	}
	return in
}

// linkLine is the line the website's "Chat with Kaya on WhatsApp" fills in for the shop's owner.
func (h *hub) linkLine(in *agent.SignIn, lang string) string {
	h.t.Helper()
	c, err := h.ag.NewLinkCode(in.ShopID, in.MemberID, lang, time.Now())
	if err != nil {
		h.t.Fatal(err)
	}
	return c.Text
}

// openShopByCode signs up on the website, links WhatsApp from the same number and sets the shop up there.
func (h *hub) openShopByCode(phone, name string) int64 {
	h.t.Helper()
	in := h.signUpOnWeb(phone, "hi")
	h.expect(phone, h.linkLine(in, "hi"), "WhatsApp जुड़ गया ✅", "किस भाषा में बात करें?")
	h.send(phone, name)
	h.expect(phone, "Sharma ji", "Sharma ji")
	shop, m := h.whoIs(phone)
	if shop == nil || !shop.Onboarded || !m.IsOwner() || shop.ID != in.ShopID {
		h.t.Fatalf("%s after setup: %+v as %+v", phone, shop, m)
	}
	return shop.ID
}

func (h *hub) count(table string) int {
	h.t.Helper()
	var n int
	if err := h.pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n
}

func TestASignUpOnTheWebsiteThenTheLinkCodeStartsSetupOnWhatsApp(t *testing.T) {
	h := newCodeHub(t)
	in := h.signUpOnWeb("98111 10001", "hi")
	shop, m := h.whoIs(ownerA)
	if shop == nil || shop.ID != in.ShopID || !m.IsOwner() || shop.Onboarded || !in.New {
		t.Fatalf("after signing up: %+v as %+v (%+v)", shop, m, in)
	}
	h.expect(ownerA, h.linkLine(in, "hi"), "WhatsApp जुड़ गया ✅", "मैं काया हूँ", "किस भाषा में बात करें?")
	if _, m := h.whoIs(ownerA); m.WAPhone != "" {
		t.Fatalf("the sign-in number was stored again as a linked one: %q", m.WAPhone)
	}
	if got := h.wa.to(ownerA); len(got) != 0 {
		t.Fatalf("linking the sign-in number sent notices: %q", got)
	}
	h.expect(ownerA, "Shree Ganesh Kirana", "Shree Ganesh Kirana")
	h.expect(ownerA, "Sharma ji", "Sharma ji")
	if shop, _ := h.whoIs(ownerA); !shop.Onboarded || shop.Name != "Shree Ganesh Kirana" {
		t.Fatalf("setup: %+v", shop)
	}
	for _, msg := range h.chat(shop.ID) {
		if strings.Contains(msg.Text, "KAYA-") {
			t.Fatalf("the link code was kept in the chat: %q", msg.Text)
		}
	}
	if n := h.shops(); n != 1 {
		t.Fatalf("%d shops", n)
	}
}

func TestTheLinkLineAndKayasAnswerAreInTheSignUpLanguage(t *testing.T) {
	for lang, want := range map[string][]string{
		"hi": {"नमस्ते काया 🙏 मेरा लिंक कोड: KAYA-", "WhatsApp जुड़ गया ✅", "किस भाषा में बात करें?"},
		"en": {"Hi Kaya 🙏 My link code: KAYA-", "WhatsApp linked ✅", "Which language shall we talk in?"},
		"kn": {"ನಮಸ್ಕಾರ ಕಾಯಾ 🙏 ನನ್ನ ಲಿಂಕ್ ಕೋಡ್: KAYA-", "WhatsApp ಜೋಡಣೆ ಆಯಿತು ✅"},
		"ta": {"வணக்கம் காயா 🙏 என் இணைப்புக் குறியீடு: KAYA-", "WhatsApp இணைந்தது ✅"},
	} {
		t.Run(lang, func(t *testing.T) {
			h := newCodeHub(t)
			in := h.signUpOnWeb(ownerA, lang)
			line := h.linkLine(in, lang)
			if !strings.HasPrefix(line, want[0]) {
				t.Fatalf("link line %q", line)
			}
			h.expect(business, line, want[1:]...)
			if shop, _ := h.whoIs(business); shop == nil || shop.ID != in.ShopID || shop.Lang != lang {
				t.Fatalf("after linking: %+v, want shop %d in %s", shop, in.ShopID, lang)
			}
		})
	}
}

func TestTheCodeIsFoundWhateverTheWordsAround(t *testing.T) {
	for _, edit := range []func(code string) string{
		func(code string) string { return code },
		func(code string) string { return "kaya ka code hai " + strings.ToLower(code) + " ji" },
		func(code string) string { return "मेरा कोड:" + code + "।" },
		func(code string) string { return "Kaya " + strings.TrimPrefix(code, "KAYA-") + " please" },
		func(code string) string { return "ನನ್ನ ಕೋಡ್ " + strings.Replace(code, "-", " - ", 1) },
	} {
		h := newCodeHub(t)
		in := h.signUpOnWeb(ownerA, "en")
		c, err := h.ag.NewLinkCode(in.ShopID, in.MemberID, "en", time.Now())
		if err != nil {
			t.Fatal(err)
		}
		h.expect(business, edit(c.Code), "WhatsApp linked ✅")
	}
}

func TestEverydayMessagesAreNotTakenForALinkCode(t *testing.T) {
	h := newHub(t)
	h.openShop(ownerA, "Shree Ganesh Kirana")
	for _, text := range []string{"Kaya bataao", "Kaya 1000rs udhaar Ramesh", "kaya: aaj ka hisaab", "Kaya-Dukaan"} {
		if got := h.send(ownerA, text); strings.Contains(got, "लिंक कोड") || strings.Contains(got, "जुड़ गया") {
			t.Fatalf("%q was taken for a link code: %q", text, got)
		}
	}
}

func TestLinkingAnotherNumberTellsTheSignInNumberAndRoutesThere(t *testing.T) {
	h := newCodeHub(t)
	in := h.signUpOnWeb(ownerA, "hi")
	h.expect(business, h.linkLine(in, "hi"), "WhatsApp जुड़ गया ✅", "किस भाषा में बात करें?")
	notice := h.wa.to(ownerA)
	if len(notice) != 1 || !strings.Contains(notice[0], "WhatsApp …0061") || !strings.Contains(notice[0], "लॉगिन वाले डिवाइस") {
		t.Fatalf("notice to the sign-in number: %q", notice)
	}
	h.expect(business, "Shree Ganesh Kirana", "Shree Ganesh Kirana")
	h.expect(business, "Sharma ji", "Sharma ji")
	shop, m := h.whoIs(business)
	if shop == nil || shop.ID != in.ShopID || !m.IsOwner() || m.WAPhone != business || !shop.Onboarded {
		t.Fatalf("the linked number finds %+v as %+v", shop, m)
	}
	h.expect(business, "Ramesh ne 200 udhaar liya", "₹200")
	if shop, m := h.whoIs(ownerA); shop == nil || shop.ID != in.ShopID || !m.IsOwner() {
		t.Fatalf("the sign-in number finds %+v as %+v", shop, m)
	}

	// A helper joining is told to the linked number, not the sign-in one.
	before := len(h.wa.to(ownerA))
	h.expect(helperA, h.code(business), "में हेल्पर हैं")
	if got := h.wa.to(business); len(got) == 0 || !strings.Contains(got[len(got)-1], "हेल्पर") {
		t.Fatalf("the helper notice went to %q", got)
	}
	if len(h.wa.to(ownerA)) != before {
		t.Fatalf("the sign-in number got the helper notice too: %q", h.wa.to(ownerA))
	}

	// A newer link replaces this one; both numbers are told.
	h.expect(business2, h.linkLine(in, "hi"), "WhatsApp जुड़ गया ✅")
	if got := h.wa.to(business); !strings.Contains(got[len(got)-1], "जुड़ा नहीं है") {
		t.Fatalf("the replaced number was told %q", got)
	}
	if got := h.wa.to(ownerA); !strings.Contains(got[len(got)-1], "…0062") {
		t.Fatalf("the sign-in number was told %q", got)
	}
	h.expect(business, "Ramesh ne 200 udhaar liya", "साइन अप")

	if err := h.ag.UnlinkWhatsApp(context.Background(), in.ShopID, in.MemberID, "hi"); err != nil {
		t.Fatal(err)
	}
	if got := h.wa.to(business2); !strings.Contains(got[len(got)-1], "जुड़ा नहीं है") {
		t.Fatalf("the unlinked number was told %q", got)
	}
	if shop, _ := h.whoIs(business2); shop != nil {
		t.Fatalf("the unlinked number still finds %+v", shop)
	}
	h.expect(ownerA, "Ramesh ka kitna baaki hai?", "₹200")
}

func TestTheSummaryGoesToTheLinkedNumber(t *testing.T) {
	h := newHub(t)
	link := &linkedWA{}
	h.srv.WA = link
	in := h.signUpOnWeb(ownerA, "hi")
	h.send(business, h.linkLine(in, "hi"))
	h.send(business, "Shree Ganesh Kirana")
	h.expect(business, "Sharma ji", "Sharma ji")
	h.backdate()
	h.summaries("00:00", nil).run(context.Background(), time.Now())
	if link.sent(business) != 1 || link.sent(ownerA) != 0 {
		t.Fatalf("summary: linked number %d, sign-in number %d", link.sent(business), link.sent(ownerA))
	}
}

func TestAnOwnerOfTwoShopsGetsEachSummaryWhereThatShopIsRead(t *testing.T) {
	h := newHub(t)
	link := &linkedWA{}
	h.srv.WA = link
	h.openShop(ownerA, "Shree Ganesh Kirana")
	shopB := h.secondShop(ownerA, "Balaji General Store")
	in := h.signUpOnWeb(ownerA, "hi")
	if in.ShopID != shopB {
		t.Fatalf("signed in to %d, want the active shop %d", in.ShopID, shopB)
	}
	h.expect(business, h.linkLine(in, "hi"), "WhatsApp जुड़ गया ✅")
	h.backdate()
	h.summaries("00:00", nil).run(context.Background(), time.Now())
	if link.sent(business) != 1 || link.sent(ownerA) != 1 {
		t.Fatalf("summaries: %d to the number linked to shop B, %d to the sign-in number; want 1 each", link.sent(business), link.sent(ownerA))
	}
}

func TestAWrongExpiredOrUsedLinkCodeChangesNothing(t *testing.T) {
	h := newCodeHub(t)
	in := h.signUpOnWeb(ownerA, "en")
	old, err := h.ag.NewLinkCode(in.ShopID, in.MemberID, "en", time.Now().Add(-16*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	h.expect(business, old.Text, "That link code didn't work ❌", "expired")
	h.expect(business, "Hi Kaya 🙏 My link code: KAYA-ABC234", "That link code didn't work ❌")
	h.expect(business, "नमस्ते काया 🙏 मेरा लिंक कोड: KAYA-XYZ789", "ये लिंक कोड नहीं चला ❌")
	line := h.linkLine(in, "en")
	h.expect(business2, line, "WhatsApp linked ✅")
	h.expect(stranger, line, "That link code didn't work ❌")
	if shop, _ := h.whoIs(stranger); shop != nil {
		t.Fatalf("a used code linked %+v", shop)
	}
	if shop, _ := h.whoIs(business); shop != nil {
		t.Fatalf("a wrong code linked %+v", shop)
	}
	for range 2 {
		h.send(business, "KAYA-QQQ222")
	}
	h.expect(business, h.linkLine(in, "en"), "Too many wrong link codes")
	if n := h.shops(); n != 1 {
		t.Fatalf("%d shops", n)
	}
}

func TestANumberWithShopsThatLinksStaysWhereItWas(t *testing.T) {
	h := newCodeHub(t)
	shopB := h.openShopByCode(ownerB, "Balaji Stores")
	in := h.signUpOnWeb(ownerA, "en")
	h.expect(ownerB, h.linkLine(in, "en"), "This WhatsApp is now also linked to *new shop* as its owner", `say "dukaan badlo"`)
	list := h.phoneShops(ownerB)
	if len(list) != 2 || list[0].Shop.ID != shopB || list[1].Shop.ID != in.ShopID || !list[1].Member.IsOwner() {
		t.Fatalf("the linked number has %+v, want its own shop still first and the linked one kept", list)
	}
	h.expect(ownerB, "Ramesh ne 100 udhaar liya", "*[Balaji Stores]*", "₹100")
	if got := h.balance(shopB, "Ramesh"); got != 100 {
		t.Fatalf("Ramesh owes %d in the number's own shop, want 100", got)
	}
	h.send(ownerB, "dukaan badlo")
	if shop, m := h.whoIs(ownerB); shop == nil || shop.ID != in.ShopID || !m.IsOwner() || m.WAPhone != ownerB {
		t.Fatalf("after switching the number finds %+v as %+v", shop, m)
	}
	if shop, _ := h.whoIs(ownerA); shop == nil || shop.ID != in.ShopID {
		t.Fatalf("the sign-in number finds %+v", shop)
	}
}

func TestLinkingNeverMovesTheSignInNumbersShop(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	shopB := h.secondShop(ownerA, "Balaji General Store")
	h.expect(ownerA, "Shree Ganesh pe chalo", "Shree Ganesh Kirana")
	var ownerB int64
	for _, m := range h.phoneShops(ownerA) {
		if m.Shop.ID == shopB {
			ownerB = m.Member.ID
		}
	}
	line, err := h.ag.NewLinkCode(shopB, ownerB, "hi", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	h.expect(business, line.Text, "WhatsApp जुड़ गया ✅")
	h.expect(business, "Suresh ne 200 udhaar liya", "₹200")
	h.expect(ownerA, "Ramesh ne 100 udhaar liya", "*[Shree Ganesh Kirana]*", "₹100")
	if a, b := h.balance(shopA, "Ramesh"), h.balance(shopB, "Suresh"); a != 100 || b != 200 {
		t.Fatalf("Ramesh owes %d in shop A, Suresh %d in shop B; want 100 and 200", a, b)
	}
	h.send(business, "dukaan badlo")
	if shop, _ := h.whoIs(ownerA); shop == nil || shop.ID != shopA {
		t.Fatalf("the linked number's switch moved the sign-in number to %+v", shop)
	}
}

func TestLinkingDropsTheShopTheNumberOnlyStarted(t *testing.T) {
	h := newHub(t)
	h.send(business, "namaste")
	if n := len(h.phoneShops(business)); n != 1 {
		t.Fatalf("hello made %d shops", n)
	}
	in := h.signUpOnWeb(ownerA, "hi")
	h.expect(business, h.linkLine(in, "hi"), "WhatsApp जुड़ गया ✅", "किस भाषा में बात करें?")
	if list := h.phoneShops(business); len(list) != 1 || list[0].Shop.ID != in.ShopID {
		t.Fatalf("the linked number has %+v, want only the linked shop", list)
	}
	if n := h.shops(); n != 1 {
		t.Fatalf("%d shops, want only the signed-up one", n)
	}
}

func TestTheOldLinkedNumbersSessionsEnd(t *testing.T) {
	h := newCodeHub(t)
	ctx := context.Background()
	in := h.signUpOnWeb(ownerA, "hi")
	h.send(business, h.linkLine(in, "hi"))
	session := func(hash, phone string) {
		if _, err := h.st.CreateSession(ctx, in.ShopID, in.MemberID, hash, phone, "app", "", time.Now().Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	live := func(hash string) bool {
		x, err := h.st.SessionByToken(ctx, hash, time.Now(), time.Hour, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return x != nil
	}
	session("own", ownerA)
	session("linked", business)
	h.send(business2, h.linkLine(in, "hi"))
	if live("linked") || !live("own") {
		t.Fatalf("after replacing the link: linked number's session %v, sign-in number's %v", live("linked"), live("own"))
	}
	session("linked2", business2)
	if err := h.ag.UnlinkWhatsApp(ctx, in.ShopID, in.MemberID, "hi"); err != nil {
		t.Fatal(err)
	}
	if live("linked2") || !live("own") {
		t.Fatalf("after unlinking: linked number's session %v, sign-in number's %v", live("linked2"), live("own"))
	}
}

func TestALinkedNumberAddsItsOwnShopWithTheModel(t *testing.T) {
	h := newHub(t)
	in := h.signUpOnWeb(ownerA, "hi")
	h.send(business, h.linkLine(in, "hi"))
	h.send(business, "Shree Ganesh Kirana")
	h.expect(business, "Sharma ji", "Sharma ji")
	h.withGroq(&fakeGroq{said: `{"intent":"new_shop","confidence":0.95}`})
	h.expect(business, "mujhe ek naya store bhi chahiye", "नई दुकान जोड़ूँ?")
	h.expect(business, "haan", "नई दुकान का नाम बोलिए")
	list := h.phoneShops(business)
	if len(list) != 2 || list[0].Member.Phone != business || !list[0].Member.IsOwner() {
		t.Fatalf("the linked number has %+v, want a new shop of its own first", list)
	}
	if n := len(h.phoneShops(ownerA)); n != 1 {
		t.Fatalf("the sign-in number got %d shops", n)
	}
}

func TestAContactsReplyGoesToTheLinkedNumber(t *testing.T) {
	h := newCodeHub(t)
	in := h.signUpOnWeb(ownerA, "hi")
	h.send(business, h.linkLine(in, "hi"))
	h.send(business, "Shree Ganesh Kirana")
	h.expect(business, "Sharma ji", "Sharma ji")
	h.saved(in.ShopID, "customer", "Ramesh Yadav", ramesh, 880)
	h.withGroq(&fakeGroq{heard: "शाम को पैसे दे दूँगा", said: `{"want":"none"}`})
	if _, err := handleWhatsApp(context.Background(), h.srv, h.ag, h.st, "", wa.Incoming{Phone: ramesh, Audio: []byte("OggS fake"), AudioMime: "audio/ogg"}); err != nil {
		t.Fatal(err)
	}
	if told := h.wa.to(business); len(told) == 0 || !strings.Contains(told[len(told)-1], "शाम को पैसे दे दूँगा") {
		t.Fatalf("the linked number was told %q", told)
	}
	for _, m := range h.wa.to(ownerA) {
		if strings.Contains(m, "शाम को पैसे") {
			t.Fatalf("the sign-in number was told the reply too: %q", m)
		}
	}
}

func TestAHelperOfTheShopCannotBeItsOwnersWhatsApp(t *testing.T) {
	h := newCodeHub(t)
	in := h.signUpOnWeb(ownerA, "en")
	h.expect(business, h.linkLine(in, "en"), "WhatsApp linked ✅")
	h.send(business, "Shree Ganesh Kirana")
	h.expect(business, "Sharma ji", "Sharma ji")
	h.expect(helperA, h.code(business), "You are now a helper")
	h.expect(helperA, h.linkLine(in, "en"), "already a helper in this shop")
	if shop, m := h.whoIs(helperA); shop == nil || shop.ID != in.ShopID || !m.IsHelper() {
		t.Fatalf("the helper now finds %+v as %+v", shop, m)
	}
	if shop, m := h.whoIs(business); shop == nil || m.WAPhone != business {
		t.Fatalf("the refused link replaced the old one: %+v as %+v", shop, m)
	}
	h.expect(business, h.code(business), "पहले से इस दुकान में")
}

func TestTheOldSendTheCodeToKayaPathIsGone(t *testing.T) {
	h := newCodeHub(t)
	o, err := h.ag.StartOTP(stranger, "hi", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"KAYA " + o.Code, o.Code, "🔐 Kaya Dukaan कोड: *" + o.Code + "*"} {
		if got := h.send(stranger, text); strings.Contains(got, "वेरिफ़ाई") || strings.Contains(got, "लॉगिन हो गए") {
			t.Fatalf("%q on WhatsApp signed in: %q", text, got)
		}
	}
	if n := h.shops(); n != 0 {
		t.Fatalf("a code sent on WhatsApp made %d shops", n)
	}
	if _, err := h.ag.VerifyOTP(context.Background(), stranger, o.Code, time.Now(), func(agent.SignIn) error { return nil }); err != nil {
		t.Fatalf("the code still works on the website: %v", err)
	}
}

func TestAStrangerIsToldWhereToSignUpAndHowToLinkAndNothingIsSaved(t *testing.T) {
	h := newCodeHub(t)
	h.ag.SignupURL = "https://kaya.example/app"
	h.expect(stranger, "Ramesh ne 200 udhaar liya", "काया ऐप से साइन अप कीजिए", "https://kaya.example/app", "दूसरे नंबर से साइन अप किया है?", "ये WhatsApp जोड़िए")
	if got := h.send(stranger, "hello?"); got != "" {
		t.Fatalf("the second message the same day got %q", got)
	}
	h.expect("919866660078", "Hi, how do I sign up?", "Signed up with another number?", "Chat with Kaya on WhatsApp")
	out, err := handleWhatsApp(context.Background(), h.srv, h.ag, h.st, "", wa.Incoming{Phone: "919866660079", Audio: []byte("OggS"), AudioMime: "audio/ogg"})
	if err != nil || out == nil || out.Text == "" {
		t.Fatalf("a stranger's voice note: %+v, %v", out, err)
	}
	for _, table := range []string{"shops", "shop_members", "messages", "audio", "entries", "pending"} {
		if n := h.count(table); n != 0 {
			t.Fatalf("%d rows in %s after strangers wrote", n, table)
		}
	}
}

func TestTheOwnerPhoneStillOpensTheDemoShop(t *testing.T) {
	h := newCodeHub(t)
	if err := h.st.SeedDemo(context.Background()); err != nil {
		t.Fatal(err)
	}
	demo, err := h.st.DemoShop(context.Background())
	if err != nil || demo == nil {
		t.Fatal(err)
	}
	out, err := handleWhatsApp(context.Background(), h.srv, h.ag, h.st, ownerB, wa.Incoming{Phone: ownerB, Text: "Ramesh ka kitna baaki hai?"})
	if err != nil || out == nil {
		t.Fatalf("the owner phone: %+v, %v", out, err)
	}
	if shop, _ := h.whoIs(ownerB); shop == nil || shop.ID != demo.ID {
		t.Fatalf("the owner phone finds %+v, want the demo shop", shop)
	}
}

func TestWithCodesAHelperWhoSaidHelloFirstCanStillJoin(t *testing.T) {
	h := newCodeHub(t)
	shopA := h.openShopByCode(ownerA, "Shree Ganesh Kirana")
	h.expect(helperA, "namaste", "काया ऐप से साइन अप कीजिए")
	if n := h.shops(); n != 1 {
		t.Fatalf("%d shops after a stranger's hello", n)
	}
	h.expect(helperA, h.code(ownerA), "Shree Ganesh Kirana में हेल्पर हैं")
	if shop, m := h.whoIs(helperA); shop == nil || shop.ID != shopA || !m.IsHelper() {
		t.Fatalf("the helper finds %+v as %+v", shop, m)
	}
}

func TestOpenWhatsAppStillStartsAShop(t *testing.T) {
	h := newHub(t)
	h.expect(stranger, "namaste", "मैं काया हूँ")
	if shop, m := h.whoIs(stranger); shop == nil || !m.IsOwner() {
		t.Fatalf("open: a new number finds %+v as %+v", shop, m)
	}
	in := h.signUpOnWeb(ownerA, "hi")
	h.expect(ownerA, h.linkLine(in, "hi"), "WhatsApp जुड़ गया ✅")
	if n := h.shops(); n != 2 {
		t.Fatalf("open: %d shops", n)
	}
}

func TestANewShopStartsInTheAppsLanguage(t *testing.T) {
	h := newCodeHub(t)
	in := h.signUpOnWeb(ownerA, "en")
	h.expect(ownerA, h.linkLine(in, "en"), "WhatsApp linked ✅", "I'm Kaya", "Which language shall we talk in?")
	h.expect(ownerA, "2", "① What's your shop called?")
	if shop, _ := h.whoIs(ownerA); shop == nil || shop.Lang != "en" {
		t.Fatalf("the new shop: %+v, want English", shop)
	}
	in = h.signUpOnWeb(ownerB, "fr")
	h.expect(ownerB, h.linkLine(in, "fr"), "WhatsApp जुड़ गया ✅", "किस भाषा में बात करें?")
}

func TestANewShopCanStartInKannadaOrTamil(t *testing.T) {
	h := newCodeHub(t)
	for phone, lang := range map[string]string{ownerA: "kn", ownerB: "ta"} {
		in := h.signUpOnWeb(phone, lang)
		// WhatsApp speaks Hindi and English only: after the link, setup asks which of the two, and
		// says once that Kannada and Tamil are coming. The shop keeps the app's language.
		got := h.expect(phone, h.linkLine(in, lang), "किस भाषा में बात करें?", "1️⃣ हिंदी")
		if strings.Count(got, "जल्दी आ रही") != 1 {
			t.Fatalf("the welcome: %q", got)
		}
		h.expect(phone, "Shree Ganesh Kirana", "② आपको क्या बुलाऊँ?")
		if got := h.expect(phone, "Sharma ji", "③"); strings.Contains(got, "जल्दी आ रही") {
			t.Fatalf("told again after the welcome: %q", got)
		}
		if shop, _ := h.whoIs(phone); shop == nil || shop.Lang != lang || !shop.Onboarded {
			t.Fatalf("the new shop: %+v, want %s", shop, lang)
		}
	}
}

func TestAHelperWhoCallsKayaByNameStillJoins(t *testing.T) {
	for _, h := range []*hub{newHub(t), newCodeHub(t)} {
		shopA := h.openShopByCode(ownerA, "Shree Ganesh Kirana")
		h.expect(helperA, "Kaya, code "+h.code(ownerA), "Shree Ganesh Kirana में हेल्पर हैं")
		if shop, m := h.whoIs(helperA); shop == nil || shop.ID != shopA || !m.IsHelper() {
			t.Fatalf("SignupOnly %v: the helper finds %+v as %+v", h.ag.SignupOnly, shop, m)
		}
	}
}
