package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// modelReads stands in for the model, always reading the same intent.
type modelReads nlu.Intent

func (modelReads) Name() string { return "groq-llm" }

func (m modelReads) Parse(context.Context, string, string, nlu.Context) (nlu.Intent, error) {
	in := nlu.Intent(m)
	in.Engine, in.Confidence = "groq-llm", 0.9
	return in, nil
}

// twoShops gives the rig's owner a second shop, Balaji Stores, and returns the owner and both
// shops, the rig's one active.
func (r *rig) twoShops() (*store.Member, []store.Membership) {
	r.t.Helper()
	ctx := context.Background()
	const phone = "919800000001"
	if err := r.st.AttachPhone(ctx, r.shop, phone); err != nil {
		r.t.Fatal(err)
	}
	b, err := r.st.AddShop(ctx, phone, "hi", "Sharma ji")
	if err != nil {
		r.t.Fatal(err)
	}
	if err := r.st.FinishOnboarding(ctx, b.ID, "Balaji Stores", "Sharma ji", "hi"); err != nil {
		r.t.Fatal(err)
	}
	if err := r.st.SetActive(ctx, phone, r.shop); err != nil {
		r.t.Fatal(err)
	}
	shops, err := r.st.PhoneShops(ctx, phone)
	if err != nil || len(shops) != 2 || shops[0].Shop.ID != r.shop {
		r.t.Fatalf("the owner's shops: %+v (err %v)", shops, err)
	}
	return shops[0].Member, shops
}

func (r *rig) on(m *store.Member, shops []store.Membership, text string) *Reply {
	r.t.Helper()
	rep, err := r.a.Handle(context.Background(), r.shop, Input{Text: text, STTConfidence: -1, Source: "whatsapp", Member: m, Shops: shops})
	if err != nil {
		r.t.Fatalf("%q: %v", text, err)
	}
	return rep
}

func TestTheModelSwitchesShops(t *testing.T) {
	r := newRig(t)
	owner, shops := r.twoShops()
	r.a.Parser = modelReads{Type: nlu.SwitchShop, Shop: "Balaji Stores"}
	if rep := r.on(owner, shops, "mujhe Balaji wale khaate mein le chalo"); rep.Text != "अब Balaji Stores का खाता खुला है।" {
		t.Fatalf("got %q", rep.Text)
	}
	now, err := r.st.PhoneShops(context.Background(), owner.Phone)
	if err != nil || now[0].Shop.Name != "Balaji Stores" {
		t.Fatalf("the active shop is %+v (err %v)", now[0].Shop, err)
	}
	r.a.Parser = modelReads{Type: nlu.ListShops}
	if rep := r.on(owner, now, "kitni dukaan hain meri"); !strings.Contains(rep.Text, "आपकी दुकानें: Balaji Stores") {
		t.Fatalf("got %q", rep.Text)
	}
}

// A signed-in website or app is for one shop, so shops are switched and added on WhatsApp.
func TestTheDashboardPointsToWhatsAppForShops(t *testing.T) {
	r := newRig(t)
	for _, kind := range []string{nlu.NewShop, nlu.SwitchShop, nlu.ListShops} {
		r.a.Parser = modelReads{Type: kind}
		r.expect("dusri dukaan kholo", "व्हाट्सऐप पर बोलिए: दुकान बदलो, या नई दुकान जोड़ो।")
	}
	if n, err := r.st.Shops(context.Background()); err != nil || len(n) != 1 {
		t.Fatalf("the dashboard made a shop: %d (err %v)", len(n), err)
	}
}

func TestAnEntryForTheOtherShopIsNotWrittenHere(t *testing.T) {
	r := newRig(t)
	owner, shops := r.twoShops()
	before, err := r.st.EntriesEver(context.Background(), r.shop)
	if err != nil {
		t.Fatal(err)
	}
	r.a.Parser = modelReads{Type: nlu.AddCredit, Customer: "Ramesh", Amount: 200, Shop: "Balaji Stores"}
	rep := r.on(owner, shops, "Balaji wali dukaan ke Ramesh ko 200 ka udhaar")
	if rep.Text != "ये Balaji Stores के लिए है? पहले बोलिए: Balaji Stores पे चलो, फिर दोबारा बोलिए।" {
		t.Fatalf("got %q", rep.Text)
	}
	if after, err := r.st.EntriesEver(context.Background(), r.shop); err != nil || after != before {
		t.Fatalf("entries went from %d to %d (err %v)", before, after, err)
	}
	r.a.Parser = modelReads{Type: nlu.AddCredit, Customer: "Ramesh Yadav", Amount: 200, Shop: shops[0].Shop.Name}
	if rep := r.on(owner, shops, "Ramesh Yadav ko 200 ka udhaar"); !strings.Contains(rep.Text, "₹200") {
		t.Fatalf("naming this shop got %q", rep.Text)
	}
}

