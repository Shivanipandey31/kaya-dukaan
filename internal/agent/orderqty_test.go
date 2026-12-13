package agent

import "testing"

func TestANewQuantityChangesTheOrderAndAsksAgain(t *testing.T) {
	for said, want := range map[string]struct {
		qty  float64
		unit string
		ask  string
	}{
		"nahi, sirf 2 bori":  {2, "bori", "Shree Balaji Agencies को 2 bori Cheeni का ऑर्डर भेजूँ?"},
		"2 bori hi bhejo":    {2, "bori", "को 2 bori Cheeni का ऑर्डर भेजूँ?"},
		"bas 3":              {3, "bori", "को 3 bori Cheeni का ऑर्डर भेजूँ?"},
		"i want 2 bori only": {2, "bori", "को 2 bori Cheeni का ऑर्डर भेजूँ?"},
		"sirf 100 kilo":      {100, "kilo", "को 100 kilo Cheeni का ऑर्डर भेजूँ?"},
	} {
		r := newRig(t)
		r.expect("dedh kilo cheeni bik gayi", "को 5 bori का ऑर्डर भेजूँ?")
		r.expect(said, want.ask)
		if n := len(r.orders()); n != 0 {
			t.Fatalf("%q: %d orders saved before a haan", said, n)
		}
		r.expect("haan", "ऑर्डर पक्का हो गया")
		o := r.orders()
		if len(o) != 1 || o[0].ProductName != "Cheeni" || o[0].Qty != want.qty || o[0].Unit != want.unit {
			t.Fatalf("%q: orders %+v, want one of %v %s Cheeni", said, o, want.qty, want.unit)
		}
	}
}

func TestAStockLineWhileAnOrderIsAskedIsStillAStockLine(t *testing.T) {
	r := newRig(t)
	r.expect("dedh kilo cheeni bik gayi", "को 5 bori का ऑर्डर भेजूँ?")
	r.expect("aata 2 bori aa gayi", "Aata की 2 bori जोड़ दी")
	if got, _ := r.stockOf("Aata"); got != 200 {
		t.Fatalf("Aata stock %v, want 200", got)
	}
	r.say("haan")
	if n := len(r.orders()); n != 0 {
		t.Fatalf("%d orders saved after the question was dropped", n)
	}
}

func TestATooBigNewOrderQuantitySendsNothing(t *testing.T) {
	r := newRig(t)
	r.expect("dedh kilo cheeni bik gayi", "को 5 bori का ऑर्डर भेजूँ?")
	r.expect("sirf 20000 bori", "10000 से ज़्यादा नहीं")
	r.say("haan")
	if n := len(r.orders()); n != 0 {
		t.Fatalf("%d orders saved after a quantity above the cap", n)
	}
}

func TestWantingAProductAsksToOrderIt(t *testing.T) {
	r := newRig(t)
	r.expect("mujhe 2 bori cheeni chahiye", "को 2 bori Cheeni का ऑर्डर भेजूँ?")
	r.expect("haan", "ऑर्डर पक्का हो गया")
	if o := r.orders(); len(o) != 1 || o[0].Qty != 2 || o[0].Unit != "bori" {
		t.Fatalf("orders %+v, want 2 bori", o)
	}
}

func TestOnlyTheOwnerChangesAnOrder(t *testing.T) {
	r := newRig(t)
	r.expect("dedh kilo cheeni bik gayi", "को 5 bori का ऑर्डर भेजूँ?")
	h := r.helper("919800000031")
	r.as(h, "sirf 2 bori")
	r.expect("haan", "ऑर्डर पक्का हो गया")
	if o := r.orders(); len(o) != 1 || o[0].Qty != 5 {
		t.Fatalf("orders %+v, want the owner's 5 bori", o)
	}
}
