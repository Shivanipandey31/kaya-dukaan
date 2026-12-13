package agent

import (
	"context"
	"strings"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
)

// On WhatsApp Kaya speaks Hindi and English only. Kannada, Tamil and the rest are coming: a shop
// that picked one in the app, or a message asking for one or written in one, gets Hindi (English
// when the message was English) and a line saying the language is coming soon.

// spoken reports a language Kaya speaks on WhatsApp.
func spoken(lang string) bool { return lang == "hi" || lang == "en" }

// whatsappLang is the language of a WhatsApp reply for a message read as lang, and the language
// that is not spoken yet, "" when lang is.
func whatsappLang(lang, text, shopLang string) (reply, soon string) {
	if spoken(lang) {
		return lang, ""
	}
	switch {
	case nlu.EnglishSentence(text):
		return "en", lang
	case spoken(shopLang):
		return shopLang, lang
	}
	return "hi", lang
}

// askedSoon is a language not spoken yet that the message asks for or is written in, "" for none.
func askedSoon(text string) string {
	for _, l := range []string{nlu.AskedLang(text), nlu.ScriptLang(text)} {
		if l != "" && !spoken(l) {
			return l
		}
	}
	return ""
}

// langChoice reads an answer to the language question: 1 or 2, or a language's name in any script.
// It is "" when the message names no language.
func langChoice(text string) string {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(text), ".!🙏 ")) {
	case "1", "1️⃣", "१", "ek", "one", "pehla":
		return "hi"
	case "2", "2️⃣", "२", "do", "two", "doosra", "dusra":
		return "en"
	}
	if l := nlu.AskedLang(text); l != "" {
		return l
	}
	if l := nlu.ScriptLang(text); l != "" && !spoken(l) {
		return l
	}
	return ""
}

// langNames are the languages still to come, as the Hindi line names them.
var langNames = map[string]string{"kn": "कन्नड़", "ta": "तमिल", "te": "तेलुगु", "bn": "बांग्ला", "gu": "गुजराती", "pa": "पंजाबी", "ml": "मलयालम", "mr": "मराठी"}

// soonLine says lang is coming soon, shown in Hindi and in English both, since the reader asked for
// neither. Only the reply's own language is spoken, without the emoji.
func soonLine(lang, replyLang string) (text, speak string) {
	name, hi := nlu.LangName(lang), langNames[lang]
	if name == "" || hi == "" {
		name, hi = "This language", "ये भाषा"
	}
	show := lSoon.show.f(hi, name)
	voice := lSoon.voice.f(hi, name)
	text = show.hiSpeak + "\n" + show.en
	if replyLang == "en" {
		return text, voice.en
	}
	return text, voice.hiSpeak
}

var (
	lSoon = rich{
		line{"%[2]s jaldi aa rahi hai 🙏 Tab tak Hindi ya English mein baat karein?", "%[1]s जल्दी आ रही है 🙏 तब तक हिंदी या इंग्लिश में बात करें?", "%[2]s is coming soon 🙏 Shall we talk in Hindi or English until then?"},
		line{"%[2]s jaldi aa rahi hai. Tab tak Hindi ya English mein baat karein?", "%[1]s जल्दी आ रही है। तब तक हिंदी या इंग्लिश में बात करें?", "%[2]s is coming soon. Shall we talk in Hindi or English until then?"},
	}
	rAskLang = rich{
		line{
			"Kaunsi bhasha mein baat karein?\n\n1️⃣ हिंदी\n2️⃣ English\n\nKannada, Tamil aur aur bhi bhashayein jaldi aa rahi hain ✨",
			"किस भाषा में बात करें?\n\n1️⃣ हिंदी\n2️⃣ English\n\nकन्नड़, तमिल और भी भाषाएँ जल्दी आ रही हैं ✨",
			"Which language shall we talk in?\n\n1️⃣ हिंदी\n2️⃣ English\n\nKannada, Tamil and more languages are coming soon ✨",
		},
		line{
			"Kaunsi bhasha mein baat karein? Hindi ke liye ek bhejiye, English ke liye do.",
			"किस भाषा में बात करें? हिंदी के लिए एक भेजिए, इंग्लिश के लिए दो।",
			"Which language shall we talk in? Send one for Hindi, two for English.",
		},
	}
	rLangOptions = rich{
		line{"1️⃣ हिंदी\n2️⃣ English", "1️⃣ हिंदी\n2️⃣ English", "1️⃣ हिंदी\n2️⃣ English"},
		line{"Hindi ke liye ek bhejiye, English ke liye do.", "हिंदी के लिए एक भेजिए, इंग्लिश के लिए दो।", "Send one for Hindi, two for English."},
	}
	rLangHint = rich{
		line{"Bas 1 ya 2 bhejiye 🙂", "बस 1 या 2 भेजिए 🙂", "Just send 1 or 2 🙂"},
		line{"Bas ek ya do bhejiye.", "बस एक या दो भेजिए।", "Just send one or two."},
	}
	rLangChosen = rich{
		line{"Theek hai, Hindi mein baat karte hain 🙂", "ठीक है, हिंदी में बात करते हैं 🙂", "Great, let's talk in English 🙂"},
		line{"Theek hai, Hindi mein baat karte hain.", "ठीक है, हिंदी में बात करते हैं।", "Great, let's talk in English."},
	}
)

