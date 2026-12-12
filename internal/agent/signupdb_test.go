package agent

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestASignUpCodeWorksAgainAfterMakingTheShopFailed(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if _, err := r.pool.Exec(ctx, `
CREATE FUNCTION refuse_lang() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'lang refused'; END $$;
CREATE TRIGGER refuse_lang BEFORE UPDATE OF lang ON shops FOR EACH ROW EXECUTE FUNCTION refuse_lang()`); err != nil {
		t.Fatal(err)
	}
	st, err := r.a.StartSignupIn("9812345670", "en", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.a.VerifySignup(ctx, st.Phone, "KAYA "+st.Code, nil, nil); err == nil {
		t.Fatal("the shop's language was refused, yet the sign-up went through")
	}
	if _, err := r.pool.Exec(ctx, `DROP TRIGGER refuse_lang ON shops`); err != nil {
		t.Fatal(err)
	}
	shop, member, err := r.st.MemberByPhone(ctx, st.Phone)
	if err != nil || shop == nil {
		t.Fatalf("no shop for the number: %v", err)
	}
	rep, handled, err := r.a.VerifySignup(ctx, st.Phone, "KAYA "+st.Code, shop, member)
	if err != nil || !handled || rep == nil {
		t.Fatalf("the code sent again got %+v, %v, %v", rep, handled, err)
	}
	if rep.Card == nil || rep.Card.Type != "welcome" || rep.Lang != "en" {
		t.Fatalf("the code sent again did not start setup in English: %+v", rep)
	}
	if got := r.a.SignupStatus(st.Token, time.Now()); got.Status != "verified" || got.ShopID != shop.ID || !got.New {
		t.Fatalf("the app sees %+v", got)
	}
	if s, err := r.st.Shop(ctx, shop.ID); err != nil || s.Lang != "en" {
		t.Fatalf("the shop is in %q (err %v)", s.Lang, err)
	}
	if msgs, err := r.st.Messages(ctx, shop.ID, 5); err != nil || len(msgs) != 1 {
		t.Fatalf("the welcome is not in the shop's chat: %d (err %v)", len(msgs), err)
	}
}

func TestAShopMadeByEmailIsWelcomedLikeOneFromWhatsApp(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	for _, lang := range []string{"hi", "en"} {
		shop, err := r.st.CreateShop(ctx, "web-email-"+lang)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.a.WelcomeByEmail(ctx, shop.ID, lang); err != nil {
			t.Fatal(err)
		}
		msgs, err := r.st.Messages(ctx, shop.ID, 5)
		if err != nil || len(msgs) != 1 {
			t.Fatalf("%s: the welcome is not in the chat: %d (err %v)", lang, len(msgs), err)
		}
		m := msgs[0]
		for _, want := range []string{"✅\n", "🙏", "⏱️", "\n①"} {
			if !strings.Contains(m.Text, want) {
				t.Errorf("%s: the shown welcome has no %q: %q", lang, want, m.Text)
			}
		}
		if strings.Contains(m.Speak, "\n") {
			t.Errorf("%s: the spoken welcome keeps line breaks: %q", lang, m.Speak)
		}
		checkSpeakable(t, &Reply{Text: m.Text, Speak: m.Speak})
	}
}
