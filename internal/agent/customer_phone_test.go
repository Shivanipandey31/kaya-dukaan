package agent

import (
	"context"
	"strings"
	"testing"
)

func TestAReminderWithNoNumberAsksForItAndSendsOnlyAfterHaan(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	pintu := r.customerID("Pintu Singh")

	r.expect("Pintu ko yaad dilao", "Pintu Singh का नंबर भेज दो, या उनका कॉन्टैक्ट शेयर कर दो।")
	// A shared contact card reaches Kaya as the number written on it.
	rep := r.expect("+91 98000-00002", "✅ Pintu Singh का नंबर सेव कर लिया।")
	if !strings.Contains(rep.Text, "याद दिलाऊँ") || !strings.Contains(rep.Text, "…0002") || strings.Contains(rep.Speak, "0002") {
		t.Fatalf("after the number, the question shows %q and says %q", rep.Text, rep.Speak)
	}
	if n := len(r.sender.messages()); n != 0 {
		t.Fatalf("%d messages went out before haan", n)
	}
	if c, _ := r.st.Customer(ctx, r.shop, pintu); c.Phone != "919800000002" || c.PhoneCheck {
		t.Fatalf("saved %+v", c)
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

func TestTheAskedNumberIsCheckedLikeTheAppsOne(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	sharma := r.customerID("Suresh Sharma")
	if _, err := r.st.SetCustomerPhone(ctx, r.shop, sharma, "919800000002", false, nil); err != nil {
		t.Fatal(err)
	}
	h := r.helper("919800000012")
	r.expect("Pintu ko yaad dilao", "नंबर भेज दो")
	r.expect("9800000002", "ये नंबर पहले से Suresh Sharma के खाते में है")
	r.expect("98000 00012", "किसी हेल्पर का अपना नंबर")
	r.as(h, "9800000003")
	if c, _ := r.st.Customer(ctx, r.shop, r.customerID("Pintu Singh")); c.Phone != "" {
		t.Fatalf("saved %q from a refused number or a helper", c.Phone)
	}
	r.expect("98000 00003", "✅ Pintu Singh का नंबर सेव कर लिया।")
}

func TestTheFirstReminderToAContactsNumberShowsItAndAsksOnce(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	pintu := r.customerID("Pintu Singh")
	if _, err := r.st.SetCustomerPhone(ctx, r.shop, pintu, "919812345602", true, nil); err != nil {
		t.Fatal(err)
	}
	rep := r.expect("Pintu ko yaad dilao", "Pintu Singh (98xxxx02) को ₹")
	if !strings.Contains(rep.Text, "कॉन्टैक्ट से आया") || strings.Contains(rep.Speak, "98xxxx02") || strings.Contains(rep.Speak, "02)") {
		t.Fatalf("the question shows %q and says %q", rep.Text, rep.Speak)
	}
	checkSpeakable(t, rep)
	r.say("nahi")
	if n := len(r.sender.messages()); n != 0 {
		t.Fatalf("%d messages went out on nahi", n)
	}
	r.expect("Pintu ko yaad dilao", "(98xxxx02)")
	r.expect("ok", "हाँ")
	if n := len(r.sender.messages()); n != 0 {
		t.Fatalf("%d messages went out on a word that is not haan", n)
	}
	r.expect("Pintu ko yaad dilao", "(98xxxx02)")
	r.say("haan")
	if sent := r.sender.messages(); len(sent) != 1 || !strings.HasPrefix(sent[0], "919812345602|") {
		t.Fatalf("sent %q", sent)
	}
	if c, _ := r.st.Customer(ctx, r.shop, pintu); c.PhoneCheck {
		t.Fatal("still asked about after the owner's haan")
	}
	if rep := r.say("Pintu ko yaad dilao"); strings.Contains(rep.Text, "98xxxx02") || !strings.Contains(rep.Text, "…5602") {
		t.Fatalf("asked about the number again: %q", rep.Text)
	}
}

func TestTheSummaryShowsAContactsNumberBeforeItsFirstReminder(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	for _, c := range r.customers() {
		if c.Overdue {
			if _, err := r.st.SetCustomerPhone(ctx, r.shop, c.ID, "919812345601", true, nil); err != nil {
				t.Fatal(err)
			}
			rep := r.expect("aaj ka hisaab sunao", c.Name+" (₹")
			if !strings.Contains(rep.Text, "98xxxx") || strings.Contains(rep.Speak, "xxxx") {
				t.Fatalf("summary shows %q and says %q", rep.Text, rep.Speak)
			}
			r.say("haan")
			if got, _ := r.st.Customer(ctx, r.shop, c.ID); got.PhoneCheck {
				t.Fatal("still asked about after the owner's haan to the summary")
			}
			return
		}
	}
	t.Fatal("the demo shop has no overdue customer")
}

func TestOnlyANewKhataAsksTheOwnersAppForANumber(t *testing.T) {
	r := newRig(t)
	type told struct{ shop, id int64 }
	var got []told
	r.a.OnNewKhata = func(shopID, id int64) { got = append(got, told{shopID, id}) }
	r.say("Sharma ji ne 200 udhaar liya")
	if len(got) != 0 {
		t.Fatalf("an existing khata asked for a number: %v", got)
	}
	r.expect("Gopal ne 200 udhaar liya", "नया")
	r.say("haan")
	id := r.customerID("Gopal")
	if len(got) != 1 || got[0] != (told{r.shop, id}) {
		t.Fatalf("told %v, want shop %d khata %d once", got, r.shop, id)
	}
}

func TestKhatasHeldInSetupAskForNumbersOnceWritten(t *testing.T) {
	r := newShopRig(t)
	var got []int64
	r.a.OnNewKhata = func(_, id int64) { got = append(got, id) }
	r.say("Ramesh ko 200 udhaar")
	if len(got) != 0 {
		t.Fatalf("asked before the khata was written: %v", got)
	}
	r.say("Shree Ganesh Kirana")
	r.say("Sharma ji")
	if len(got) != 1 || got[0] != r.customerID("Ramesh") {
		t.Fatalf("told %v", got)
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

func TestPhoneInReadsANumberHoweverItIsWritten(t *testing.T) {
	for text, want := range map[string]string{
		"+91 98000-00002":                "919800000002",
		"098000 00002":                   "919800000002",
		"Pintu ka number 9800000002 hai": "919800000002",
		"919800000002":                   "919800000002",
		"011 2345 6789":                  "",
		"200 udhaar":                     "",
		"12345":                          "",
		"58000 00002":                    "",
	} {
		got, ok := phoneIn(text)
		if got != want || ok != (want != "") {
			t.Errorf("%q: got %q %v, want %q", text, got, ok, want)
		}
	}
}
