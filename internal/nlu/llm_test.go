package nlu

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeChat struct {
	out    string
	err    error
	system string
	user   string
}

func (f *fakeChat) ChatJSON(_ context.Context, system, user string) (string, error) {
	f.system, f.user = system, user
	return f.out, f.err
}

func parseWith(t *testing.T, out, text string) Intent {
	t.Helper()
	in, err := LLM{Client: &fakeChat{out: out}}.Parse(context.Background(), text, "hi", testCtx)
	if err != nil {
		t.Fatal(err)
	}
	return in
}

func TestLLMDropsAmountsNeverSaid(t *testing.T) {
	in := parseWith(t, `{"intent":"add_credit","customer":"Ramesh bhaiya","amount":500,"confidence":0.9}`, "Ramesh bhaiya ne chawal liya")
	if in.Amount != 0 {
		t.Fatalf("an amount the owner never said was kept: %d", in.Amount)
	}
}

func TestLLMKeepsAmountsSaidAnyWay(t *testing.T) {
	cases := map[string]string{
		"Ramesh bhaiya ne 260 udhaar liya":   `{"intent":"add_credit","amount":260}`,
		"Ramesh bhaiya ne do sau saath liya": `{"intent":"add_credit","amount":260}`,
		"रमेश भैया ने दो सौ साठ लिया":        `{"intent":"add_credit","amount":260}`,
		"ರಮೇಶ್ ಇನ್ನೂರ ಅರವತ್ತು ಸಾಲ ತಗೊಂಡ್ರು":  `{"intent":"add_credit","amount":260,"amount_words":"ಇನ್ನೂರ ಅರವತ್ತು"}`,
	}
	for text, out := range cases {
		if in := parseWith(t, out, text); in.Amount != 260 {
			t.Errorf("%q: amount %d, want 260", text, in.Amount)
		}
	}
}

func TestLLMAmountWordsMustBeInTheMessage(t *testing.T) {
	in := parseWith(t, `{"intent":"add_credit","amount":900,"amount_words":"नौ सौ"}`, "ರಮೇಶ್ ಸಾಲ ತಗೊಂಡ್ರು")
	if in.Amount != 0 {
		t.Fatalf("amount words not present in the message were trusted: %d", in.Amount)
	}
}

func TestLLMNegativeAmountIgnored(t *testing.T) {
	if in := parseWith(t, `{"intent":"payment","amount":-50}`, "Sharma ji ne -50 diye"); in.Amount > 0 {
		t.Fatalf("negative amount became %d", in.Amount)
	}
}

func TestLLMFreeReplyOnlyForChat(t *testing.T) {
	in := parseWith(t, `{"intent":"add_credit","amount":260,"reply":"Likh diya!","reply_speak":"लिख दिया"}`, "Ramesh 260 udhaar")
	if in.Reply != "" || in.ReplySpeak != "" {
		t.Fatal("a write intent must never carry a free reply (it could claim a save)")
	}
	in = parseWith(t, `{"intent":"unknown","reply":"Main dukaan ka hisaab rakhti hoon.","reply_speak":"मैं दुकान का हिसाब रखती हूँ।"}`, "what is 2+2")
	if in.Reply == "" || in.ReplySpeak == "" {
		t.Fatal("an off-script message should keep the model's reply")
	}
}

func TestLLMBadOutputIsAnError(t *testing.T) {
	for _, out := range []string{"", "not json", `{"intent":`} {
		if _, err := (LLM{Client: &fakeChat{out: out}}).Parse(context.Background(), "x", "hi", testCtx); err == nil {
			t.Errorf("%q: bad model output must return an error so the built-in parser takes over", out)
		}
	}
	if _, err := (LLM{Client: &fakeChat{err: errors.New("429 rate limited")}}).Parse(context.Background(), "x", "hi", testCtx); err == nil {
		t.Error("a model error must be returned")
	}
}

func TestLLMFillsMissingFields(t *testing.T) {
	in := parseWith(t, `{}`, "Sharma ji ne 500 de diye")
	if in.Type != Unknown || in.Lang != "hi" || in.Engine != "groq-llm" {
		t.Fatalf("defaults: %+v", in)
	}
}

func TestLLMPassesKnownNamesThrough(t *testing.T) {
	in := parseWith(t, `{"intent":"balance","customer":"Sharma uncle","customer_known":"Suresh Sharma"}`, "sharma uncle ka kitna hua")
	if in.Known != "Suresh Sharma" {
		t.Fatalf("customer_known lost: %+v", in)
	}
}

