package nlu

import (
	"context"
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
		"1.2.3":        {"1.2", "3"},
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
