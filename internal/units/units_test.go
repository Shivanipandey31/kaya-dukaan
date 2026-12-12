package units

import (
	"strings"
	"testing"
)

func TestCanon(t *testing.T) {
	for in, want := range map[string]string{
		"kilo": "kg", "KG": "kg", "kgs": "kg", "gram": "g", "gm": "g", "Litre": "l", "ltr": "l", "ml": "ml",
		"darjan": "dozen", "dozen": "dozen", "katta": "bori", "bag": "bori", "bori": "bori", "carton": "peti",
		"dabba": "dibba", "packets": "packet", "botal": "bottle", "paav": "paav", "pcs": "piece", "": "", "tokri": "tokri",
	} {
		if got := Canon(in); got != want {
			t.Errorf("Canon(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConvert(t *testing.T) {
	bori := Packs{"bori": 50}
	for _, c := range []struct {
		qty      float64
		from, to string
		packs    Packs
		want     float64
		ok       bool
	}{
		{2, "kilo", "kilo", nil, 2, true},
		{3, "", "bori", nil, 3, true},
		{250, "gram", "kilo", nil, 0.25, true},
		{1.5, "kg", "gram", nil, 1500, true},
		{2, "quintal", "kilo", nil, 200, true},
		{1, "paav", "kilo", nil, 0.25, true},
		{500, "ml", "litre", nil, 0.5, true},
		{1, "darjan", "piece", nil, 12, true},
		{2, "bori", "kilo", bori, 100, true},
		{2, "katta", "kilo", bori, 100, true},
		{500, "gram", "kilo", bori, 0.5, true},
		{2, "kilo", "bori", Packs{"kg": 0.02}, 0.04, true},
		{250, "gram", "bori", Packs{"kg": 0.02}, 0.005, true},
		{5, "packet", "dibba", Packs{"packet": 1.0 / 24}, 0.208333, true},
		{2, "kilo", "bori", nil, 0, false},
		{1, "darjan", "dibba", nil, 0, false},
		{1, "litre", "kilo", nil, 0, false},
	} {
		got, ok := Convert(c.qty, c.from, c.to, c.packs)
		if got != c.want || ok != c.ok {
			t.Errorf("Convert(%v %s -> %s, %v) = %v, %v; want %v, %v", c.qty, c.from, c.to, c.packs, got, ok, c.want, c.ok)
		}
	}
}

func TestFormat(t *testing.T) {
	bori := Packs{"bori": 50}
	for _, c := range []struct {
		qty         float64
		unit        string
		packs       Packs
		hi, hiSpeak string
	}{
		{2, "kilo", nil, "2 kilo", "2 kilo"},
		{1.5, "kilo", nil, "1.5 kilo", "डेढ़ kilo"},
		{0.5, "kilo", nil, "0.5 kilo", "आधा kilo"},
		{2.5, "kilo", nil, "2.5 kilo", "ढाई kilo"},
		{3.5, "litre", nil, "3.5 litre", "साढ़े तीन litre"},
		{2.25, "kilo", nil, "2.25 kilo", "सवा दो kilo"},
		{1.75, "kilo", nil, "1.75 kilo", "पौने दो kilo"},
		{0.25, "kilo", nil, "0.25 kilo", "पाव kilo"},
		{1.2, "kilo", nil, "1.2 kilo", "1.2 kilo"},
		{98, "kilo", bori, "1 bori 48 kilo", "1 bori 48 kilo"},
		{100, "kilo", bori, "2 bori", "2 bori"},
		{48, "kilo", bori, "48 kilo", "48 kilo"},
		{51.5, "kilo", bori, "1 bori 1.5 kilo", "1 bori डेढ़ kilo"},
		{0, "kilo", bori, "0 kilo", "0 kilo"},
		{0.04, "bori", Packs{"kg": 0.02}, "0.04 bori", "0.04 bori"},
	} {
		got := Format(c.qty, c.unit, c.packs)
		if got.Hi != c.hi || got.HiSpeak != c.hiSpeak || got.En != c.hi {
			t.Errorf("Format(%v %s, %v) = %+v, want %q / %q", c.qty, c.unit, c.packs, got, c.hi, c.hiSpeak)
		}
	}
}

func TestBulk(t *testing.T) {
	for _, c := range []struct {
		qty   float64
		unit  string
		packs Packs
		n     float64
		as    string
	}{
		{500, "kilo", Packs{"bori": 50}, 10, "bori"},
		{520, "kilo", Packs{"bori": 50}, 520, "kilo"},
		{48, "packet", Packs{"dibba": 24, "peti": 48}, 1, "peti"},
		{72, "packet", Packs{"dibba": 24, "peti": 48}, 3, "dibba"},
		{10, "bori", nil, 10, "bori"},
		{10, "kilo", Packs{"bori": 50}, 10, "kilo"},
	} {
		n, as := Bulk(c.qty, c.unit, c.packs)
		if n != c.n || as != c.as {
			t.Errorf("Bulk(%v %s, %v) = %v %s, want %v %s", c.qty, c.unit, c.packs, n, as, c.n, c.as)
		}
	}
}

func TestBigger(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"bori", "kilo", true}, {"kilo", "bori", false}, {"dibba", "packet", true}, {"packet", "dibba", false}, {"tokri", "kilo", true}} {
		if got := Bigger(c.a, c.b); got != c.want {
			t.Errorf("Bigger(%s, %s) = %v", c.a, c.b, got)
		}
	}
}

func TestLearnSavesAPackAgainstTheStockUnit(t *testing.T) {
	for _, c := range []struct {
		name, big, small string
		n                float64
		stock            string
		packs            Packs
		key              string
		want             float64
	}{
		{"bori of a kilo product", "bori", "kilo", 50, "kilo", nil, "bori", 50},
		{"kilo in a bori product", "bori", "kilo", 50, "bori", nil, "kg", 0.02},
		{"bori said in gram", "bori", "gram", 50000, "kilo", nil, "bori", 50},
		{"peti of bottles", "peti", "bottle", 12, "bottle", nil, "peti", 12},
		{"dibba through a known packet", "dibba", "packet", 24, "piece", Packs{"packet": 10}, "dibba", 240},
		{"a third of a bori", "bori", "kilo", 30, "bori", nil, "kg", 1.0 / 30},
	} {
		got, ok := Learn(c.big, c.small, c.n, c.stock, c.packs)
		if !ok || got[c.key] != c.want {
			t.Errorf("%s: %v %v, want %s %v", c.name, got, ok, c.key, c.want)
		}
	}
	old := Packs{"bori": 50}
	if got, _ := Learn("peti", "kilo", 20, "kilo", old); len(old) != 1 || got["bori"] != 50 || got["peti"] != 20 {
		t.Errorf("learning a second pack changed the first or the old map: %v %v", old, got)
	}
	for _, c := range [][2]string{{"peti", "bottle"}, {"bori", "bori"}, {"", "kilo"}} {
		if _, ok := Learn(c[0], c[1], 12, "kilo", nil); ok {
			t.Errorf("Learn(%s, %s) on a kilo product should not save", c[0], c[1])
		}
	}
	if _, ok := Learn("bori", "kilo", 0, "kilo", nil); ok {
		t.Error("a zero size was saved")
	}
}

func TestSpokenAndDevanagariUnitSpellings(t *testing.T) {
	for word, want := range map[string]string{
		"boree": "bori", "बोरी": "bori", "बोरा": "bori", "kattaa": "bori", "कट्टा": "bori",
		"graam": "g", "ग्राम": "g", "किलो": "kg", "petee": "peti", "पेटी": "peti",
		"dibbaa": "dibba", "डिब्बा": "dibba", "डिब्बे": "dibba", "bottal": "bottle", "बोतल": "bottle",
		"daarjan": "dozen", "दर्जन": "dozen", "पाव": "paav", "लीटर": "l", "पैकेट": "packet", "क्विंटल": "quintal",
		"tokri": "tokri",
	} {
		if got := Canon(word); got != want {
			t.Errorf("Canon(%q) = %q, want %q", word, got, want)
		}
	}
}

func TestNoTwoUnitsShareASpelling(t *testing.T) {
	seen := map[string]string{}
	for canon, words := range unitWords {
		for _, w := range strings.Fields(words) {
			if other, ok := seen[fold(w)]; ok && other != canon {
				t.Errorf("%q folds to %q, which is both %s and %s", w, fold(w), other, canon)
			}
			seen[fold(w)] = canon
		}
	}
}

func TestLearnCorrectsAndNeverSavesAFixedUnit(t *testing.T) {
	if got, ok := Learn("bori", "kilo", 25, "bori", Packs{"kg": 0.02}); !ok || got["kg"] != 0.04 {
		t.Errorf("correcting a bori product's bori to 25 kilo: %v %v, want kg 0.04", got, ok)
	}
	if got, ok := Learn("bori", "kilo", 25, "kilo", Packs{"bori": 50}); !ok || got["bori"] != 25 {
		t.Errorf("correcting a kilo product's bori: %v %v", got, ok)
	}
	got, ok := Learn("quintal", "bori", 2, "kilo", Packs{"bori": 30})
	if !ok || got["bori"] != 50 || got["quintal"] != 0 {
		t.Errorf("1 quintal = 2 bori: %v %v, want a 50 kilo bori and no quintal", got, ok)
	}
	if got, ok := Learn("bori", "gram", 50000, "bori", Packs{"g": 1}); !ok || got["kg"] != 0.02 || got["g"] != 0 {
		t.Errorf("a bori in grams on a bori product: %v %v, want it kept as kg 0.02", got, ok)
	}
	if _, ok := Learn("quintal", "kilo", 100, "kilo", nil); ok {
		t.Error("1 quintal = 100 kilo is fixed and was saved")
	}
	if _, ok := Learn("dozen", "packet", 10, "packet", nil); ok {
		t.Error("a dozen packets was saved as 10")
	}
}

func TestADozenOfSingleItems(t *testing.T) {
	for _, unit := range []string{"packet", "bottle", "piece", "thaili"} {
		if got, ok := Convert(1, "darjan", unit, nil); !ok || got != 12 {
			t.Errorf("a dozen in %s: %v %v", unit, got, ok)
		}
	}
	if _, ok := Convert(1, "darjan", "dibba", nil); ok {
		t.Error("a dozen of a product counted in dibba was taken as 12 dibba")
	}
}

func TestSixDecimalsAddUpToWholePacks(t *testing.T) {
	packs := Packs{"bottle": 1.0 / 12}
	stock := 5.0
	for range 12 {
		got, _ := Convert(1, "bottle", "peti", packs)
		stock = Round(stock - got)
	}
	if Num(stock) != "4" {
		t.Fatalf("12 single bottles from 5 peti left %v (shown %s), want 4", stock, Num(stock))
	}
	if got := Format(1.0004, "bori", nil).Hi; got != "1 bori" {
		t.Errorf("a remainder too small to show: %q", got)
	}
	if got := Format(50.0004, "kilo", Packs{"bori": 50}).Hi; got != "1 bori" {
		t.Errorf("a pack with a remainder too small to show: %q", got)
	}
}

func TestANegativeAmountIsSaidWithoutPanicking(t *testing.T) {
	if got := Format(-1.5, "kilo", nil).HiSpeak; got != "-1.5 kilo" {
		t.Errorf("Format(-1.5) = %q", got)
	}
}
