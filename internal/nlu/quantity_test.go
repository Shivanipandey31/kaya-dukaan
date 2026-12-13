package nlu

import (
	"context"
	"strings"
	"testing"
)

var qtyCtx = Context{Products: []Candidate{
	{ID: 1, Name: "Toor dal", Aliases: []string{"dal", "daal"}},
	{ID: 2, Name: "Cheeni", Aliases: []string{"cheeni", "chini", "sugar"}},
	{ID: 3, Name: "Sabun", Aliases: []string{"sabun", "soap"}},
	{ID: 4, Name: "Aata", Aliases: []string{"aata", "atta"}},
}}

func TestQuantitiesWithUnits(t *testing.T) {
	for _, c := range []struct {
		text, intent, product string
		qty                   float64
		unit                  string
	}{
		{"2 kilo cheeni bik gayi", StockOut, "Cheeni", 2, "kilo"},
		{"250 gram dal bik gayi", StockOut, "Toor dal", 250, "gram"},
		{"1.5 kilo dal bik gayi", StockOut, "Toor dal", 1.5, "kilo"},
		{"dedh kilo dal bik gayi", StockOut, "Toor dal", 1.5, "kilo"},
		{"dhai kilo dal bik gayi", StockOut, "Toor dal", 2.5, "kilo"},
		{"aadha kilo dal bik gayi", StockOut, "Toor dal", 0.5, "kilo"},
		{"sava do kilo dal bik gayi", StockOut, "Toor dal", 2.25, "kilo"},
		{"sava 2 kilo dal bik gayi", StockOut, "Toor dal", 2.25, "kilo"},
		{"paune do kilo dal bik gayi", StockOut, "Toor dal", 1.75, "kilo"},
		{"sade teen kilo dal bik gayi", StockOut, "Toor dal", 3.5, "kilo"},
		{"sava kilo dal bik gayi", StockOut, "Toor dal", 1.25, "kilo"},
		{"paav kilo dal bik gayi", StockOut, "Toor dal", 0.25, "kilo"},
		{"ek paav dal bik gayi", StockOut, "Toor dal", 1, "paav"},
		{"pau kilo dal bik gayi", StockOut, "Toor dal", 0.25, "kilo"},
		{"ek pau dal bik gayi", StockOut, "Toor dal", 1, "pau"},
		{"teen pau dal bik gayi", StockOut, "Toor dal", 3, "pau"},
		{"ek darjan sabun bik gaya", StockOut, "Sabun", 1, "darjan"},
		{"डेढ़ किलो दाल बिक गई", StockOut, "Toor dal", 1.5, "kilo"},
		{"aate ki 10 bori aa gayi", StockIn, "Aata", 10, "bori"},
		{"aata 2.5 quintal aaya", StockIn, "Aata", 2.5, "quintal"},
	} {
		in, _ := Rules{}.Parse(context.Background(), c.text, "", qtyCtx)
		if in.Type != c.intent || in.Product != c.product || in.Qty != c.qty || Canon(in.Unit) != Canon(c.unit) {
			t.Errorf("%q: got %s/%s/%v %s, want %s/%s/%v %s", c.text, in.Type, in.Product, in.Qty, in.Unit, c.intent, c.product, c.qty, c.unit)
		}
	}
}

func TestEveryUnitSpellingIsReadAsAnAmount(t *testing.T) {
	spellings := UnitSpellings()
	for word, name := range map[string]string{
		"लीटर": "l", "बोरियां": "bori", "क्विंटल": "quintal", "किलो": "kg", "ग्राम": "g", "बोतल": "bottle", "डिब्बे": "dibba", "पेटी": "peti", "दर्जन": "dozen", "पैकेट": "packet",
	} {
		spellings[word] = name
	}
	for word, name := range spellings {
		text := "2 " + word + " cheeni bik gayi"
		in, _ := Rules{}.Parse(context.Background(), text, "", qtyCtx)
		if in.Type != StockOut || in.Product != "Cheeni" || in.Qty != 2 || UnitOf(in.Unit) != name {
			t.Errorf("%q: got %s/%s/%v %q, want stock_out/Cheeni/2 %s", text, in.Type, in.Product, in.Qty, in.Unit, name)
		}
	}
}

