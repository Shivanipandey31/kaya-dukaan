package agent

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/billing"
	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

func TestADashboardShopNameIsTidiedOrRefused(t *testing.T) {
	for in, want := range map[string]string{
		"  Balaji   Kirana ":    "Balaji Kirana",
		"बालाजी किराना":         "बालाजी किराना",
		strings.Repeat("क", 60): strings.Repeat("क", 60),
	} {
		if got, err := ShopName(in); err != nil || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, err, want)
		}
	}
	for in, want := range map[string]error{
		"":                      ErrShopNameEmpty,
		"   \t ":                ErrShopNameEmpty,
		strings.Repeat("a", 61): ErrShopNameLong,
		"Balaji <b>Kirana</b>":  ErrShopNameBad,
		"Shop\x00One":           ErrShopNameBad,
		"https://example.com":   ErrShopNameBad,
	} {
		if _, err := ShopName(in); !errors.Is(err, want) {
			t.Errorf("%q: %v, want %v", in, err, want)
		}
	}
}

// ownerOf makes a set-up shop owned by phone, active on WhatsApp now.
func (r *rig) ownerOf(phone, name, lang, owner string) *store.Shop {
	r.t.Helper()
	ctx := context.Background()
	sh, err := r.st.AddShop(ctx, phone, lang, owner)
	if err != nil {
		r.t.Fatal(err)
	}
	if err := r.st.FinishOnboarding(ctx, sh.ID, name, owner, lang); err != nil {
		r.t.Fatal(err)
	}
	return sh
}

func (r *rig) activeShop(phone string) int64 {
	r.t.Helper()
	shops, err := r.st.PhoneShops(context.Background(), phone)
	if err != nil || len(shops) == 0 {
		r.t.Fatalf("shops of %s: %v %v", phone, shops, err)
	}
	return shops[0].Shop.ID
}

func TestADashboardShopCopiesTheOwnedShopAndLeavesWhatsAppWhereItIs(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	const phone = "919800000071"
	a := r.ownerOf(phone, "Asha Stores", "en", "Asha")
	before := r.activeShop(phone)

	sh, err := r.a.AddShop(ctx, phone, a.ID, "  Balaji   Kirana ")
	if err != nil {
		t.Fatal(err)
	}
	if sh.Name != "Balaji Kirana" || sh.Lang != "en" || sh.OwnerName != "Asha" || !sh.Onboarded {
		t.Fatalf("the added shop: %+v", sh)
	}
	if sh.Billing.Status != billing.Trial {
		t.Fatalf("the added shop starts its trial like a shop set up on WhatsApp: %+v", sh.Billing)
	}
	if got := r.activeShop(phone); got != before {
		t.Fatalf("adding a shop on the dashboard moved WhatsApp from shop %d to %d", before, got)
	}
	sent := r.sender.messages()
	if len(sent) != 1 || !strings.HasPrefix(sent[0], phone+"|🏪 New shop *Balaji Kirana* added!") || !strings.Contains(sent[0], "dukaan badlo") {
		t.Fatalf("WhatsApp was told %q", sent)
	}

	// On WhatsApp the owner can now switch to it, and only then does WhatsApp move.
	shops, err := r.st.PhoneShops(ctx, phone)
	if err != nil || len(shops) != 2 {
		t.Fatalf("shops: %v %v", shops, err)
	}
	if _, _, err := r.a.ShopCommand(ctx, phone, "dukaan badlo", -1, shops); err != nil {
		t.Fatal(err)
	}
	if got := r.activeShop(phone); got != sh.ID {
		t.Fatalf("after dukaan badlo WhatsApp is in shop %d, want the added %d", got, sh.ID)
	}
}

func TestTheShopNoticeSpeaksTheShopsLanguageAndItsCommandIsUnderstood(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	for _, c := range []struct{ phone, lang, want string }{
		{"919800000072", "hi", "🏪 नई दुकान *Gupta General* जुड़ गई!\nदुकान बदलने के लिए बोलिए: \"दुकान बदलो\"।"},
		{"919800000073", "kn", "🏪 ಹೊಸ ಅಂಗಡಿ *Gupta General* ಸೇರಿಸಲಾಗಿದೆ!"},
		{"919800000074", "ta", "🏪 புதிய கடை *Gupta General* சேர்க்கப்பட்டது!"},
	} {
		a := r.ownerOf(c.phone, "Asha Stores", c.lang, "Asha")
		if _, err := r.a.AddShop(ctx, c.phone, a.ID, "Gupta General"); err != nil {
			t.Fatal(err)
		}
		sent := r.sender.messages()
		if last := sent[len(sent)-1]; !strings.HasPrefix(last, c.phone+"|"+c.want) {
			t.Errorf("%s: told %q, want it to start %q", c.lang, last, c.want)
		}
	}
	shops := []nlu.Candidate{{ID: 1, Name: "Asha Stores"}, {ID: 2, Name: "Gupta General"}}
	for _, said := range []string{"दुकान बदलो", "dukaan badlo"} {
		if cmd := nlu.ReadShopCommand(said, shops, nil); cmd.Kind != nlu.SwitchShop {
			t.Errorf("%q, the line the notice tells the owner to say, reads as %+v", said, cmd)
		}
	}
}

