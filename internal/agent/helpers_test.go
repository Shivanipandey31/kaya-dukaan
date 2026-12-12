package agent

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// helper joins the rig's shop as a helper and returns the member.
func (r *rig) helper(phone string) *store.Member {
	r.t.Helper()
	ctx := context.Background()
	if err := r.st.AttachPhone(ctx, r.shop, "919800000001"); err != nil {
		r.t.Fatal(err)
	}
	owner, err := r.st.Owner(ctx, r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	code, err := r.st.NewJoinCode(ctx, r.shop, &owner.ID, time.Minute)
	if err != nil {
		r.t.Fatal(err)
	}
	_, m, err := r.st.Join(ctx, phone, code)
	if err != nil {
		r.t.Fatal(err)
	}
	return m
}

func (r *rig) as(m *store.Member, text string) *Reply {
	r.t.Helper()
	rep, err := r.a.Handle(context.Background(), r.shop, Input{Text: text, STTConfidence: -1, Source: "test", Member: m})
	if err != nil {
		r.t.Fatalf("%q: %v", text, err)
	}
	return rep
}

func TestAHelperIsNeverOfferedAnOrder(t *testing.T) {
	r := newRig(t)
	h := r.helper("919800000012")
	for _, text := range []string{"aata kitna bacha hai?", "2 bori cheeni bik gayi"} {
		rep := r.as(h, text)
		if strings.Contains(rep.Text, "ऑर्डर भेजूँ") || len(rep.Options) > 0 && rep.Options[0] == "हाँ, भेज दो" {
			t.Fatalf("%q offered a helper an order: %q %v", text, rep.Text, rep.Options)
		}
		if p, err := r.st.GetPending(context.Background(), r.shop); err != nil || p != nil && p.Kind == "send_order" {
			t.Fatalf("%q left an order waiting for a helper: %+v (err %v)", text, p, err)
		}
	}
	if rep := r.as(h, "aata kitna bacha hai?"); !strings.Contains(rep.Text, "Aata का स्टॉक कम है, सिर्फ़ 2 bori") {
		t.Fatalf("the helper was not told the stock: %q", rep.Text)
	}
	if rep := r.say("aata kitna bacha hai?"); !strings.Contains(rep.Text, "ऑर्डर भेजूँ") {
		t.Fatalf("the owner on the dashboard is still offered the order: %q", rep.Text)
	}
}

func TestOwnerAndHelperFollowUpsStayApart(t *testing.T) {
	r := newRig(t)
	h := r.helper("919800000012")
	r.as(h, "aata kitna bacha hai?")
	r.expect("Ramesh bhaiya ka kitna baaki hai?", "₹880")
	if rep := r.as(h, "aur cheeni?"); !strings.Contains(rep.Text, "Cheeni") {
		t.Fatalf("the helper's follow-up carried on the owner's question: %q", rep.Text)
	}
}
