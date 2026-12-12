package main

import (
	"context"
	"testing"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/wa"
)

const stranger = "919855550056"

func (h *hub) count(table string) int {
	h.t.Helper()
	var n int
	if err := h.pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n
}

func TestASignUpCodeMakesTheShopAndStartsSetup(t *testing.T) {
	h := newHub(t)
	st, err := h.ag.StartSignup("98111 10001", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if st.Phone != ownerA {
		t.Fatalf("the code is for %s, want %s", st.Phone, ownerA)
	}
	if n := h.shops(); n != 0 {
		t.Fatalf("%d shops before the code was sent", n)
	}
	h.expect(ownerA, "KAYA "+st.Code, "नंबर वेरिफ़ाई हो गया", "मैं काया हूँ")
	shop, m := h.whoIs(ownerA)
	if shop == nil || !m.IsOwner() || shop.Onboarded {
		t.Fatalf("after the code: %+v as %+v, want a new shop being set up", shop, m)
	}
	if got := h.ag.SignupStatus(st.Token, time.Now()); got.Status != "verified" || got.ShopID != shop.ID || !got.New {
		t.Fatalf("status: %+v", got)
	}
	h.expect(ownerA, "Shree Ganesh Kirana", "Shree Ganesh Kirana")
	h.expect(ownerA, "Sharma ji", "Sharma ji")
	if shop, _ := h.whoIs(ownerA); !shop.Onboarded || shop.Name != "Shree Ganesh Kirana" {
		t.Fatalf("setup after signing up: %+v", shop)
	}
	h.send(ownerA, "KAYA "+st.Code)
	if n := h.shops(); n != 1 {
		t.Fatalf("the used code made another shop: %d shops", n)
	}
}

func TestASignUpCodeOnlyWorksFromItsOwnNumber(t *testing.T) {
	h := newHub(t)
	st, err := h.ag.StartSignup(ownerA, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	h.expect(stranger, "KAYA "+st.Code, "काया ऐप से साइन अप कीजिए")
	if n := h.shops(); n != 0 {
		t.Fatalf("a code sent from another number made %d shops", n)
	}
	if got := h.ag.SignupStatus(st.Token, time.Now()); got.Status != "waiting" {
		t.Fatalf("status after the wrong number: %+v", got)
	}
	h.expect(ownerA, "KAYA "+st.Code, "नंबर वेरिफ़ाई हो गया")
}

func TestAWrongSignUpCodeIsRefusedUntilTriesRunOut(t *testing.T) {
	h := newHub(t)
	st, err := h.ag.StartSignup(ownerA, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	wrong := "000000"
	if st.Code == wrong {
		wrong = "111111"
	}
	for range 5 {
		h.expect(ownerA, "KAYA "+wrong, "ऐप वाला कोड ही भेजिए")
	}
	h.expect(ownerA, "KAYA "+st.Code, "थोड़ी देर बाद")
	if n := h.shops(); n != 0 {
		t.Fatalf("%d shops after only wrong codes", n)
	}
}

func TestAnOwnerSignsInWithTheirShop(t *testing.T) {
	h := newHub(t)
	shopA := h.openShop(ownerA, "Shree Ganesh Kirana")
	st, err := h.ag.StartSignup(ownerA, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	h.expect(ownerA, "KAYA "+st.Code, "लॉगिन हो गए")
	if got := h.ag.SignupStatus(st.Token, time.Now()); got.Status != "verified" || got.ShopID != shopA || got.New {
		t.Fatalf("status: %+v", got)
	}
	if n := h.count("shops"); n != 1 {
		t.Fatalf("signing in made %d shops", n)
	}
	h.expect(ownerA, "Ramesh ne 200 udhaar liya", "₹200")
}

func TestAStrangerIsToldWhereToSignUpAndNothingIsSaved(t *testing.T) {
	h := newHub(t)
	h.ag.SignupURL = "https://kaya.example/app"
	h.expect(stranger, "Ramesh ne 200 udhaar liya", "काया ऐप से साइन अप कीजिए", "https://kaya.example/app")
	if got := h.send(stranger, "hello?"); got != "" {
		t.Fatalf("the second message the same day got %q", got)
	}
	out, err := handleWhatsApp(context.Background(), h.srv, h.ag, h.st, "", wa.Incoming{Phone: "919866660078", Audio: []byte("OggS"), AudioMime: "audio/ogg"})
	if err != nil || out == nil || out.Text == "" {
		t.Fatalf("a stranger's voice note: %+v, %v", out, err)
	}
	for _, table := range []string{"shops", "shop_members", "messages", "audio", "entries", "pending"} {
		if n := h.count(table); n != 0 {
			t.Fatalf("%d rows in %s after strangers wrote", n, table)
		}
	}
}

func TestTheOwnerPhoneStillOpensTheDemoShop(t *testing.T) {
	h := newHub(t)
	if err := h.st.SeedDemo(context.Background()); err != nil {
		t.Fatal(err)
	}
	demo, err := h.st.DemoShop(context.Background())
	if err != nil || demo == nil {
		t.Fatal(err)
	}
	out, err := handleWhatsApp(context.Background(), h.srv, h.ag, h.st, ownerB, wa.Incoming{Phone: ownerB, Text: "Ramesh ka kitna baaki hai?"})
	if err != nil || out == nil {
		t.Fatalf("the owner phone: %+v, %v", out, err)
	}
	if shop, _ := h.whoIs(ownerB); shop == nil || shop.ID != demo.ID {
		t.Fatalf("the owner phone finds %+v, want the demo shop", shop)
	}
}
