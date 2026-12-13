package agent

import (
	"context"
	"strings"
	"testing"
)

func TestAReminderReachesTheCustomerOnceTheirNumberIsSaved(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	pintu := r.customerID("Pintu Singh")

	r.expect("Pintu ko yaad dilao", "याद")
	r.expect("haan", "नंबर खाते में नहीं")
	if n := len(r.sender.messages()); n != 0 {
		t.Fatalf("%d messages went out without a number", n)
	}

	if _, err := r.st.SetCustomerPhone(ctx, r.shop, pintu, "919800000002", false, nil); err != nil {
		t.Fatal(err)
	}
	if rep := r.say("Pintu ko yaad dilao"); !strings.Contains(rep.Text, "…0002") || strings.Contains(rep.Speak, "0002") {
		t.Fatalf("the question shows %q and says %q", rep.Text, rep.Speak)
	}
	r.say("haan")
	sent := r.sender.messages()
	if len(sent) != 1 || !strings.HasPrefix(sent[0], "919800000002|") {
		t.Fatalf("sent %q", sent)
	}
	if got := r.reminders(); len(got) == 0 || got[0].Status != "sent" {
		t.Fatalf("reminders %+v", got)
	}
}

func TestChangingTheNumberDropsTheReminderQuestionAboutTheOldOne(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	pintu := r.customerID("Pintu Singh")
	if _, err := r.st.SetCustomerPhone(ctx, r.shop, pintu, "919800000002", false, nil); err != nil {
		t.Fatal(err)
	}
	r.expect("Pintu ko yaad dilao", "…0002")
	if _, err := r.st.SetCustomerPhone(ctx, r.shop, pintu, "919800000003", false, nil); err != nil {
		t.Fatal(err)
	}
	r.say("haan")
	if sent := r.sender.messages(); len(sent) != 0 {
		t.Fatalf("a haan given for …0002 sent %q", sent)
	}
}

func (r *rig) customerID(name string) int64 {
	r.t.Helper()
	list, err := r.st.Customers(context.Background(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	for _, c := range list {
		if c.Name == name {
			return c.ID
		}
	}
	r.t.Fatalf("no customer %s", name)
	return 0
}