// M1: when the model reads "new shop", Kaya asks first, and the shop made by the yes has Kaya's
// question in its own chat, so its setup takes the next message as its name.
func TestTheModelsNewShopIsNamedByTheNextMessage(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	owner, shops := r.twoShops()
	rules := r.a.Parser
	r.a.Parser = modelReads{Type: nlu.NewShop}
	if rep := r.on(owner, shops, "mujhe ek naya outlet kholna hai"); rep.Text != "नई दुकान जोड़ूँ? हाँ बोलिए तो जोड़ दूँगी।" {
		t.Fatalf("got %q", rep.Text)
	}
	r.a.Parser = rules
	rep, _, err := r.a.ShopCommand(ctx, owner.Phone, "haan", -1, shops)
	if err != nil || rep == nil || rep.Text != "नई दुकान का नाम बोलिए।" {
		t.Fatalf("the yes got %+v (err %v)", rep, err)
	}
	now, err := r.st.PhoneShops(ctx, owner.Phone)
	if err != nil || len(now) != 3 || now[0].Shop.Name != "" {
		t.Fatalf("after the yes: %+v (err %v)", now, err)
	}
	got, err := r.a.Handle(ctx, now[0].Shop.ID, Input{Text: "Laxmi Bhandar", STTConfidence: -1, Source: "whatsapp", Member: now[0].Member, Shops: now})
	if err != nil || !strings.Contains(got.Text, "Laxmi Bhandar") || strings.Contains(got.Text, "मैं काया हूँ") {
		t.Fatalf("the name after the yes got %q (err %v), want the shop named without the intro", got.Text, err)
	}
}

// M1: an answer the model's switch gives about another shop is kept in that shop's chat too.
func TestTheModelsSwitchIsKeptInTheShopItOpens(t *testing.T) {
	r := newRig(t)
	owner, shops := r.twoShops()
	r.a.Parser = modelReads{Type: nlu.SwitchShop, Shop: "Balaji Stores"}
	r.on(owner, shops, "mujhe Balaji wale khaate mein le chalo")
	msgs, err := r.st.Messages(context.Background(), shops[1].Shop.ID, 10)
	if err != nil || len(msgs) == 0 || msgs[len(msgs)-1].Text != "अब Balaji Stores का खाता खुला है।" {
		t.Fatalf("Balaji's chat: %+v (err %v)", msgs, err)
	}
}

// M2: a customer whose name is part of a shop's name is the customer, with one shop or two.
func TestACustomerNamedLikeAShopIsTheCustomer(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	owner, shops := r.twoShops()
	if _, err := r.st.CreateCustomer(ctx, r.shop, "Balaji", []string{}); err != nil {
		t.Fatal(err)
	}
	if rep := r.on(owner, shops, "Balaji pe 500 udhaar"); !strings.Contains(rep.Text, "₹500") || strings.Contains(rep.Text, "Balaji Stores") {
		t.Fatalf("two shops: got %q", rep.Text)
	}
	list, err := r.st.Customers(ctx, r.shop)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if c.Name == "Balaji" && c.Balance != 500 {
			t.Errorf("Balaji owes %d, want 500", c.Balance)
		}
	}
	// With one shop, the shop's name is never taken out of a message, so "Gupta" finds the
	// customer saved as "Gupta Uncle", as it did before a number could have two shops.
	if err := r.st.SetShopName(ctx, r.shop, "Gupta Kirana"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.CreateCustomer(ctx, r.shop, "Gupta Uncle", []string{}); err != nil {
		t.Fatal(err)
	}
	one := shops[:1]
	one[0].Shop.Name = "Gupta Kirana"
	if rep := r.on(owner, one, "Gupta pe 300 udhaar"); !strings.Contains(rep.Text, "Gupta") || strings.Contains(rep.Text, "किसके खाते में") {
		t.Fatalf("one shop: got %q", rep.Text)
	}
}
