package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

func (r *rig) phoneOf(id int64) string {
	r.t.Helper()
	c, err := r.st.Customer(context.Background(), r.shop, id)
	if err != nil {
		r.t.Fatal(err)
	}
	return c.Phone
}

func (r *rig) propose(kind string, id int64, phone, contact string) *Reply {
	r.t.Helper()
	rep, err := r.a.ProposePhone(context.Background(), r.shop, Proposal{Kind: kind, ID: id, Phone: phone, Contact: contact})
	if err != nil {
		r.t.Fatal(err)
	}
	return rep
}

func TestAReminderWithoutANumberTellsTheAppWho(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	pintu := r.customerID("Pintu Singh")
	r.say("Pintu ko yaad dilao")
	rep := r.expect("haan", "काया ऐप में कॉन्टैक्ट से नंबर चुन सकते हैं")
	if len(rep.NeedPhone) != 1 || rep.NeedPhone[0] != (NeedPhone{Kind: store.KindCustomer, ID: pintu, Name: "Pintu Singh"}) {
		t.Fatalf("need_phone %+v", rep.NeedPhone)
	}
	if rep := r.say("Pintu ka hisaab"); len(rep.NeedPhone) != 0 {
		t.Fatalf("a balance asked for a number: %+v", rep.NeedPhone)
	}
}

func TestAnOrderWithoutANumberTellsTheAppWhichDistributor(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	r.expect("aata ka order bhej do", "ऑर्डर भेजूँ")
	rep := r.expect("haan, bhej do", "ऑर्डर पक्का")
	if len(rep.NeedPhone) != 1 || rep.NeedPhone[0].Kind != store.KindDistributor || !strings.Contains(rep.Text, rep.NeedPhone[0].Name) {
		t.Fatalf("need_phone %+v in %q", rep.NeedPhone, rep.Text)
	}
	dist := rep.NeedPhone[0]

	ask := r.propose(store.KindDistributor, dist.ID, "919800000005", "Gupta Traders")
	if !strings.Contains(ask.Text, "Gupta Traders") || !strings.Contains(ask.Text, "…0005") || strings.Contains(ask.Speak, "0005") {
		t.Fatalf("asked %q / %q", ask.Text, ask.Speak)
	}
	if n := len(r.sender.messages()); n != 0 {
		t.Fatalf("%d messages before haan", n)
	}
	r.expect("haan", "ऑर्डर भेज दिया")
	sent := r.sender.messages()
	if len(sent) != 1 || !strings.HasPrefix(sent[0], "919800000005|") {
		t.Fatalf("sent %q", sent)
	}
	if o := r.orders(); len(o) == 0 || o[0].Status != store.OrderSent {
		t.Fatalf("orders %+v", o)
	}
}

func TestAProposedNumberIsSavedAndUsedOnlyOnHaan(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	pintu := r.customerID("Pintu Singh")

	ask := r.propose(store.KindCustomer, pintu, "919800000002", "Pintu Bhai Garage")
	if !strings.Contains(ask.Text, "Pintu Bhai Garage") || !strings.Contains(ask.Text, "…0002") || len(ask.Options) != 2 {
		t.Fatalf("asked %+v", ask)
	}
	if strings.Contains(ask.Speak, "0002") {
		t.Fatalf("the digits are spoken: %q", ask.Speak)
	}
	if p := r.phoneOf(pintu); p != "" {
		t.Fatalf("saved %q before haan", p)
	}
	r.expect("haan", "सेव कर लिया")
	if p := r.phoneOf(pintu); p != "919800000002" {
		t.Fatalf("after haan the number is %q", p)
	}
	sent := r.sender.messages()
	if len(sent) != 1 || !strings.HasPrefix(sent[0], "919800000002|Namaste Pintu Singh") {
		t.Fatalf("sent %q", sent)
	}

	r.expect("Pintu ko yaad dilao", "…0002")
	r.say("haan")
	if n := len(r.sender.messages()); n != 2 {
		t.Fatalf("the saved number was not used next time: %d messages", n)
	}
}

func TestNahiToAProposedNumberChangesNothing(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	pintu := r.customerID("Pintu Singh")
	r.propose(store.KindCustomer, pintu, "919800000002", "Pintu")
	r.say("nahi")
	r.say("haan")
	if p := r.phoneOf(pintu); p != "" {
		t.Fatalf("saved %q after nahi", p)
	}
	if n := len(r.sender.messages()); n != 0 {
		t.Fatalf("%d messages after nahi", n)
	}
}

func TestAnOldProposalIsNotTakenByALateHaan(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	pintu := r.customerID("Pintu Singh")
	r.propose(store.KindCustomer, pintu, "919800000002", "Pintu")
	if _, err := r.pool.Exec(context.Background(), `UPDATE pending SET created_at = now() - interval '2 days' WHERE shop_id = $1`, r.shop); err != nil {
		t.Fatal(err)
	}
	r.say("haan")
	if p := r.phoneOf(pintu); p != "" || len(r.sender.messages()) != 0 {
		t.Fatalf("a stale proposal saved %q and sent %q", p, r.sender.messages())
	}
}

func TestAProposalStaysInsideItsShop(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	other, err := r.st.CreateShop(ctx, "919800000077")
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := r.st.CreateCustomer(ctx, other.ID, "Pintu Singh", []string{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.a.ProposePhone(ctx, r.shop, Proposal{Kind: store.KindCustomer, ID: theirs, Phone: "919800000002"}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("another shop's customer: %v", err)
	}
	if _, err := r.a.ProposePhone(ctx, r.shop, Proposal{Kind: store.KindDistributor, ID: theirs, Phone: "919800000002"}); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a customer id as a distributor: %v", err)
	}
	if p, _ := r.st.GetPending(ctx, r.shop); p != nil {
		t.Fatalf("a refused proposal left a question: %+v", p)
	}
}

func TestAProposedNumberAnotherCustomerHasIsFlagged(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if _, err := r.st.SetCustomerPhone(ctx, r.shop, r.customerID("Raju Naik"), "919800000002", false, nil); err != nil {
		t.Fatal(err)
	}
	ask := r.propose(store.KindCustomer, r.customerID("Pintu Singh"), "919800000002", "Pintu")
	if !strings.Contains(ask.Text, "Raju Naik") {
		t.Fatalf("no warning: %q", ask.Text)
	}
	if _, err := r.a.ProposePhone(ctx, r.shop, Proposal{Kind: store.KindCustomer, ID: r.customerID("Pintu Singh"), Phone: "919811110001"}); err != nil {
		t.Fatal(err)
	}
}
