package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// modelSays stands in for the model, always reading the same intent.
type modelSays nlu.Intent

func (modelSays) Name() string { return "groq-llm" }

func (m modelSays) Parse(context.Context, string, string, nlu.Context) (nlu.Intent, error) {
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
	r.a.Parser = modelSays{Type: nlu.SwitchShop, Shop: "Balaji Stores"}
	if rep := r.on(owner, shops, "mujhe Balaji wale khaate mein le chalo"); rep.Text != "अब Balaji Stores का खाता खुला है।" {
		t.Fatalf("got %q", rep.Text)
	}
	now, err := r.st.PhoneShops(context.Background(), owner.Phone)
	if err != nil || now[0].Shop.Name != "Balaji Stores" {
		t.Fatalf("the active shop is %+v (err %v)", now[0].Shop, err)
	}
	r.a.Parser = modelSays{Type: nlu.ListShops}
	if rep := r.on(owner, now, "kitni dukaan hain meri"); !strings.Contains(rep.Text, "आपकी दुकानें: Balaji Stores") {
		t.Fatalf("got %q", rep.Text)
	}
}

func TestTheDashboardPointsToItsShopPicker(t *testing.T) {
	r := newRig(t)
	for _, kind := range []string{nlu.NewShop, nlu.SwitchShop, nlu.ListShops} {
		r.a.Parser = modelSays{Type: kind}
		r.expect("dusri dukaan kholo", "ऊपर से दुकान चुनिए")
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
	r.a.Parser = modelSays{Type: nlu.AddCredit, Customer: "Ramesh", Amount: 200, Shop: "Balaji Stores"}
	rep := r.on(owner, shops, "Balaji wali dukaan ke Ramesh ko 200 ka udhaar")
	if rep.Text != "ये Balaji Stores के लिए है? पहले बोलिए: Balaji Stores पे चलो, फिर दोबारा बोलिए।" {
		t.Fatalf("got %q", rep.Text)
	}
	if after, err := r.st.EntriesEver(context.Background(), r.shop); err != nil || after != before {
		t.Fatalf("entries went from %d to %d (err %v)", before, after, err)
	}
	r.a.Parser = modelSays{Type: nlu.AddCredit, Customer: "Ramesh Yadav", Amount: 200, Shop: shops[0].Shop.Name}
	if rep := r.on(owner, shops, "Ramesh Yadav ko 200 ka udhaar"); !strings.Contains(rep.Text, "₹200") {
		t.Fatalf("naming this shop got %q", rep.Text)
	}
}
