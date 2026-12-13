package nlu

import (
	"context"
	"strings"
	"testing"
)

func TestANewQuantityChangesTheOrderAskedAbout(t *testing.T) {
	ctx := qtyCtx
	ctx.Asking = AskOrder
	for text, want := range map[string]struct {
		product string
		qty     float64
		unit    string
	}{
		"nahi, sirf 2 bori":      {"", 2, "bori"},
		"2 bori hi bhejo":        {"", 2, "bori"},
		"bas 2 bori":             {"", 2, "bori"},
		"i want 2 bori only":     {"", 2, "bori"},
		"nahi 2 bori hi chahiye": {"", 2, "bori"},
		"sirf 100 kilo":          {"", 100, "kilo"},
		"bas 3":                  {"", 3, ""},
		"cheeni sirf 2 bori":     {"Cheeni", 2, "bori"},
		"सिर्फ़ 2 बोरी":          {"", 2, "बोरी"},
	} {
		in, _ := Rules{}.Parse(context.Background(), text, "", ctx)
		if in.Type != Reorder || in.Product != want.product || in.Qty != want.qty || UnitOf(in.Unit) != UnitOf(want.unit) {
			t.Errorf("%q: got %s %q %v %q, want reorder %q %v %q", text, in.Type, in.Product, in.Qty, in.Unit, want.product, want.qty, want.unit)
		}
	}
}

func TestAnotherMessageIsNotTakenForANewOrderQuantity(t *testing.T) {
	ctx := qtyCtx
	ctx.Asking = AskOrder
	for text, want := range map[string]string{
		"aata 2 bori aa gayi":     StockIn,
		"2 kilo cheeni bik gayi":  StockOut,
		"haan bhej do":            Yes,
		"nahi":                    No,
		"ok":                      Ack,
		"5 tarikh ko bhejna":      Unknown,
		"sirf 1.2.3 bori bhej do": Unknown,
	} {
		if in, _ := (Rules{}).Parse(context.Background(), text, "", ctx); in.Type != want && !(want == Unknown && in.Type != Reorder) {
			t.Errorf("%q: got %s, want %s", text, in.Type, want)
		}
	}
	for _, asking := range []string{"", "confirm"} {
		ctx.Asking = asking
		if in, _ := (Rules{}).Parse(context.Background(), "sirf 2 bori", "", ctx); in.Type == Reorder && in.Qty == 2 && in.Product == "" {
			t.Errorf("asking %q: a bare quantity was read as an order change", asking)
		}
	}
}

func TestWantingAProductIsAnOrder(t *testing.T) {
	for _, text := range []string{"mujhe 2 bori cheeni chahiye", "i want 2 bori cheeni only", "cheeni ki 2 bori chaiye", "need 2 bori cheeni"} {
		in, _ := Rules{}.Parse(context.Background(), text, "", qtyCtx)
		if in.Type != Reorder || in.Product != "Cheeni" || in.Qty != 2 || Canon(in.Unit) != Canon("bori") {
			t.Errorf("%q: got %s %q %v %q, want reorder of 2 bori Cheeni", text, in.Type, in.Product, in.Qty, in.Unit)
		}
	}
	if in, _ := (Rules{}).Parse(context.Background(), "Ramesh bhaiya ko 2 kilo cheeni chahiye", "", Context{Customers: testCtx.Customers, Products: qtyCtx.Products}); in.Type == Reorder {
		t.Errorf("what a customer wants was read as an order to a distributor")
	}
}

func TestHiAfterAWordIsNotAGreeting(t *testing.T) {
	for text, greeting := range map[string]bool{"hi": true, "hi kaya": true, "Hi, namaste": true, "hello": true, "2 bori hi": false, "aaj hi": false, "wahi hi hai": false} {
		if in, _ := (Rules{}).Parse(context.Background(), text, "", qtyCtx); (in.Type == Greeting) != greeting {
			t.Errorf("%q: got %s, greeting %v", text, in.Type, greeting)
		}
	}
}

func TestThePromptReadsANewOrderQuantity(t *testing.T) {
	for _, want := range []string{`"mujhe 2 bori cheeni chahiye"`, `"nahi, sirf 2 bori"`, `is reorder with that qty and unit`} {
		if !strings.Contains(systemPrompt, want) {
			t.Errorf("the prompt is missing %q", want)
		}
	}
	if in := parseWith(t, `{"intent":"reorder","qty":2,"unit":"bori","confidence":0.9}`, "nahi, sirf 2 bori"); in.Type != Reorder || in.Qty != 2 || in.Unit != "bori" {
		t.Errorf("the model's new order quantity came back as %+v", in)
	}
}
