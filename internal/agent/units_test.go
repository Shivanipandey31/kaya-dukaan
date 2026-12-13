package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/store"
	"github.com/dhananjay6561/kaya-dukaan/internal/units"
)

func (r *rig) stockOf(name string) (float64, map[string]float64) {
	r.t.Helper()
	ps, err := r.st.Products(context.Background(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	for _, p := range ps {
		if p.Name == name {
			return p.Stock, p.Packs
		}
	}
	r.t.Fatalf("no product %s", name)
	return 0, nil
}

func TestTheUnitSaidIsConvertedToTheProductsUnit(t *testing.T) {
	r := newRig(t)
	r.expect("2 kilo cheeni bik gayi", "Cheeni की 2 kilo घटा दी। अब 1 bori 48 kilo स्टॉक में है।")
	if got, _ := r.stockOf("Cheeni"); got != 98 {
		t.Fatalf("Cheeni stock %v, want 98 kilo (2 kilo off, not 2 bori)", got)
	}
	r.expect("250 gram dal bik gayi", "Toor dal की 250 gram घटा दी। अब 17.75 kilo स्टॉक में है।")
	r.expect("dedh kilo dal bik gayi", "Toor dal की डेढ़ kilo घटा दी। अब 16.25 kilo स्टॉक में है।")
	r.expect("ek darjan sabun bik gaya", "Sabun की 1 darjan घटा दी। अब 7 dibba स्टॉक में है।")
	r.expect("aate ki 2 bori aa gayi", "Aata की 2 bori जोड़ दी। अब 4 bori है।")
	if got, _ := r.stockOf("Aata"); got != 200 {
		t.Fatalf("Aata stock %v, want 200 kilo", got)
	}
}

func TestPauIsAQuarterKilo(t *testing.T) {
	r := newRig(t)
	r.expect("pau kilo dal bik gayi", "अब 17.75 kilo स्टॉक में है।")
	r.expect("ek pau dal bik gayi", "अब 17.5 kilo स्टॉक में है।")
	r.expect("teen pau dal bik gayi", "अब 16.75 kilo स्टॉक में है।")
	if got, _ := r.stockOf("Toor dal"); got != 16.75 {
		t.Fatalf("Toor dal stock %v, want 16.75 kilo", got)
	}
}

func TestAnUnknownPackSizeIsAskedOnceAndKept(t *testing.T) {
	r := newRig(t)
	r.expect("dal ki 2 bori aa gayi", "Toor dal: 1 bori में कितने kilo होते हैं?")
	if got, _ := r.stockOf("Toor dal"); got != 18 {
		t.Fatalf("the stock moved before the pack size was known: %v", got)
	}
	r.expect("30", "याद रख लिया: 1 bori में 30 kilo।\nToor dal की 2 bori जोड़ दी। अब 2 bori 18 kilo है।")
	got, packs := r.stockOf("Toor dal")
	if got != 78 || packs["bori"] != 30 {
		t.Fatalf("after the answer: stock %v, packs %v; want 78 and a 30 kilo bori", got, packs)
	}
	r.expect("dal ki 1 bori aa gayi", "Toor dal की 1 bori जोड़ दी। अब 3 bori 18 kilo है।")
}

func TestAPackQuestionIsNotAnsweredByTheNextStockLine(t *testing.T) {
	r := newRig(t)
	r.expect("dal ki 2 bori aa gayi", "1 bori में कितने kilo")
	r.expect("cheeni ki 1 bori aa gayi", "Cheeni की 1 bori जोड़ दी।")
	if _, packs := r.stockOf("Toor dal"); len(packs) != 0 {
		t.Fatalf("the next stock line was taken as the pack size: %v", packs)
	}
}

func TestSellingMoreThanThereIsIsSaid(t *testing.T) {
	r := newRig(t)
	r.expect("dal ki 20 kilo bik gayi", "Toor dal की 20 kilo घटानी थी, पर स्टॉक में सिर्फ़ 18 kilo था। अब Toor dal का स्टॉक खत्म हो गया।")
	r.expect("dal 1 kilo bik gayi", "Toor dal का स्टॉक पहले से खत्म है, कुछ नहीं घटाया।")
	if got, _ := r.stockOf("Toor dal"); got != 0 {
		t.Fatalf("stock %v, want 0", got)
	}
}

func TestUndoPutsBackADecimalMove(t *testing.T) {
	r := newRig(t)
	r.expect("dedh kilo dal bik gayi", "अब 16.5 kilo")
	r.expect("galat hai, hata do", "हटा")
	if got, _ := r.stockOf("Toor dal"); got != 18 {
		t.Fatalf("stock after undo %v, want 18", got)
	}
}

func TestAnOrderIsWrittenInWholePacks(t *testing.T) {
	r := newRig(t)
	r.expect("aata khatam, order bhej do", "Gupta Traders को 10 bori Aata का ऑर्डर भेजूँ?")
	r.expect("haan", "ऑर्डर")
	o := r.orders()
	if len(o) != 1 || o[0].Qty != 10 || o[0].Unit != "bori" {
		t.Fatalf("orders %+v, want 10 bori", o)
	}
	r.expect("dedh kilo dal mangwa do", "Gupta Traders को डेढ़ kilo Toor dal का ऑर्डर भेजूँ?")
}

func TestAPackSizeCanBeToldWithoutBeingAsked(t *testing.T) {
	r := newRig(t)
	r.expect("dal ki 1 bori 30 kilo ki hoti hai", "याद रख लिया: 1 bori में 30 kilo।")
	if _, packs := r.stockOf("Toor dal"); packs["bori"] != 30 {
		t.Fatalf("packs %v, want a 30 kilo bori", packs)
	}
	r.expect("dal ki 2 bori aa gayi", "Toor dal की 2 bori जोड़ दी। अब 2 bori 18 kilo है।")
	r.expect("sabun ka 1 peti 10 bottle ka hota hai", "Sabun का स्टॉक piece में गिनते हैं।")
	if _, packs := r.stockOf("Sabun"); len(packs) != 1 {
		t.Fatalf("an unrelated pack was saved: %v", packs)
	}
}

func TestTheModelIsToldHowEachProductIsCounted(t *testing.T) {
	if got := productDetail(store.Product{Unit: "kilo", Packs: units.Packs{"quintal": 100, "bori": 50}}); got != "kilo; 1 bori = 50 kilo; 1 quintal = 100 kilo" {
		t.Fatalf("detail %q", got)
	}
	if got := productDetail(store.Product{Unit: "piece"}); got != "piece" {
		t.Fatalf("detail with no packs %q", got)
	}
}

func TestHindiUnitsAreUnderstood(t *testing.T) {
	r := newRig(t)
	r.expect("2 बोरी चीनी बिक गई", "Cheeni का स्टॉक खत्म हो गया")
	r.expect("250 ग्राम दाल बिक गई", "Toor dal की 250 gram घटा दी। अब 17.75 kilo स्टॉक में है।")
	r.expect("2 पेटी तेल आई", "Sarson tel की 2 peti जोड़ दी।")
	if got, packs := r.stockOf("Sarson tel"); got != 60 || len(packs) != 1 || packs["peti"] != 12 {
		t.Fatalf("tel after 2 पेटी: stock %v, packs %v; want 60 and only the 12 bottle peti", got, packs)
	}
}

func TestThePackAnswerIsReadWithItsUnit(t *testing.T) {
	r := newRig(t)
	r.expect("dal ki 2 bori aa gayi", "Toor dal: 1 bori में कितने kilo होते हैं?")
	r.expect("30000 gram", "याद रख लिया: 1 bori में 30000 gram।")
	if got, packs := r.stockOf("Toor dal"); got != 78 || packs["bori"] != 30 {
		t.Fatalf("after 30000 gram: stock %v, packs %v; want 78 and a 30 kilo bori", got, packs)
	}
	r = newRig(t)
	r.expect("dal ki 2 bori aa gayi", "1 bori में कितने kilo")
	r.expect("pachaas kilo ki ek bori", "याद रख लिया: 1 bori में 50 kilo।")
	if _, packs := r.stockOf("Toor dal"); packs["bori"] != 50 {
		t.Fatalf("'pachaas kilo ki ek bori' saved %v, want a 50 kilo bori", packs)
	}
}

func TestOnlyAPlainAnswerAnswersThePackQuestion(t *testing.T) {
	r := newRig(t)
	r.expect("dal ki 2 bori aa gayi", "1 bori में कितने kilo")
	rep := r.expect("tel ki 1 peti 15 bottle ki hoti hai", "(Toor dal की 2 bori स्टॉक में नहीं लिखी: 1 bori का साइज़ नहीं मिला।)")
	if !strings.Contains(rep.Text, "याद रख लिया: 1 peti में 15 bottle।") {
		t.Fatalf("tel's pack was not saved: %q", rep.Text)
	}
	if got, packs := r.stockOf("Toor dal"); got != 18 || len(packs) != 0 {
		t.Fatalf("dal took tel's pack: stock %v, packs %v", got, packs)
	}
	r.expect("dal ki 2 bori aa gayi", "1 bori में कितने kilo")
	r.expect("500 jama", "(Toor dal की 2 bori स्टॉक में नहीं लिखी")
	if got, packs := r.stockOf("Toor dal"); got != 18 || len(packs) != 0 {
		t.Fatalf("'500 jama' was taken as the bori size: stock %v, packs %v", got, packs)
	}
}

func TestAnAnswerThatDoesNotFitIsAskedAgain(t *testing.T) {
	r := newRig(t)
	r.expect("dal ki 2 bori aa gayi", "1 bori में कितने kilo")
	r.expect("12 bottle", "Toor dal का स्टॉक kilo में गिनते हैं। ऐसे बताइए: 1 bori में कितने kilo।")
	r.expect("30", "याद रख लिया: 1 bori में 30 kilo।")
	if got, _ := r.stockOf("Toor dal"); got != 78 {
		t.Fatalf("stock %v, want 78 after the second answer", got)
	}
}

func TestAPackSizeCanBeUndone(t *testing.T) {
	r := newRig(t)
	r.expect("dal ki 2 bori aa gayi", "1 bori में कितने kilo")
	r.expect("3", "याद रख लिया: 1 bori में 3 kilo।")
	r.expect("galat hai, hata do", "हटा दिया: Stock: +6 kilo Toor dal")
	r.expect("galat hai, hata do", "हटा दिया: Pack: 1 bori = 3 kilo Toor dal")
	if got, packs := r.stockOf("Toor dal"); got != 18 || len(packs) != 0 {
		t.Fatalf("after two undos: stock %v, packs %v; want 18 and no bori", got, packs)
	}
	r.expect("dal ki 1 bori aa gayi", "1 bori में कितने kilo")

	r = newRig(t)
	before := r.say("Ramesh bhaiya ka kitna baaki hai?").Text
	r.expect("cheeni ki 1 bori 30 kilo ki hoti hai", "याद रख लिया: 1 bori में 30 kilo।")
	r.expect("galat hai, hata do", "हटा दिया: Pack: 1 bori = 30 kilo Cheeni")
	if _, packs := r.stockOf("Cheeni"); packs["bori"] != 50 {
		t.Fatalf("undo left Cheeni's packs at %v, want the 50 kilo bori back", packs)
	}
	if after := r.say("Ramesh bhaiya ka kitna baaki hai?").Text; after != before {
		t.Fatalf("undoing a pack changed the khata:\n%s\n%s", before, after)
	}
}

func TestAFixedSizeIsNotNotedAndCannotUndoTheKhata(t *testing.T) {
	r := newRig(t)
	r.expect("Ramesh bhaiya ne 200 udhaar liya", "200")
	before, _ := r.balanceOf("Ramesh Yadav")
	rep := r.expect("parle ki 1 darjan mein 12 packet hote hain", "1 darjan में हमेशा 12 packet होते हैं, इसे याद रखने की ज़रूरत नहीं।")
	if strings.Contains(rep.Text, "याद रख लिया") || len(rep.Options) != 0 {
		t.Fatalf("a fixed size was answered as saved, with options %v: %q", rep.Options, rep.Text)
	}
	if _, packs := r.stockOf("Parle-G"); len(packs) != 1 || packs["dibba"] != 24 {
		t.Fatalf("Parle-G's packs changed: %v", packs)
	}
	for _, o := range rep.Options {
		r.say(o)
	}
	if after, _ := r.balanceOf("Ramesh Yadav"); after != before {
		t.Fatalf("Ramesh's balance went from %d to %d", before, after)
	}
}

func TestAPackAnswerAboutTheOtherUnitIsTurnedRound(t *testing.T) {
	r := newRig(t)
	r.expect("2 लीटर तेल बिका", "Sarson tel: 1 litre में कितने bottle होते हैं?")
	r.expect("1 bottle 500 ml ki hoti hai", "याद रख लिया: 1 bottle में 500 ml।\nSarson tel की 2 litre घटा दी।")
	if got, _ := r.stockOf("Sarson tel"); got != 32 {
		t.Fatalf("Sarson tel stock %v, want 32 bottle (2 litre is 4 half-litre bottles)", got)
	}
}

func TestATellingOfAFixedSizeAsksThePackQuestionAgain(t *testing.T) {
	r := newRig(t)
	r.expect("2 लीटर तेल बिका", "1 litre में कितने bottle")
	r.expect("1 litre mein 1000 ml", "1 litre में हमेशा 1000 ml होते हैं, इसे याद रखने की ज़रूरत नहीं।\nSarson tel: 1 litre में कितने bottle होते हैं?")
	r.expect("2", "याद रख लिया: 1 litre में 2 bottle।")
}

func TestAHelpersPackUndoKeepsTheOwnersLaterSize(t *testing.T) {
	r := newRig(t)
	h := r.helper("919800000013")
	if rep := r.as(h, "dal ki 1 bori 30 kilo ki hoti hai"); !strings.Contains(rep.Text, "याद रख लिया: 1 bori में 30 kilo।") {
		t.Fatalf("helper's size: %q", rep.Text)
	}
	r.expect("dal ki 1 bori 50 kilo ki hoti hai", "याद रख लिया: 1 bori में 50 kilo।")
	if rep := r.as(h, "galat hai, hata do"); !strings.Contains(rep.Text, "इसके बाद Toor dal का साइज़ फिर बदला गया है, इसलिए ये नहीं हटाया।") {
		t.Fatalf("the helper's old size was undone over the owner's: %q", rep.Text)
	}
	if _, packs := r.stockOf("Toor dal"); packs["bori"] != 50 {
		t.Fatalf("Toor dal's packs %v, want the owner's 50 kilo bori", packs)
	}
	r.expect("galat hai, hata do", "हटा दिया: Pack: 1 bori = 50 kilo Toor dal")
	if rep := r.as(h, "galat hai, hata do"); !strings.Contains(rep.Text, "हटा दिया: Pack: 1 bori = 30 kilo Toor dal") {
		t.Fatalf("once the owner's size is undone, the helper's is the newest and can go: %q", rep.Text)
	}
	if _, packs := r.stockOf("Toor dal"); len(packs) != 0 {
		t.Fatalf("Toor dal's packs %v, want none", packs)
	}
}

func TestAPackCanBeCorrectedBySayingItAgain(t *testing.T) {
	r := newRig(t)
	r.expect("cheeni ki 1 bori 25 kilo ki hoti hai", "याद रख लिया: 1 bori में 25 kilo।")
	if _, packs := r.stockOf("Cheeni"); packs["bori"] != 25 {
		t.Fatalf("packs %v, want a 25 kilo bori", packs)
	}
	r.expect("cheeni ki 1 quintal 4 bori ki hoti hai", "याद रख लिया: 1 quintal में 4 bori।")
	if _, packs := r.stockOf("Cheeni"); packs["bori"] != 25 || packs["quintal"] != 0 {
		t.Fatalf("1 quintal = 4 bori saved %v, want a 25 kilo bori and no quintal", packs)
	}
}

func TestStockSaidBackIsNotTakenForAPackSize(t *testing.T) {
	r := newRig(t)
	for _, text := range []string{"cheeni 1 bori 48 kilo hai", "cheeni 1 bori 20 kilo bachi hai", "cheeni ka stock 1 bori 20 kilo hai"} {
		r.say(text)
		if _, packs := r.stockOf("Cheeni"); packs["bori"] != 50 {
			t.Fatalf("%q changed Cheeni's bori to %v", text, packs)
		}
	}
}

func TestAnAmountInTwoParts(t *testing.T) {
	r := newRig(t)
	r.expect("1 bori 48 kilo cheeni aa gayi", "Cheeni की 1 bori 48 kilo जोड़ दी। अब 3 bori 48 kilo है।")
	if got, _ := r.stockOf("Cheeni"); got != 198 {
		t.Fatalf("stock %v, want 198", got)
	}
	r.expect("dal 2 kilo 500 gram bik gayi", "Toor dal की 2 kilo 500 gram घटा दी। अब 15.5 kilo स्टॉक में है।")
}

func TestAnImpossibleAmountWritesNothing(t *testing.T) {
	r := newRig(t)
	r.expect("aata ki 1500000000 bori aa gayi", "10000 से ज़्यादा नहीं")
	r.expect("aata ki 300 bori aa gayi", "10000 से ज़्यादा नहीं")
	if got, _ := r.stockOf("Aata"); got != 100 {
		t.Fatalf("stock %v, want 100", got)
	}
}