func TestNoTwoUnitsShareASpelling(t *testing.T) {
	seen := map[string]string{}
	for name, words := range unitTable {
		for _, w := range strings.Fields(words) {
			f := Canon(Translit(w))
			if other, ok := seen[f]; ok && other != name {
				t.Errorf("%q folds to %q, which is both %s and %s", w, f, other, name)
			}
			seen[f] = name
		}
	}
}

func TestMoneyIsStillWholeRupees(t *testing.T) {
	for text, want := range map[string]int64{
		"Ramesh ne dedh sau udhaar liya":     150,
		"Ramesh ne dhai hazaar diye":         2500,
		"Ramesh ne sade teen sau ka udhaar":  350,
		"2 kilo cheeni 90 rupaye udhaar":     90,
		"Ramesh ne 1,140 udhaar liya":        1140,
		"Ramesh ko aadha kilo dal 60 rupaye": 60,
	} {
		in, _ := Rules{}.Parse(context.Background(), text, "", testCtx)
		if in.Amount != want {
			t.Errorf("%q: amount %d, want %d", text, in.Amount, want)
		}
	}
}

func TestADecimalPointStaysInOneToken(t *testing.T) {
	for text, want := range map[string][]string{
		"1.5 kilo":     {"1.5", "kilo"},
		"2.25kg":       {"2.25", "kg"},
		"bas. 5 kilo":  {"bas", "5", "kilo"},
		"5. kilo":      {"5", "kilo"},
		"1.2.3":        {"1.2.3"},
		"₹260.50 diye": {"₹", "260.50", "diye"},
	} {
		got := Tokens(text)
		if len(got) != len(want) {
			t.Errorf("Tokens(%q) = %q, want %q", text, got, want)
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("Tokens(%q) = %q, want %q", text, got, want)
				break
			}
		}
	}
}

func TestAPackSizeIsReadOnlyWhenOneIsSaid(t *testing.T) {
	for text, want := range map[string]Intent{
		"cheeni ki 1 bori 50 kilo ki hoti hai": {Type: SetPack, Product: "Cheeni", Pack: "bori", Qty: 50, Unit: "kilo"},
		"dal ki ek bori mein 30 kilo hota hai": {Type: SetPack, Product: "Toor dal", Pack: "bori", Qty: 30, Unit: "kilo"},
		"sabun ke 1 dibba mein 12 piece":       {Type: SetPack, Product: "Sabun", Pack: "dibba", Qty: 12, Unit: "piece"},
		"1 bag of sugar has 50 kg":             {Type: SetPack, Product: "Cheeni", Pack: "bag", Qty: 50, Unit: "kg"},
	} {
		in, _ := Rules{}.Parse(context.Background(), text, "", qtyCtx)
		if in.Type != want.Type || in.Product != want.Product || in.Pack != want.Pack || in.Qty != want.Qty || in.Unit != want.Unit {
			t.Errorf("%q: got %+v", text, in)
		}
	}
	notPacks := []string{
		"cheeni ki 1 bori aa gayi",
		"1 bori cheeni aur 2 kilo dal bik gayi",
		"1 kilo cheeni aur 2 kilo dal",
		"1 bori mein kitne kilo hote hain",
		"cheeni ki 1 bori 50 kilo ka order bhej do",
		"cheeni 2 bori 50 kilo hai",
	}
	for _, text := range notPacks {
		if in, _ := (Rules{}).Parse(context.Background(), text, "", qtyCtx); in.Type == SetPack {
			t.Errorf("%q read as a pack size: %+v", text, in)
		}
	}
}

