package nlu

import (
	"context"
	"testing"
)

var itemsCtx = Context{
	Distributors: []string{"Gupta Traders", "Shree Balaji Agencies"},
	Products: []Candidate{
		{ID: 1, Name: "Toor dal", Aliases: []string{"dal", "daal", "toor dal", "arhar"}},
		{ID: 2, Name: "Cheeni", Aliases: []string{"cheeni", "chini", "sugar", "shakkar"}},
		{ID: 3, Name: "Chawal", Aliases: []string{"chawal", "chaawal", "rice", "basmati"}},
		{ID: 4, Name: "Sarson tel", Aliases: []string{"tel", "oil", "sarson tel", "mustard oil"}},
		{ID: 5, Name: "Aata", Aliases: []string{"aata", "atta"}},
	},
}

func TestAWordBeforeAOneWordNameIsOtherGoods(t *testing.T) {
	for text, want := range map[string]string{
		"गुपता जी को दो कीलो मुंग दाल का ओर्डर दे दो।": "Mung Daal",
		"moong dal ka order bhej do":            "Moong Dal",
		"2 kilo chana dal mangwa do":            "Chana Dal",
		"masoor dal ka order":                   "Masoor Dal",
		"til tel ka order bhej do":              "Til Tel",
		"dal ka order bhej do":                  "Toor dal",
		"daal mangwa do":                        "Toor dal",
		"arhar dal mangwa do":                   "Toor dal",
		"toor dal ka order bhej do":             "Toor dal",
		"2 kilo dal mangwa do":                  "Toor dal",
		"Gupta Traders ko dal ka order bhej do": "Toor dal",
		"sarson tel ka order bhej do":           "Sarson tel",
		"mustard oil mangwa do":                 "Sarson tel",
		"basmati chawal mangwa do":              "Chawal",
		"sona masoori chawal mangwa do":         "Chawal",
	} {
		in, _ := Rules{}.Parse(context.Background(), text, "", itemsCtx)
		if in.Type != Reorder || in.Product != want {
			t.Errorf("%q: got %s %q, want reorder %q", text, in.Type, in.Product, want)
		}
	}
}

func TestGoodsNamedTogetherKeepTheirOneWordNames(t *testing.T) {
	items, _ := FindItems(Tokens("aata dal cheeni mangwa do"), itemsCtx.Products)
	if len(items) != 3 {
		t.Fatalf("items %+v, want Aata, Toor dal and Cheeni", items)
	}
}

func TestOtherGoodsInAStockLineAreNotTheShops(t *testing.T) {
	for text, want := range map[string]struct{ intent, product string }{
		"moong dal kitni bachi hai":  {Stock, "Moong Dal"},
		"5 kilo chana dal aa gayi":   {StockIn, "Chana Dal"},
		"dal kitni bachi hai":        {Stock, "Toor dal"},
		"2 kilo arhar dal bik gayi":  {StockOut, "Toor dal"},
		"basmati chawal kitna bacha": {Stock, "Chawal"},
	} {
		in, _ := Rules{}.Parse(context.Background(), text, "", itemsCtx)
		if in.Type != want.intent || in.Product != want.product {
			t.Errorf("%q: got %s %q, want %s %q", text, in.Type, in.Product, want.intent, want.product)
		}
	}
}

func TestAnOrderForGoodsNotKeptKeepsTheNameAsSaid(t *testing.T) {
	for text, want := range map[string]struct {
		product, distributor string
		qty                  float64
	}{
		"गुप्ताजी को दो किलो मोसंबिक का ओडर दे दो।": {"Mosambik", "Gupta Traders", 2},
		"guptaji ko 2 kilo mosambi ka order de do":   {"Mosambi", "Gupta Traders", 2},
		"Gupta Traders ko 3 kilo mausambi mangwa do": {"Mausambi", "Gupta Traders", 3},
	} {
		in, _ := Rules{}.Parse(context.Background(), text, "", itemsCtx)
		if in.Type != Reorder || in.Product != want.product || in.Distributor != want.distributor || in.Qty != want.qty {
			t.Errorf("%q: got %s %q from %q, %v; want %q from %q, %v", text, in.Type, in.Product, in.Distributor, in.Qty, want.product, want.distributor, want.qty)
		}
	}
}

func TestAJoinedJiStillNamesTheDistributor(t *testing.T) {
	for _, text := range []string{"guptaji ko 2 kilo cheeni ka order bhej do", "गुप्ताजी को 2 किलो चीनी का ऑर्डर भेज दो"} {
		if in, _ := (Rules{}).Parse(context.Background(), text, "", itemsCtx); in.Distributor != "Gupta Traders" {
			t.Errorf("%q: distributor %q", text, in.Distributor)
		}
	}
}

func TestGoodsNamedIsEmptyOnlyForAQuantity(t *testing.T) {
	for text, want := range map[string]string{
		"sirf 2 bori":                   "",
		"nahi, sirf 2 bori":             "",
		"5 kar do":                      "",
		"bas 3":                         "",
		"Gupta Traders ko 5 bori bhejo": "",
		"सिर्फ़ 2 बोरी":                 "",
		"cheeni sirf 2 bori":            "Cheeni",
		"2 kilo aata bhej do":           "Aata",
		"moong dal 2 kilo mangwa do":    "Moong Dal",
		"गुप्ताजी को दो किलो मोसंबिक का ओडर दे दो।": "Mosambik",
	} {
		if got := GoodsNamed(text, itemsCtx); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestLLMGoodsStayAsSaid(t *testing.T) {
	for _, c := range []struct{ out, text, want string }{
		{`{"intent":"reorder","product":"Toor dal","qty":2,"unit":"kilo","distributor":"Gupta Traders"}`, "गुपता जी को दो कीलो मुंग दाल का ओर्डर दे दो।", "Mung Daal"},
		{`{"intent":"reorder","product":"Toor dal","qty":2,"unit":"kilo"}`, "arhar dal 2 kilo mangwa do", "Toor dal"},
		{`{"intent":"reorder","qty":2,"unit":"kilo","distributor":"Gupta Traders"}`, "गुप्ताजी को दो किलो मोसंबिक का ओडर दे दो।", "Mosambik"},
		{`{"intent":"reorder","qty":2,"unit":"bori"}`, "sirf 2 bori", ""},
		{`{"intent":"reorder"}`, "order bhej do", ""},
		{`{"intent":"stock","product":"Toor dal"}`, "chana dal kitni bachi hai", "Chana Dal"},
	} {
		in, err := LLM{Client: &fakeChat{out: c.out}}.Parse(context.Background(), c.text, "hi", itemsCtx)
		if err != nil {
			t.Fatal(err)
		}
		if in.Product != c.want {
			t.Errorf("%q read as %s: product %q, want %q", c.text, c.out, in.Product, c.want)
		}
	}
}

func TestAnAnusvaraBeforePBOrMIsM(t *testing.T) {
	for dev, want := range map[string]string{"मोसंबी": "mosambee", "कंबल": "kambal", "चंपा": "champaa", "मुंग": "mung", "हिंदी": "hindee"} {
		if got := Translit(dev); got != want {
			t.Errorf("%s: got %q, want %q", dev, got, want)
		}
	}
}
