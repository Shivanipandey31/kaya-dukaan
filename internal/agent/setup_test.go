package agent

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

func (r *rig) balanceOf(name string) (int64, bool) {
	r.t.Helper()
	for _, c := range r.customers() {
		if c.Name == name {
			return c.Balance, true
		}
	}
	return 0, false
}

// pause makes the shop's setup look like it was left alone for 20 minutes.
func (r *rig) pause() {
	r.t.Helper()
	ctx := context.Background()
	for _, q := range []string{
		`UPDATE messages SET created_at = created_at - interval '20 minutes' WHERE shop_id = $1`,
		`UPDATE pending SET created_at = created_at - interval '20 minutes' WHERE shop_id = $1`,
	} {
		if _, err := r.pool.Exec(ctx, q, r.shop); err != nil {
			r.t.Fatal(err)
		}
	}
}

func TestSetupTurnsAwayAnswersThatAreNotAName(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	for _, text := range []string{"help", "what can you do?", "aap kaun ho", "ok", "12345", "Ramesh ka kitna baaki hai"} {
		rep := r.expect(text, "① बस दुकान का नाम बोलिए")
		if strings.Contains(rep.Text, "✨") || r.shopNow().Name != "" {
			t.Fatalf("%q was taken as the shop's name: %q", text, rep.Text)
		}
	}
	r.expect("Shree Ganesh Kirana", "②")
	r.expect("kaun ho aap?", "② बस इतना बताइए कि आपको क्या बुलाऊँ")
	if r.shopNow().Onboarded {
		t.Fatal("a question finished setup")
	}
}

func TestSetupShopNameCanBeCorrected(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.expect("Ganesh Kirna", "Ganesh Kirna ✨")
	r.expect("naam galat hai", "ठीक है, फिर से बताइए 🙂\n① आपकी दुकान का नाम क्या है?")
	if s := r.shopNow(); s.Name != "" || s.Onboarded {
		t.Fatalf("shop after correcting the name: %+v", s)
	}
	r.expect("Shree Ganesh Kirana", "Shree Ganesh Kirana ✨")
	r.say("Sharma ji")
	if s := r.shopNow(); s.Name != "Shree Ganesh Kirana" {
		t.Fatalf("shop name %q", s.Name)
	}
}

func TestHeldEntryIsWrittenWhenAnotherEntryComesAtTheOwnerQuestion(t *testing.T) {
	r := newShopRig(t)
	r.say("Ramesh ne 200 ka udhaar liya")
	r.say("Balaji Stores")
	rep := r.expect("Suresh ne 100 ka udhaar liya", "Suresh नया ग्राहक है। नया खाता खोलूँ?")
	if b, ok := r.balanceOf("Ramesh"); !ok || b != 200 {
		t.Fatalf("the held entry was dropped: Ramesh %d %v", b, ok)
	}
	if !strings.HasPrefix(rep.Text, "✅ लिख दिया!\n🎉") || !strings.HasSuffix(rep.Text, "Suresh नया ग्राहक है। नया खाता खोलूँ?") || len(rep.Options) != 2 {
		t.Fatalf("reply should celebrate Ramesh's entry, then end with the question about Suresh: %q %v", rep.Text, rep.Options)
	}
	if wa := rep.WhatsAppText(); !strings.HasPrefix(wa, "✅ लिख दिया!\n```📒 Ramesh") {
		t.Fatalf("whatsapp card: %q", wa)
	}
	r.expect("haan", "Suresh के खाते में ₹100")
	if b, _ := r.balanceOf("Suresh"); b != 100 {
		t.Fatalf("Suresh %d", b)
	}
}

func TestSecondEntryBeforeSetupDoesNotReplaceTheFirst(t *testing.T) {
	r := newShopRig(t)
	r.expect("Ramesh ne 200 ka udhaar liya", "Ramesh के ₹200")
	r.expect("Suresh ne 100 diye", "Suresh के ₹100 जमा कर लूँगी")
	r.say("Balaji Stores")
	rep := r.expect("skip", "कोई बात नहीं 🙂")
	if b, _ := r.balanceOf("Ramesh"); b != 200 {
		t.Fatalf("Ramesh %d, want 200", b)
	}
	if b, _ := r.balanceOf("Suresh"); b != -100 {
		t.Fatalf("Suresh %d, want -100", b)
	}
	if wa := rep.WhatsAppText(); !strings.Contains(wa, "✅ लिख दिया!\n```📒 Ramesh") {
		t.Fatalf("the card should sit under its own line: %q", wa)
	}
}

func TestNahiDropsTheHeldEntry(t *testing.T) {
	r := newShopRig(t)
	r.say("Ramesh ne 200 ka udhaar liya")
	r.expect("nahi", "ठीक है, वो नहीं लिखूँगी।\n① आपकी दुकान का नाम क्या है?")
	r.say("Balaji Stores")
	r.expect("skip", "③")
	if len(r.customers()) != 0 {
		t.Fatal("a dropped entry was written")
	}
}

func TestCancelBeforeTheFirstEntryAsksForOneAgain(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.say("Balaji Stores")
	r.say("skip")
	r.expect("200 likh do", "किसके खाते में")
	r.expect("nahi", "ठीक है, कैंसल कर दिया।\n③ अब एक बार ट्राई कीजिए")
}

func TestSetupKeepsLanguageWordsInNames(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.expect("Punjabi Dhaba", "Punjabi Dhaba ✨ बहुत प्यारा नाम है!")
	r.expect("Tamil Selvan", "ठीक है Tamil Selvan 🙂")
	if s := r.shopNow(); s.Name != "Punjabi Dhaba" || s.OwnerName != "Tamil Selvan" || s.Lang != "hi" {
		t.Fatalf("shop: %+v", s)
	}
	other, err := r.st.CreateShop(context.Background(), "919800000098")
	if err != nil {
		t.Fatal(err)
	}
	r.shop = other.ID
	r.say("hi")
	r.expect("Bangla Sweet House", "Bangla Sweet House ✨")
	if s := r.shopNow(); s.Lang != "hi" {
		t.Fatalf("a shop name switched the language to %q", s.Lang)
	}
}

