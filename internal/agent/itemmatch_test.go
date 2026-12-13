package agent

import (
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
)

// noOrderOf fails when the reply or the saved orders name goods they should not.
func (r *rig) noOrderOf(rep *Reply, product string) {
	r.t.Helper()
	if strings.Contains(rep.Text, product) {
		r.t.Fatalf("the reply is about %s: %q", product, rep.Text)
	}
	for _, o := range r.orders() {
		if o.ProductName == product {
			r.t.Fatalf("an order for %s was saved: %+v", product, o)
		}
	}
}

func (r *rig) oneOrder(product, distributor string, qty float64) {
	r.t.Helper()
	o := r.orders()
	if len(o) != 1 || o[0].ProductName != product || o[0].DistributorName != distributor || o[0].Qty != qty {
		r.t.Fatalf("orders %+v, want one of %v %s from %s", o, qty, product, distributor)
	}
}

// The owner's chat: moong dal is not the shop's Toor dal, though Toor dal goes by "dal".
func TestMoongDalIsANewItemNotToorDal(t *testing.T) {
	r := newRig(t)
	rep := r.expect("गुपता जी को दो कीलो मुंग दाल का ओर्डर दे दो।", "🆕 Mung Daal नया सामान है, स्टॉक में जोड़ दिया।")
	contains(t, "the reply", rep.Text, "Gupta Traders को 2 ", "Mung Daal का ऑर्डर भेजूँ?")
	r.noOrderOf(rep, "Toor dal")
	if p := r.product("Mung Daal"); p == nil || p.DistributorName != "Gupta Traders" {
		t.Fatalf("the new item: %+v", p)
	}
	r.expect("haan, bhej do", "Gupta Traders के लिए तैयार है")
	r.oneOrder("Mung Daal", "Gupta Traders", 2)
	if r.stock("Toor dal") != 18 {
		t.Fatalf("Toor dal changed: %v", r.stock("Toor dal"))
	}

	rep = r.expect("moong dal ka order bhej do", "Gupta Traders को 2 kilo Mung Daal का ऑर्डर भेजूँ?")
	if strings.Contains(rep.Text, "🆕") {
		t.Fatalf("moong dal was added again: %q", rep.Text)
	}
}

func TestDalAloneOrArharDalIsStillToorDal(t *testing.T) {
	for _, said := range []string{"dal ka order bhej do", "arhar dal ka order bhej do", "toor dal mangwa do"} {
		r := newRig(t)
		rep := r.expect(said, "Gupta Traders को 25 kilo Toor dal का ऑर्डर भेजूँ?")
		if strings.Contains(rep.Text, "🆕") {
			t.Fatalf("%q added a new item: %q", said, rep.Text)
		}
	}
}

func TestTheModelsToorDalForMoongDalIsANewItem(t *testing.T) {
	r := newRig(t)
	r.a.Parser = nlu.LLM{Client: modelSays(`{"intent":"reorder","product":"Toor dal","qty":2,"unit":"kilo","distributor":"Gupta Traders","lang":"hi"}`)}
	rep := r.expect("गुपता जी को दो कीलो मुंग दाल का ओर्डर दे दो।", "🆕 Mung Daal नया सामान है")
	contains(t, "the reply", rep.Text, "Gupta Traders को 2 kilo Mung Daal का ऑर्डर भेजूँ?")
	r.noOrderOf(rep, "Toor dal")

	r = newRig(t)
	r.a.Parser = modelReads(nlu.Intent{Type: nlu.Reorder, Product: "Moong dal", Qty: 2, Unit: "kilo", Distributor: "Gupta Traders", Lang: "hi"})
	rep = r.expect("moong dal 2 kilo gupta ji se mangwa do", "🆕 Moong Dal नया सामान है")
	r.noOrderOf(rep, "Toor dal")
}

// waitingCheeni leaves Kaya asking "Gupta Traders को 2 kilo Cheeni का ऑर्डर भेजूँ?".
func (r *rig) waitingCheeni() {
	r.t.Helper()
	r.expect("Gupta Traders ko 2 kilo cheeni ka order bhej do", "Gupta Traders को 2 kilo Cheeni का ऑर्डर भेजूँ?")
}

// The owner's chat: an order for goods the shop does not keep, while Kaya waits on the Cheeni
// order, is that new order and not a new quantity for Cheeni.
func TestAnUnknownItemWhileAnOrderWaitsIsANewItemOrder(t *testing.T) {
	for name, parser := range map[string]nlu.Parser{
		"built-in":    nil,
		"model":       nlu.LLM{Client: modelSays(`{"intent":"reorder","qty":2,"unit":"kilo","distributor":"Gupta Traders","lang":"hi"}`)},
		"model as is": modelReads(nlu.Intent{Type: nlu.Reorder, Qty: 2, Unit: "kilo", Distributor: "Gupta Traders", Lang: "hi"}),
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.waitingCheeni()
			r.a.Parser = parser
			rep := r.expect("गुप्ताजी को दो किलो मोसंबिक का ओडर दे दो।", "🆕 Mosambik नया सामान है, स्टॉक में जोड़ दिया।")
			r.a.Parser = nil
			r.noOrderOf(rep, "Cheeni")
			if p := r.product("Mosambik"); p == nil || p.Unit != "kilo" {
				t.Fatalf("the new item: %+v", p)
			}
			contains(t, "the reply", rep.Text, "Gupta Traders को 2 kilo Mosambik का ऑर्डर भेजूँ?")
			r.expect("haan, bhej do", "तैयार है")
			if o := r.orders(); len(o) != 1 || o[0].ProductName != "Mosambik" || o[0].Qty != 2 {
				t.Fatalf("orders %+v", o)
			}
		})
	}
}

func TestAKnownItemWhileAnOrderWaitsIsANewOrderForIt(t *testing.T) {
	for name, parser := range map[string]nlu.Parser{
		"built-in": nil,
		"model":    modelReads(nlu.Intent{Type: nlu.Reorder, Qty: 3, Unit: "bori", Lang: "hi"}),
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.waitingCheeni()
			r.a.Parser = parser
			rep := r.expect("3 bori aata ka order bhej do", "Gupta Traders को 3 bori Aata का ऑर्डर भेजूँ?")
			r.a.Parser = nil
			r.noOrderOf(rep, "Cheeni")
			r.expect("haan, bhej do", "तैयार है")
			r.oneOrder("Aata", "Gupta Traders", 3)
		})
	}
}

func TestOnlyAQuantityWhileAnOrderWaitsChangesIt(t *testing.T) {
	for name, parser := range map[string]nlu.Parser{
		"built-in": nil,
		"model":    modelReads(nlu.Intent{Type: nlu.Reorder, Qty: 5, Unit: "kilo", Lang: "hi"}),
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.waitingCheeni()
			r.a.Parser = parser
			rep := r.expect("sirf 5 kilo", "Gupta Traders को 5 kilo Cheeni का ऑर्डर भेजूँ?")
			r.a.Parser = nil
			if strings.Contains(rep.Text, "🆕") {
				t.Fatalf("a quantity added an item: %q", rep.Text)
			}
			r.expect("haan, bhej do", "तैयार है")
			r.oneOrder("Cheeni", "Gupta Traders", 5)
			if ps := r.productNames(); len(ps) != 7 {
				t.Fatalf("products %v", ps)
			}
		})
	}
}

func (r *rig) productNames() []string {
	r.t.Helper()
	var names []string
	ps, err := r.st.Products(r.t.Context(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	for _, p := range ps {
		names = append(names, p.Name)
	}
	return names
}
