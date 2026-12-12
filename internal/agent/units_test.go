package agent

import (
	"context"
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
