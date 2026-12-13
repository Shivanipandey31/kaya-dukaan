package agent

import (
	"context"
	"errors"
	"testing"
	"time"
)

func (r *rig) verify(phone, code string) (*SignIn, error) {
	r.t.Helper()
	return r.a.VerifyOTP(context.Background(), phone, code, time.Now(), func(SignIn) error { return nil })
}

func TestANewNumberGetsAShopAndAKnownOneSignsIn(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	o := mustOTP(t, r.a, "98000 00031", "en", time.Now())
	var saw SignIn
	in, err := r.a.VerifyOTP(ctx, "919800000031", o.Code, time.Now(), func(s SignIn) error { saw = s; return nil })
	if err != nil || !in.New || in.Role != "owner" || saw != *in {
		t.Fatalf("a new number: %+v (session saw %+v), %v", in, saw, err)
	}
	shop, m, err := r.st.MemberByPhone(ctx, "919800000031")
	if err != nil || shop == nil || shop.ID != in.ShopID || m.ID != in.MemberID || shop.Lang != "en" || shop.Onboarded {
		t.Fatalf("the new shop: %+v as %+v, %v", shop, m, err)
	}
	if _, err := r.verify("919800000031", o.Code); !errors.Is(err, ErrOTPNone) {
		t.Fatalf("the code used twice: %v", err)
	}

	o = mustOTP(t, r.a, "919800000031", "hi", time.Now().Add(otpEvery))
	again, err := r.a.VerifyOTP(ctx, "919800000031", o.Code, time.Now().Add(otpEvery), func(SignIn) error { return nil })
	if err != nil || again.New || again.ShopID != in.ShopID || again.MemberID != in.MemberID {
		t.Fatalf("signing in again: %+v, %v", again, err)
	}
	if shop, _ := r.st.Shop(ctx, in.ShopID); shop.Lang != "en" {
		t.Fatalf("signing in again in Hindi changed the shop's language to %q", shop.Lang)
	}
	if n := len(r.shopsNow()); n != 2 {
		t.Fatalf("%d shops, want the demo and the new one", n)
	}
}

func (r *rig) shopsNow() []int64 {
	r.t.Helper()
	list, err := r.st.Shops(context.Background())
	if err != nil {
		r.t.Fatal(err)
	}
	var ids []int64
	for _, s := range list {
		ids = append(ids, s.ID)
	}
	return ids
}

func TestAHelperSignsInAsTheHelper(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	shop, err := r.st.CreateShop(ctx, "919800000032")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := r.st.Owner(ctx, shop.ID)
	if err != nil {
		t.Fatal(err)
	}
	code, err := r.st.NewJoinCode(ctx, shop.ID, &owner.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, helper, err := r.st.Join(ctx, "919800000033", code)
	if err != nil {
		t.Fatal(err)
	}
	o := mustOTP(t, r.a, "919800000033", "hi", time.Now())
	in, err := r.verify("919800000033", o.Code)
	if err != nil || in.New || in.ShopID != shop.ID || in.MemberID != helper.ID || in.Role != "helper" {
		t.Fatalf("the helper: %+v, %v", in, err)
	}
}

func TestACodeWorksAgainAfterMakingTheShopFailed(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if _, err := r.pool.Exec(ctx, `
CREATE FUNCTION refuse_lang() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'lang refused'; END $$;
CREATE TRIGGER refuse_lang BEFORE UPDATE OF lang ON shops FOR EACH ROW EXECUTE FUNCTION refuse_lang()`); err != nil {
		t.Fatal(err)
	}
	o := mustOTP(t, r.a, "9800000034", "en", time.Now())
	if _, err := r.verify(o.Phone, o.Code); err == nil {
		t.Fatal("the shop's language was refused, yet the sign-in went through")
	}
	if _, err := r.pool.Exec(ctx, `DROP TRIGGER refuse_lang ON shops`); err != nil {
		t.Fatal(err)
	}
	in, err := r.verify(o.Phone, o.Code)
	if err != nil || !in.New || in.Role != "owner" {
		t.Fatalf("the code sent again: %+v, %v", in, err)
	}
	if s, err := r.st.Shop(ctx, in.ShopID); err != nil || s.Lang != "en" {
		t.Fatalf("the shop is in %q (err %v)", s.Lang, err)
	}
}

func TestACodeWorksAgainWhenTheSessionWasNotSaved(t *testing.T) {
	r := newRig(t)
	o := mustOTP(t, r.a, "919800000035", "hi", time.Now())
	broke := errors.New("session not saved")
	if _, err := r.a.VerifyOTP(context.Background(), o.Phone, o.Code, time.Now(), func(SignIn) error { return broke }); !errors.Is(err, broke) {
		t.Fatalf("a session that failed: %v", err)
	}
	in, err := r.verify(o.Phone, o.Code)
	if err != nil || !in.New {
		t.Fatalf("the same code once the session saves: %+v, %v", in, err)
	}
}

func TestNoNewCodeWhileTheRightOneIsSigningIn(t *testing.T) {
	r := newRig(t)
	o := mustOTP(t, r.a, "919800000033", "hi", time.Now())
	later := time.Now().Add(2 * otpEvery)
	var during error
	in, err := r.a.VerifyOTP(context.Background(), "919800000033", o.Code, time.Now(), func(SignIn) error {
		_, during = r.a.StartOTP("919800000033", "hi", later)
		return nil
	})
	if err != nil || in == nil {
		t.Fatalf("sign-in: %+v, %v", in, err)
	}
	if !errors.Is(during, ErrOTPWait) {
		t.Fatalf("a new code while signing in: %v, want ErrOTPWait", during)
	}
	if _, err := r.a.StartOTP("919800000033", "hi", later); err != nil {
		t.Fatalf("a new code after signing in: %v", err)
	}
}