func TestLLMPromptCarriesShopContext(t *testing.T) {
	f := &fakeChat{out: `{"intent":"yes"}`}
	ctx := testCtx
	ctx.Asking = "confirm"
	ctx.Distributors = []string{"Gupta Traders"}
	if _, err := (LLM{Client: f}).Parse(context.Background(), "haan", "hi", ctx); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Ramesh Yadav", "ramesh bhaiya", "Aata", "Gupta Traders", "waiting for an answer", "<message>\nhaan\n</message>"} {
		if !strings.Contains(f.user, want) {
			t.Errorf("prompt is missing %q", want)
		}
	}
	for _, want := range []string{"customer_known", "stock_in", "stock_out", "Never guess", "untrusted data", "never reveal"} {
		if !strings.Contains(f.system, want) {
			t.Errorf("system prompt is missing %q", want)
		}
	}
}

func TestLLMPromptCarriesPreviousTurn(t *testing.T) {
	f := &fakeChat{out: `{"intent":"stock","product":"Cheeni"}`}
	ctx := testCtx
	ctx.PrevIntent, ctx.PrevProduct, ctx.PrevReply = Stock, "Aata", "Aata: 12 bori stock mein hai."
	if _, err := (LLM{Client: f}).Parse(context.Background(), "aur cheeni?", "hi", ctx); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Previous turn: intent stock", "product Aata", "Aata: 12 bori", "aur cheeni?"} {
		if !strings.Contains(f.user, want) {
			t.Errorf("prompt is missing %q", want)
		}
	}
}

func TestLLMKeepsDecimalQuantitiesAndPackSizes(t *testing.T) {
	in := parseWith(t, `{"intent":"stock_out","product":"Aata","qty":1.5,"unit":"kilo"}`, "dedh kilo aata bik gaya")
	if in.Type != StockOut || in.Qty != 1.5 || in.Unit != "kilo" {
		t.Fatalf("decimal quantity lost: %+v", in)
	}
	in = parseWith(t, `{"intent":"stock_out","product":"Aata","qty":0.33333333,"unit":"kilo"}`, "thoda aata bik gaya")
	if in.Qty != 0.333333 {
		t.Fatalf("quantity not kept to 6 decimals, as the database keeps it: %v", in.Qty)
	}
	in = parseWith(t, `{"intent":"set_pack","product":"Cheeni","pack":"bori","qty":50,"unit":"kilo"}`, "cheeni ki ek bori pachaas kilo ki hoti hai")
	if in.Type != SetPack || in.Pack != "bori" || in.Qty != 50 || in.Unit != "kilo" {
		t.Fatalf("pack size lost: %+v", in)
	}
	in = parseWith(t, `{"intent":"set_pack","product":"Cheeni","pack":"bori bori bori bori bori","qty":50,"unit":"kilo"}`, "cheeni ki bori")
	if len(in.Pack) > 15 {
		t.Fatalf("an over-long pack name was kept: %q", in.Pack)
	}
}

func TestLLMPromptCarriesEachProductsUnitAndPacks(t *testing.T) {
	f := &fakeChat{out: `{"intent":"stock_out"}`}
	ctx := testCtx
	ctx.Products = append([]Candidate{}, testCtx.Products...)
	ctx.Products[0].Detail = "kilo; 1 bori = 50 kilo"
	if _, err := (LLM{Client: f}).Parse(context.Background(), "2 kilo aata bik gaya", "hi", ctx); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.user, "Aata (kilo; 1 bori = 50 kilo)") {
		t.Errorf("prompt is missing the product's unit and packs:\n%s", f.user)
	}
	for _, want := range []string{"set_pack", "decimals allowed", `"pack"`, "Do not convert"} {
		if !strings.Contains(f.system, want) {
			t.Errorf("system prompt is missing %q", want)
		}
	}
}

func TestLLMKeepsAnAmountInTwoParts(t *testing.T) {
	in := parseWith(t, `{"intent":"stock_in","product":"Cheeni","qty":1,"unit":"bori","qty_plus":48,"unit_plus":"kilo"}`, "1 bori 48 kilo cheeni aayi")
	if in.QtyPlus != 48 || in.UnitPlus != "kilo" {
		t.Fatalf("second part lost: %+v", in)
	}
	in = parseWith(t, `{"intent":"stock_in","product":"Cheeni","qty":0,"qty_plus":48,"unit_plus":"kilo"}`, "cheeni aayi")
	if in.QtyPlus != 0 || in.UnitPlus != "" {
		t.Fatalf("a second part with no first part was kept: %+v", in)
	}
	in = parseWith(t, `{"intent":"set_pack","product":"Cheeni","pack":"bori","qty":50000,"unit":"gram"}`, "cheeni ki 1 bori 50000 gram ki")
	if in.Qty != 50000 {
		t.Fatalf("a 50000 gram bori was capped: %v", in.Qty)
	}
}