func TestADashboardShopCopiesTheOpenShopWhenTheNumberOwnsIt(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	const phone = "919800000075"
	r.ownerOf(phone, "Asha Stores", "en", "Asha")
	b := r.ownerOf(phone, "Sharma Traders", "ta", "Sharma ji")
	sh, err := r.a.AddShop(ctx, phone, b.ID, "Third Shop")
	if err != nil {
		t.Fatal(err)
	}
	if sh.Lang != "ta" || sh.OwnerName != "Sharma ji" {
		t.Fatalf("copied from the wrong shop: %+v", sh)
	}
}

func TestAHelperMayAddAShopOfTheirOwnFromTheDashboard(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	other := r.ownerOf("919800000076", "Mehta Kirana", "en", "Mehta")
	owner, err := r.st.Owner(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	code, err := r.st.NewJoinCode(ctx, other.ID, &owner.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	const helper = "919800000077"
	if _, _, err := r.st.Join(ctx, helper, code); err != nil {
		t.Fatal(err)
	}
	sh, err := r.a.AddShop(ctx, helper, other.ID, "Ravi Stores")
	if err != nil {
		t.Fatal(err)
	}
	if sh.Lang != "en" || sh.OwnerName != "" {
		t.Fatalf("a helper's own shop takes the open shop's language and no one's name: %+v", sh)
	}
	shops, err := r.st.PhoneShops(ctx, helper)
	if err != nil || len(shops) != 2 || shops[0].Shop.ID != other.ID {
		t.Fatalf("the helper's shops, WhatsApp still in the shop they help: %+v %v", shops, err)
	}
	for _, m := range shops {
		if m.Shop.ID == sh.ID && !m.Member.IsOwner() {
			t.Fatalf("the helper does not own the shop they added: %+v", m.Member)
		}
	}
}

func TestAShopAddedOnTheDashboardKeepsTheOwnersLinkedWhatsApp(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	const phone, chat = "919800000078", "919800000079"
	a := r.ownerOf(phone, "Asha Stores", "en", "Asha")
	owner, err := r.st.Owner(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.LinkWhatsApp(ctx, a.ID, owner.ID, chat); err != nil {
		t.Fatal(err)
	}
	sh, err := r.a.AddShop(ctx, phone, a.ID, "Balaji Kirana")
	if err != nil {
		t.Fatal(err)
	}
	newOwner, err := r.st.Owner(ctx, sh.ID)
	if err != nil || newOwner.Phone != phone || newOwner.WAPhone != chat {
		t.Fatalf("the new shop's owner: %+v %v", newOwner, err)
	}
	if got := r.activeShop(chat); got != a.ID {
		t.Fatalf("the linked WhatsApp moved to shop %d", got)
	}
	sent := r.sender.messages()
	if len(sent) != 1 || !strings.HasPrefix(sent[0], chat+"|") {
		t.Fatalf("the notice should go to the WhatsApp the owner chats from: %q", sent)
	}
}

func TestADashboardShopIsRefusedPastFiveOrWithATakenName(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	ctx := context.Background()
	const phone = "919800000080"
	a := r.ownerOf(phone, "Asha Stores", "hi", "Asha")
	if _, err := r.a.AddShop(ctx, phone, a.ID, " asha  STORES"); !errors.Is(err, ErrShopNameTaken) {
		t.Fatalf("a name the number already has: %v", err)
	}
	if _, err := r.a.AddShop(ctx, phone, a.ID, ""); !errors.Is(err, ErrShopNameEmpty) {
		t.Fatalf("no name: %v", err)
	}
	for i := 2; i <= MaxShops; i++ {
		if _, err := r.a.AddShop(ctx, phone, a.ID, "Shop "+string(rune('A'+i))); err != nil {
			t.Fatalf("shop %d: %v", i, err)
		}
	}
	sent := len(r.sender.messages())
	if _, err := r.a.AddShop(ctx, phone, a.ID, "One Too Many"); !errors.Is(err, store.ErrTooManyShops) {
		t.Fatalf("a sixth shop: %v", err)
	}
	shops, err := r.st.PhoneShops(ctx, phone)
	if err != nil || len(shops) != MaxShops {
		t.Fatalf("the number has %d shops, want %d: %v", len(shops), MaxShops, err)
	}
	if len(r.sender.messages()) != sent {
		t.Fatal("WhatsApp was told of a shop that was refused")
	}
}

func TestNoNoticeWhileKayasWhatsAppIsOff(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	const phone = "919800000081"
	a := r.ownerOf(phone, "Asha Stores", "hi", "Asha")
	if _, err := r.a.AddShop(ctx, phone, a.ID, "Balaji Kirana"); err != nil {
		t.Fatal(err)
	}
	if sent := r.sender.messages(); len(sent) != 0 {
		t.Fatalf("sent while WhatsApp is off: %q", sent)
	}
}