func TestAPlainPackAnswer(t *testing.T) {
	dal := Candidate{Name: "Toor dal", Aliases: []string{"dal", "daal"}}
	for text, want := range map[string]struct {
		n    float64
		unit string
	}{
		"30":                      {30, ""},
		"30 kilo":                 {30, "kilo"},
		"50 kilo ki hoti hai":     {50, "kilo"},
		"ek bori mein 50 kilo":    {50, "kilo"},
		"pachaas kilo ki ek bori": {50, "kilo"},
		"dal ki bori 30 kilo ki":  {30, "kilo"},
		"तीस किलो की होती है": {30, "kilo"},
		"haan 25":            {25, ""},
		"1 bag mein 40 kilo": {40, "kilo"},
		"30 kila":            {30, "kilo"},
		"1 बोरी में 30 किलो": {30, "kilo"},
	} {
		n, unit, per, ok := PackAnswer(text, "bori", dal)
		if !ok || n != want.n || UnitOf(unit) != UnitOf(want.unit) || per != "" {
			t.Errorf("%q: %v %q %q %v, want %v %q", text, n, unit, per, ok, want.n, want.unit)
		}
	}
	for _, text := range []string{
		"500 jama", "tel ki 1 peti 15 bottle ki hoti hai", "2 bori 100 kilo", "Ramesh 30", "30 aur 40", "", "haan", "cheeni ki bori 50 kilo",
		"1 kilo 30", "1 kilo mein 30 kilo",
	} {
		if n, _, _, ok := PackAnswer(text, "bori", dal); ok {
			t.Errorf("%q was taken as a pack answer: %v", text, n)
		}
	}
}

func TestAPackAnswerAboutTheOtherUnit(t *testing.T) {
	tel := Candidate{Name: "Sarson tel", Aliases: []string{"tel"}}
	n, unit, per, ok := PackAnswer("1 bottle 500 ml ki hoti hai", "litre", tel)
	if !ok || n != 500 || UnitOf(unit) != "ml" || UnitOf(per) != "bottle" {
		t.Errorf("asked about a litre, told 1 bottle is 500 ml: %v %q %q %v, want 500 ml per bottle", n, unit, per, ok)
	}
}

func TestStockSaidBackIsNotAPackSize(t *testing.T) {
	for _, text := range []string{"cheeni 1 bori 20 kilo bachi hai", "cheeni ka stock 1 bori 20 kilo hai", "cheeni 1 bori 48 kilo hai"} {
		if in, _ := (Rules{}).Parse(context.Background(), text, "", qtyCtx); in.Type == SetPack {
			t.Errorf("%q read as a pack size: %+v", text, in)
		}
	}
}

func TestAnAmountInTwoPartsIsRead(t *testing.T) {
	for text, want := range map[string]Intent{
		"1 bori 48 kilo cheeni aa gayi": {Qty: 1, Unit: "bori", QtyPlus: 48, UnitPlus: "kilo"},
		"dal 2 kilo 500 gram bik gayi":  {Qty: 2, Unit: "kilo", QtyPlus: 500, UnitPlus: "gram"},
		"2 kilo cheeni bik gayi":        {Qty: 2, Unit: "kilo"},
	} {
		in, _ := Rules{}.Parse(context.Background(), text, "", qtyCtx)
		if in.Qty != want.Qty || in.Unit != want.Unit || in.QtyPlus != want.QtyPlus || in.UnitPlus != want.UnitPlus {
			t.Errorf("%q: %v %s + %v %s", text, in.Qty, in.Unit, in.QtyPlus, in.UnitPlus)
		}
	}
}

func TestAProductNamedLikeAUnit(t *testing.T) {
	ctx := Context{Products: []Candidate{{ID: 1, Name: "Pav", Aliases: []string{"pav", "pao"}}}}
	in, _ := Rules{}.Parse(context.Background(), "2 pav bik gaye", "", ctx)
	if in.Type != StockOut || in.Product != "Pav" || in.Qty != 2 || in.Unit != "" {
		t.Fatalf("2 pav of a product called Pav: %+v", in)
	}
}

func TestMoneyWithDecimalsAndQuarters(t *testing.T) {
	for text, want := range map[string]int64{
		"Ramesh ne ₹260.50 udhaar liya":    261,
		"Ramesh ne sava 2 sau udhaar liya": 225,
		"Ramesh ne 1.5 lakh udhaar liya":   150000,
	} {
		if in, _ := (Rules{}).Parse(context.Background(), text, "", testCtx); in.Amount != want {
			t.Errorf("%q: amount %d, want %d", text, in.Amount, want)
		}
	}
}
