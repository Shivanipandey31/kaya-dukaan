package agent

import (
	"context"
	"strings"
	"testing"
	"unicode"

	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// newShopRig is a rig on a brand-new shop, as a new WhatsApp number creates one.
func newShopRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	shop, err := r.st.CreateShop(context.Background(), "919800000099")
	if err != nil {
		t.Fatal(err)
	}
	r.shop = shop.ID
	return r
}

func (r *rig) shopNow() *store.Shop {
	r.t.Helper()
	s, err := r.st.Shop(context.Background(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	return s
}

func (r *rig) customers() []store.Customer {
	r.t.Helper()
	c, err := r.st.Customers(context.Background(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	return c
}

// spoken text goes to the voice, so it must read as plain words.
func checkSpeakable(t *testing.T, r *Reply) {
	t.Helper()
	if strings.Contains(r.Speak, "%!") || strings.Contains(r.Text, "%!") {
		t.Fatalf("a reply line was formatted with the wrong arguments:\n%q\n%q", r.Text, r.Speak)
	}
	for _, c := range r.Speak {
		if c > 0x2000 && !unicode.In(c, unicode.Devanagari) || c == '`' || c == '*' {
			t.Fatalf("spoken text has %q: %q", c, r.Speak)
		}
	}
}

func TestSetupAsksOneQuestionAtATime(t *testing.T) {
	r := newShopRig(t)
	rep := r.expect("hi", "मैं काया हूँ, आपकी दुकान की मुनीम")
	if !strings.Contains(rep.Text, "\n① आपकी दुकान का नाम क्या है?") || strings.Contains(rep.Text, "भाषा") {
		t.Fatalf("welcome should ask only the shop's name: %q", rep.Text)
	}
	checkSpeakable(t, rep)
	checkSpeakable(t, r.expect("Shree Ganesh Kirana", "Shree Ganesh Kirana ✨ बहुत प्यारा नाम है!\n② आपको क्या बुलाऊँ?"))
	if r.shopNow().Onboarded {
		t.Fatal("setup finished before the owner's name was asked")
	}
	rep = r.expect("Sharma ji", "ठीक है Sharma ji 🙂\n③ अब एक बार ट्राई कीजिए")
	checkSpeakable(t, rep)
	s := r.shopNow()
	if !s.Onboarded || s.Name != "Shree Ganesh Kirana" || s.OwnerName != "Sharma ji" || s.Lang != "hi" {
		t.Fatalf("shop after setup: %+v", s)
	}
}

func TestFirstEntryShowsTheKhataCardOnce(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.say("Shree Ganesh Kirana")
	r.say("Sharma ji")
	rep := r.expect("Ramesh ne 200 ka udhaar liya", "✅ लिख दिया!\n🎉 आपका पहला खाता बन गया!")
	for _, want := range []string{`💰 "Ramesh ने 100 दिए"`, "↩️", "रोज़ रात 9 बजे"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("first entry reply is missing %q: %q", want, rep.Text)
		}
	}
	if rep.Ledger != "📒 Ramesh\nउधार: ₹200\nकुल बाकी: ₹200" {
		t.Fatalf("khata card: %q", rep.Ledger)
	}
	if wa := rep.WhatsAppText(); !strings.HasPrefix(wa, "✅ लिख दिया!\n```📒 Ramesh\nउधार: ₹200\nकुल बाकी: ₹200```\n🎉") {
		t.Fatalf("whatsapp text: %q", wa)
	}
	if strings.Contains(rep.Text, "```") {
		t.Fatal("the dashboard text carries the monospace block")
	}
	checkSpeakable(t, rep)
	if !strings.Contains(rep.Speak, "Ramesh के खाते में दो सौ रुपये लिख दिए") || !strings.Contains(rep.Speak, "रात नौ बजे") {
		t.Fatalf("spoken reply: %q", rep.Speak)
	}
	if !rep.Saved || rep.Card == nil || rep.Card.Type != "entry" {
		t.Fatalf("first entry should still carry the entry card for the dashboard: %+v", rep.Card)
	}
	if again := r.say("Ramesh ne 100 diye"); strings.Contains(again.Text, "🎉") || again.Ledger != "" {
		t.Fatalf("the celebration showed twice: %q", again.Text)
	}
	r.expect("galat hai, hata do", "हटा दिया")
	r.expect("galat hai, hata do", "हटा दिया")
	if again := r.say("Ramesh ne 50 ka udhaar liya"); strings.Contains(again.Text, "🎉") {
		t.Fatalf("the celebration came back after an undo: %q", again.Text)
	}
}

func TestSetupOwnerNameCanBeSkipped(t *testing.T) {
	r := newShopRig(t)
	r.say("namaste")
	r.say("Balaji Stores")
	r.expect("baad mein", "कोई बात नहीं 🙂\n③")
	if s := r.shopNow(); !s.Onboarded || s.OwnerName != "" {
		t.Fatalf("shop after skipping: %+v", s)
	}
}

func TestOtherQuestionsDoNotBlockTheFirstEntry(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.say("Balaji Stores")
	r.say("skip")
	if rep := r.say("Ramesh ka kitna baaki hai?"); strings.Contains(rep.Text, "🎉") || strings.Contains(rep.Text, "①") {
		t.Fatalf("a question after setup: %q", rep.Text)
	}
	r.expect("Ramesh ne 200 ka udhaar liya", "🎉")
}

func TestEntryBeforeSetupIsWrittenAfterIt(t *testing.T) {
	r := newShopRig(t)
	rep := r.expect("Ramesh ne 200 ka udhaar liya", "पहले दुकान का नाम बता दीजिए, फिर Ramesh के ₹200 लिख दूँगी।\n① आपकी दुकान का नाम क्या है?")
	if !strings.HasPrefix(rep.Text, "नमस्ते 🙏") {
		t.Fatalf("a first message that is an entry still needs Kaya's hello: %q", rep.Text)
	}
	checkSpeakable(t, rep)
	if len(r.customers()) != 0 {
		t.Fatal("an entry was written before setup")
	}
	r.expect("Shree Ganesh Kirana", "②")
	r.expect("Sharma ji", "ठीक है Sharma ji 🙂\n✅ लिख दिया!\n🎉")
	c := r.customers()
	if len(c) != 1 || c[0].Name != "Ramesh" || c[0].Balance != 200 {
		t.Fatalf("held entry: %+v", c)
	}
	entries, err := r.st.CustomerEntries(context.Background(), r.shop, c[0].ID, 5)
	if err != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Transcript, "Ramesh ne 200 ka udhaar liya") {
		t.Fatalf("held entry should keep what was said first: %+v %v", entries, err)
	}
}

func TestEntryAtTheOwnerQuestionFinishesSetup(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.say("Shree Ganesh Kirana")
	r.expect("Ramesh ne 200 ka udhaar liya", "🎉")
	if s := r.shopNow(); !s.Onboarded || s.OwnerName != "" {
		t.Fatalf("shop: %+v", s)
	}
}

func TestSetupInEnglish(t *testing.T) {
	r := newShopRig(t)
	rep := r.expect("Hello, I want to set up my shop", "I'm Kaya, your shop's munim.")
	if !strings.Contains(rep.Text, "① What's your shop called?") {
		t.Fatalf("english welcome: %q", rep.Text)
	}
	r.expect("Shree Ganesh Kirana", "Shree Ganesh Kirana ✨ what a lovely name!\n② What should I call you?")
	r.expect("skip", "No problem 🙂\n③ Now give it a try.")
	if s := r.shopNow(); s.Lang != "en" {
		t.Fatalf("shop language %q, want en", s.Lang)
	}
	rep = r.expect("Ramesh took 200 on credit", "✅ Saved!\n🎉 Your first khata is ready!")
	if !strings.Contains(rep.Text, "Every day at 9 pm") || rep.Ledger != "📒 Ramesh\nCredit: ₹200\nTotal due: ₹200" {
		t.Fatalf("english first entry: %q %q", rep.Text, rep.Ledger)
	}
	checkSpeakable(t, rep)
}

func TestSetupSwitchesLanguageWhenAsked(t *testing.T) {
	r := newShopRig(t)
	r.expect("hi", "①")
	r.expect("English mein baat karo", "Sure 🙂\n① What's your shop called?")
	r.expect("Shree Ganesh Kirana", "what a lovely name")
	r.expect("Hindi mein bolo", "ठीक है 🙂\n② आपको क्या बुलाऊँ?")
	if s := r.shopNow(); s.Lang != "hi" || s.Onboarded {
		t.Fatalf("shop: %+v", s)
	}
}

func TestDailySummaryGreetsTheOwner(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.say("Shree Ganesh Kirana")
	r.say("Sharma ji")
	rep, err := r.a.DailySummary(context.Background(), r.shop, "scheduled")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rep.Text, "नमस्ते Sharma ji!\nआज का हिसाब") {
		t.Fatalf("summary: %q", rep.Text)
	}
}

func TestDemoShopIsAlreadySetUp(t *testing.T) {
	r := newRig(t)
	if rep := r.say("hi"); strings.Contains(rep.Text, "①") {
		t.Fatalf("the demo shop was asked to set up: %q", rep.Text)
	}
	if rep := r.say("Ramesh bhaiya ne 100 udhaar liya"); strings.Contains(rep.Text, "🎉") {
		t.Fatalf("the demo shop's entries are not its first: %q", rep.Text)
	}
}

func TestSummaryClock(t *testing.T) {
	for at, want := range map[string]line{
		"21:00": {"raat 9", "रात 9", "9 pm"},
		"20:30": {"raat 8:30", "रात 8:30", "8:30 pm"},
		"18:00": {"shaam 6", "शाम 6", "6 pm"},
		"08:00": {"subah 8", "सुबह 8", "8 am"},
		"bad":   {"raat 9", "रात 9", "9 pm"},
	} {
		if got := summaryClock(at); got != want {
			t.Errorf("%s: got %+v want %+v", at, got, want)
		}
	}
}

func TestWhatsAppTextWithoutACard(t *testing.T) {
	r := &Reply{Text: "ठीक है"}
	if r.WhatsAppText() != "ठीक है" {
		t.Fatal(r.WhatsAppText())
	}
}

func TestSetupLinesInEveryLanguage(t *testing.T) {
	for i, l := range []rich{rIntro, rPitch, rAskShop, rHoldCredit, rHoldPaid, rNiceName, rAskOwner, rOwnerOK, rOwnerSkip, rSwitched, rTryEntry, rFirstKhata, rTipStock, rTipEnd, rAskLang, rLangOptions, rLangHint, rLangChosen, lSoon} {
		if text, _ := l.show.in("hi"); !hasDevanagari(text) {
			t.Errorf("line %d has no Devanagari for Hindi: %q", i, text)
		}
		for _, s := range []string{l.voice.hiSpeak, l.voice.en} {
			checkSpeakable(t, &Reply{Speak: s})
		}
	}
}
