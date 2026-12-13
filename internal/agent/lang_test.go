package agent

import (
	"context"
	"strings"
	"testing"
)

// wa says text on WhatsApp, where Kaya speaks Hindi and English only.
func (r *rig) wa(text string, want ...string) *Reply {
	r.t.Helper()
	rep, err := r.a.Handle(context.Background(), r.shop, Input{Text: text, STTConfidence: -1, Source: "whatsapp"})
	if err != nil {
		r.t.Fatalf("%q: %v", text, err)
	}
	checkSpeakable(r.t, rep)
	for _, w := range want {
		if !strings.Contains(rep.Text, w) {
			r.t.Fatalf("%q\n  got  %q\n  want it to contain %q", text, rep.Text, w)
		}
	}
	return rep
}

func TestWhatsAppSetupStartsWithTheLanguageQuestion(t *testing.T) {
	r := newShopRig(t)
	rep := r.wa("hi", "मैं काया हूँ", "किस भाषा में बात करें?", "1️⃣ हिंदी\n2️⃣ English", "कन्नड़, तमिल और भी भाषाएँ जल्दी आ रही हैं ✨")
	if strings.Contains(rep.Text, "①") || rep.Card == nil || rep.Card.Type != "welcome" {
		t.Fatalf("the welcome asks the shop's name before the language: %q", rep.Text)
	}
	if strings.Count(rep.Text, "जल्दी आ रही") != 1 {
		t.Fatalf("the coming-soon line is said twice: %q", rep.Text)
	}
}

func TestPickingEnglishGoesOnInEnglish(t *testing.T) {
	r := newShopRig(t)
	r.wa("hi", "किस भाषा")
	r.wa("2", "Great, let's talk in English 🙂", "① What's your shop called?")
	if s := r.shopNow(); s.Lang != "en" {
		t.Fatalf("shop language %q, want en", s.Lang)
	}
	r.wa("Shree Ganesh Kirana", "what a lovely name", "② What should I call you?")
	r.wa("Sharma ji", "Okay Sharma ji", "③ Now give it a try")
	if s := r.shopNow(); !s.Onboarded || s.Lang != "en" {
		t.Fatalf("shop after setup: %+v", s)
	}
}

func TestPickingHindiByNameInAnyScript(t *testing.T) {
	for _, answer := range []string{"हिंदी", "hindi", "1", "Hindi mein baat karo"} {
		r := newShopRig(t)
		r.wa("Hello, I want to set up my shop", "Which language")
		r.wa(answer, "ठीक है, हिंदी में बात करते हैं", "① आपकी दुकान का नाम क्या है?")
		if s := r.shopNow(); s.Lang != "hi" {
			t.Fatalf("%q: shop language %q", answer, s.Lang)
		}
	}
	r := newShopRig(t)
	r.wa("hi")
	r.wa("angrezi", "① What's your shop called?")
}

func TestAComingSoonLanguageAsksForOneOrTwoAgain(t *testing.T) {
	r := newShopRig(t)
	r.wa("hi")
	for _, said := range []struct{ text, hi, en string }{
		{"Tamil", "तमिल जल्दी आ रही है 🙏 तब तक हिंदी या इंग्लिश में बात करें?", "Tamil is coming soon 🙏 Shall we talk in Hindi or English until then?"},
		{"kannada mein baat karo", "कन्नड़ जल्दी आ रही है", "Kannada is coming soon"},
		{"ನಮಸ್ಕಾರ", "कन्नड़ जल्दी आ रही है", "Kannada is coming soon"},
	} {
		rep := r.wa(said.text, said.hi, said.en, "1️⃣ हिंदी\n2️⃣ English")
		if strings.Contains(rep.Text, "①") || strings.Count(rep.Text, "जल्दी आ रही") != 1 {
			t.Fatalf("%q went on to the shop's name or said it twice: %q", said.text, rep.Text)
		}
		if s := r.shopNow(); s.Lang != "hi" {
			t.Fatalf("%q set the shop's language to %q", said.text, s.Lang)
		}
	}
	r.wa("ok", "बस 1 या 2 भेजिए", "1️⃣ हिंदी")
	r.wa("2", "① What's your shop called?")
}

func TestAnEntryFirstIsHeldInTheGuessedLanguage(t *testing.T) {
	r := newShopRig(t)
	rep := r.wa("Ramesh ko 200 udhaar", "पहले दुकान का नाम बता दीजिए, फिर Ramesh के ₹200 लिख दूँगी।", "① आपकी दुकान का नाम क्या है?")
	if strings.Contains(rep.Text, "भाषा") {
		t.Fatalf("an entry was held up by the language question: %q", rep.Text)
	}
	r.wa("Shree Ganesh Kirana", "② आपको क्या बुलाऊँ?")
	r.wa("Sharma ji", "Ramesh")
	if c := r.customers(); len(c) != 1 || c[0].Name != "Ramesh" || c[0].Balance != 200 {
		t.Fatalf("held entry: %+v", c)
	}
}

func TestAnEntryAfterTheLanguageQuestionIsHeldToo(t *testing.T) {
	r := newShopRig(t)
	r.wa("hi", "किस भाषा")
	r.wa("Ramesh ko 200 udhaar", "Ramesh के ₹200", "① आपकी दुकान का नाम क्या है?")
	r.wa("Shree Ganesh Kirana", "बहुत प्यारा नाम है")
}