func TestSetupTakesTwoAnswersInOneMessage(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.expect("Shree Ganesh Kirana, main Sharma hoon", "Shree Ganesh Kirana ✨ बहुत प्यारा नाम है!\nठीक है Sharma 🙂\n③")
	if s := r.shopNow(); !s.Onboarded || s.OwnerName != "Sharma" {
		t.Fatalf("shop: %+v", s)
	}
}

func TestSetupEchoesADevanagariOwnerName(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.say("श्री गणेश किराना")
	r.expect("मैं शर्मा जी हूँ", "ठीक है शर्मा जी 🙂")
}

func TestFirstMessageWithTheShopName(t *testing.T) {
	r := newShopRig(t)
	rep := r.expect("meri dukaan ka naam Balaji Stores hai", "Balaji Stores ✨ बहुत प्यारा नाम है!\n② आपको क्या बुलाऊँ?")
	if !strings.HasPrefix(rep.Text, "नमस्ते 🙏") {
		t.Fatalf("Kaya should still say who she is: %q", rep.Text)
	}
	if s := r.shopNow(); s.Name != "Balaji Stores" {
		t.Fatalf("shop name %q", s.Name)
	}
}

func TestSetupSurvivesAPause(t *testing.T) {
	r := newShopRig(t)
	r.say("Ramesh ne 200 ka udhaar liya")
	r.say("Balaji Stores")
	r.pause()
	r.expect("Sharma ji", "ठीक है Sharma ji 🙂\n✅ लिख दिया!")
	if b, _ := r.balanceOf("Ramesh"); b != 200 {
		t.Fatalf("the held entry was lost in the pause: %d", b)
	}
}

func TestSetupStartsAgainGentlyAfterAPause(t *testing.T) {
	r := newShopRig(t)
	r.say("hi")
	r.pause()
	rep := r.expect("hello", "चलिए, फिर से शुरू करते हैं 🙂\n① आपकी दुकान का नाम क्या है?")
	if strings.Contains(rep.Text, "मुनीम") {
		t.Fatalf("the whole welcome came again: %q", rep.Text)
	}
}

var tipRe = regexp.MustCompile(`(?m)^(💰|🔍|📦|↩️) "([^"]+)"$`)

// Every tip on the first entry is something the owner can say straight back, in a brand-new shop.
func TestEveryTipWorksInAFreshShop(t *testing.T) {
	for _, c := range []struct{ first, name, owner, entry string }{
		{"hi", "Balaji Stores", "skip", "Ramesh ne 200 ka udhaar liya"},
		{"Hello, I want to set up my shop", "Balaji Stores", "skip", "Ramesh took 200 on credit"},
	} {
		r := newShopRig(t)
		r.say(c.first)
		r.say(c.name)
		r.say(c.owner)
		rep := r.expect(c.entry, "🎉")
		tips := tipRe.FindAllStringSubmatch(rep.Text, -1)
		if len(tips) != 3 {
			t.Fatalf("%s: want three tips and no stock tip in a shop with no products, got %q", c.entry, rep.Text)
		}
		want := map[string]string{"💰": nlu.Payment, "🔍": nlu.Balance, "↩️": nlu.Undo}
		for _, tip := range tips {
			got := r.say(tip[2])
			if got.Intent == nil || got.Intent.Type != want[tip[1]] {
				t.Errorf("tip %q was read as %+v: %q", tip[2], got.Intent, got.Text)
			}
		}
	}
}

func TestStockTipNamesTheShopsProduct(t *testing.T) {
	tr := &turn{a: &Agent{}, lang: "hi", data: shopData{products: []store.Product{{Name: "Aata"}}}}
	r := tr.firstKhata(&Reply{}, &store.Customer{Name: "Ramesh", Balance: 200}, "credit", 200, "Ramesh")
	if !strings.Contains(r.Text, `📦 "Aata कितना बचा है?"`) {
		t.Fatalf("stock tip: %q", r.Text)
	}
	checkSpeakable(t, r)
}

type fakeTranslator struct{ text string }

func (f fakeTranslator) ChatJSON(context.Context, string, string) (string, error) {
	out, err := json.Marshal(map[string]string{"text": f.text})
	return string(out), err
}

func TestTranslatedRepliesSpeakWithoutEmojis(t *testing.T) {
	a := &Agent{Translate: fakeTranslator{"ನಮಸ್ತೆ 🙏 ನಾನು ಕಾಯಾ.\nಸೆಟಪ್ 30 ಸೆಕೆಂಡ್ ⏱️\n① ನಿಮ್ಮ ಅಂಗಡಿಯ ಹೆಸರು ಏನು?\n↩️ `📒` *ok* ✅"}}
	r := sayRich(rIntro.then(rPitch).then(rAskShop), "kn")
	a.finish(context.Background(), r)
	if !strings.Contains(r.Text, "🙏") {
		t.Fatalf("the shown text should keep its emojis: %q", r.Text)
	}
	checkSpeakable(t, r)
	if want := "ನಮಸ್ತೆ ನಾನು ಕಾಯಾ. ಸೆಟಪ್ 30 ಸೆಕೆಂಡ್ ನಿಮ್ಮ ಅಂಗಡಿಯ ಹೆಸರು ಏನು? ok"; r.Speak != want {
		t.Fatalf("speak %q\nwant  %q", r.Speak, want)
	}
}
