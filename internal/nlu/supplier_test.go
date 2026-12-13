package nlu

import (
	"context"
	"strings"
	"testing"
)

var shopCtx = Context{
	Products:     []Candidate{{ID: 1, Name: "Cheeni", Aliases: []string{"cheeni", "chini", "sugar"}}},
	Distributors: []string{"Gupta Traders"},
}

func TestRulesReadTheDistributorAnOrderNames(t *testing.T) {
	for _, c := range []struct {
		text, product, distributor string
		qty                        float64
		unit                       string
	}{
		{"Dhananjay ko 10 kilo aata ka order bhej do", "Aata", "Dhananjay", 10, "kilo"},
		{"धनजय को 10 किलो आटे का ओर्डर भीज दो।", "Aata", "Dhanajay", 10, "kilo"},
		{"5 kilo rice ke bags order karo", "Rice", "", 5, "kilo"},
		{"DJ se 5 bori maida mangwa do", "Maida", "Dj", 5, "bori"},
		{"10 kilo aata Dhananjay se mangwa do", "Aata", "Dhananjay", 10, "kilo"},
		{"Can you order 1 kg of sugar for me?", "Cheeni", "", 1, "kg"},
		{"order 2 kg rava from Dhananjay", "Rava", "Dhananjay", 2, "kg"},
		{"Gupta Traders ko 2 bori cheeni ka order bhej do", "Cheeni", "Gupta Traders", 2, "bori"},
		{"Sharma ji ko 3 peti tel ka order bhejo", "Tel", "Sharma ji", 3, "peti"},
		{"maida mangwa do", "Maida", "", 0, ""},
	} {
		in, _ := Rules{}.Parse(context.Background(), c.text, "", shopCtx)
		if in.Type != Reorder || in.Product != c.product || in.Distributor != c.distributor || in.Qty != c.qty || UnitOf(in.Unit) != UnitOf(c.unit) {
			t.Errorf("%q: got %s %q from %q, %v %q; want reorder %q from %q, %v %q", c.text, in.Type, in.Product, in.Distributor, in.Qty, in.Unit, c.product, c.distributor, c.qty, c.unit)
		}
	}
}

func TestRulesReadOrderedGoodsComingIn(t *testing.T) {
	for _, c := range []struct {
		text, intent, product, distributor string
		all                                bool
	}{
		{"Dhananjay wala maal aa gaya", Receive, "", "Dhananjay", false},
		{"Gupta Traders ka maal aa gaya", Receive, "", "Gupta Traders", false},
		{"cheeni wala order aa gaya", Receive, "Cheeni", "", false},
		{"saara pending maal aa gaya", Receive, "", "", true},
		{"cheeni aa gayi", StockIn, "Cheeni", "", false},
		{"cheeni ki 2 bori aa gayi", StockIn, "Cheeni", "", false},
	} {
		in, _ := Rules{}.Parse(context.Background(), c.text, "", shopCtx)
		if in.Type != c.intent || in.Product != c.product || in.Distributor != c.distributor || in.All != c.all {
			t.Errorf("%q: got %s %q %q all=%v, want %s %q %q all=%v", c.text, in.Type, in.Product, in.Distributor, in.All, c.intent, c.product, c.distributor, c.all)
		}
	}
}

func TestTheModelReadsTheDistributorAnOrderNames(t *testing.T) {
	chat := &fakeChat{out: `{"intent":"reorder","product":"Aata","distributor":"Dhananjay","qty":10,"unit":"kilo","confidence":0.9}`}
	in, err := LLM{Client: chat}.Parse(context.Background(), "धनजय को 10 किलो आटे का ओर्डर भीज दो।", "hi", shopCtx)
	if err != nil {
		t.Fatal(err)
	}
	if in.Type != Reorder || in.Product != "Aata" || in.Distributor != "Dhananjay" || in.Qty != 10 {
		t.Fatalf("got %+v", in)
	}
	for _, want := range []string{`"distributor": for reorder`, "receive_order = goods", "Distributors: Gupta Traders"} {
		if !strings.Contains(chat.system+chat.user, want) {
			t.Errorf("the model is not told %q", want)
		}
	}
	chat.out = `{"intent":"receive_order","distributor":"Dhananjay <b>","all":false}`
	if in, _ = (LLM{Client: chat}).Parse(context.Background(), "Dhananjay wala maal aa gaya", "hi", shopCtx); in.Type != Receive || in.Distributor != "Dhananjay b" {
		t.Fatalf("got %+v", in)
	}
}