func TestTheShopsNameFirstIsUsedForStepOne(t *testing.T) {
	r := newShopRig(t)
	rep := r.wa("Meri dukaan ka naam Shree Ganesh Kirana hai", "Shree Ganesh Kirana ✨", "② आपको क्या बुलाऊँ?")
	if strings.Contains(rep.Text, "भाषा") {
		t.Fatalf("the shop's name was held up by the language question: %q", rep.Text)
	}
	if s := r.shopNow(); s.Name != "Shree Ganesh Kirana" || s.Lang != "hi" {
		t.Fatalf("shop: %+v", s)
	}
}

func TestEnglishMidSetupRepeatsTheStepInEnglish(t *testing.T) {
	r := newShopRig(t)
	r.wa("hi")
	r.wa("1", "① आपकी दुकान का नाम क्या है?")
	r.wa("English mein baat karo", "Sure 🙂\n① What's your shop called?")
	r.wa("Shree Ganesh Kirana", "what a lovely name")
	r.wa("Hindi mein bolo", "ठीक है 🙂\n② आपको क्या बुलाऊँ?")
	if s := r.shopNow(); s.Lang != "hi" {
		t.Fatalf("shop language %q", s.Lang)
	}
	r.wa("Sharma ji")
	r.wa("English mein baat karo")
	if s := r.shopNow(); !s.Onboarded {
		t.Fatalf("shop: %+v", s)
	}
}

func TestAKannadaShopHearsHindiOnWhatsAppAndTheComingSoonLineOnce(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if err := r.st.SetLang(ctx, r.shop, "kn"); err != nil {
		t.Fatal(err)
	}
	rep := r.wa("Sharma ji ka kitna baaki hai?", "कन्नड़ जल्दी आ रही है 🙏", "Kannada is coming soon 🙏", "₹")
	if rep.Lang != "hi" || !strings.HasPrefix(rep.Speak, "कन्नड़ जल्दी") || strings.Contains(rep.Speak, "coming") {
		t.Fatalf("reply %q in %s, spoken %q", rep.Text, rep.Lang, rep.Speak)
	}
	if rep := r.wa("Sharma ji ka kitna baaki hai?", "₹"); strings.Contains(rep.Text, "जल्दी आ रही") {
		t.Fatalf("the coming-soon line came twice: %q", rep.Text)
	}
	if rep := r.wa("How much does Sharma ji owe?", "₹"); rep.Lang != "en" || strings.Contains(rep.Text, "coming soon") {
		t.Fatalf("an English message: %q in %s", rep.Text, rep.Lang)
	}
	r.wa("Tamil mein baat karo", "तमिल जल्दी आ रही है")
	if s := r.shopNow(); s.Lang != "kn" {
		t.Fatalf("WhatsApp changed the app's language to %q", s.Lang)
	}
	if err := r.st.SetLang(ctx, r.shop, "ta"); err != nil {
		t.Fatal(err)
	}
	r.wa("Sharma ji ka kitna baaki hai?", "तमिल जल्दी आ रही है")
	if rep := r.say("Sharma ji ka kitna baaki hai?"); strings.Contains(rep.Text, "जल्दी आ रही") {
		t.Fatalf("the app's chat got the WhatsApp line: %q", rep.Text)
	}
}

func TestAKannadaShopSetsUpOnWhatsAppInHindiAndKeepsKannada(t *testing.T) {
	r := newShopRig(t)
	if err := r.st.SetLang(context.Background(), r.shop, "kn"); err != nil {
		t.Fatal(err)
	}
	rep := r.wa("hi", "किस भाषा में बात करें?")
	if strings.Count(rep.Text, "जल्दी आ रही") != 1 {
		t.Fatalf("the welcome: %q", rep.Text)
	}
	r.wa("Shree Ganesh Kirana", "② आपको क्या बुलाऊँ?")
	if rep := r.wa("Sharma ji", "③"); strings.Contains(rep.Text, "जल्दी आ रही") {
		t.Fatalf("told again: %q", rep.Text)
	}
	if s := r.shopNow(); !s.Onboarded || s.Lang != "kn" {
		t.Fatalf("shop after setup: %+v", s)
	}
}

func TestLanguageLinesInHindiAndEnglish(t *testing.T) {
	for i, l := range []rich{rAskLang, rLangOptions, rLangHint, rLangChosen} {
		if text, _ := l.show.in("hi"); !hasDevanagari(text) {
			t.Errorf("line %d has no Devanagari for Hindi: %q", i, text)
		}
		if l.show.en == "" || l.voice.en == "" || l.voice.hiSpeak == "" {
			t.Errorf("line %d is missing a language: %+v", i, l)
		}
		for _, s := range []string{l.voice.hiSpeak, l.voice.en} {
			checkSpeakable(t, &Reply{Speak: s})
		}
	}
	for _, lang := range []string{"kn", "ta", "te", "mr", "xx"} {
		text, speak := soonLine(lang, "hi")
		if !hasDevanagari(text) || !strings.Contains(text, "coming soon") || strings.Contains(text, "%!") {
			t.Errorf("%s: %q", lang, text)
		}
		checkSpeakable(t, &Reply{Speak: speak})
	}
}