func (t *turn) whatsapp() bool { return t.in.Source == "whatsapp" }

// langAnswer reads the answer to the language question asked at the start of setup. done is false
// when the message is a khata entry or the shop's name instead: setup goes on in the guessed
// language, as if the question was not asked.
func (t *turn) langAnswer(ctx context.Context, s *setupState) (r *Reply, done bool, err error) {
	choice := langChoice(t.text)
	switch {
	case spoken(choice):
		s.LangAsked = false
		if choice != t.shop.Lang {
			if err := t.a.Store.SetLang(ctx, t.shop.ID, choice); err != nil {
				return nil, true, err
			}
			t.shop.Lang = choice
		}
		t.lang = choice
		if err := t.setPending(ctx, pendOnboard, *s); err != nil {
			return nil, true, err
		}
		next := rLangChosen.then(rPitch)
		if len(s.Held) > 0 {
			next = next.then(rHeldWaiting.fl(heldList(s.Held)))
		}
		return sayRich(next.then(rAskShop), t.lang).with("ask", nil), true, nil
	case choice != "":
		t.soonSaid = true
		text, speak := soonLine(choice, t.lang)
		opts := sayRich(rLangOptions, t.lang)
		return (&Reply{Text: text + "\n\n" + opts.Text, Speak: speak + " " + opts.Speak, Lang: t.lang}).with("ask", nil), true, nil
	case isEntry(t.intent), t.intent.Type == nlu.Onboard && strings.TrimSpace(t.intent.ShopName) != "":
		s.LangAsked = false
		return nil, false, nil
	}
	return sayRich(rLangHint.then(rLangOptions), t.lang).with("ask", nil), true, nil
}

// askLang is the welcome on WhatsApp: who Kaya is, then the language question.
func (t *turn) askLang(ctx context.Context, s setupState) (*Reply, error) {
	if !spoken(t.shop.Lang) {
		if _, err := t.a.Store.LangSoonOnce(ctx, t.shop.ID); err != nil {
			return nil, err
		}
	}
	s.LangAsked = true
	if err := t.setPending(ctx, pendOnboard, s); err != nil {
		return nil, err
	}
	t.soonSaid = true
	return sayRich(rIntro.then(rAskLang), t.lang).with("welcome", nil), nil
}

// tellSoon puts the coming-soon line above a WhatsApp reply: whenever the message asked for a
// language not spoken yet or was written in one, and once for a shop whose language, picked in the
// app, is one.
func (a *Agent) tellSoon(ctx context.Context, t *turn, r *Reply) error {
	if r == nil || !t.whatsapp() || t.soonSaid {
		return nil
	}
	lang := askedSoon(t.text)
	if lang == "" && !spoken(t.shop.Lang) && t.shop.Lang != "" {
		first, err := a.Store.LangSoonOnce(ctx, t.shop.ID)
		if err != nil || !first {
			return err
		}
		lang = t.shop.Lang
	}
	if lang == "" {
		return nil
	}
	text, speak := soonLine(lang, r.Lang)
	if r.Ledger != "" {
		r.cardAt += strings.Count(text, "\n") + 1
	}
	r.Text, r.Speak = text+"\n"+r.Text, strings.TrimSpace(speak+" "+r.Speak)
	return nil
}
