package agent

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestSignupPhone(t *testing.T) {
	for in, want := range map[string]string{
		"9812345678":       "919812345678",
		"+91 98123 45678":  "919812345678",
		"098123-45678":     "919812345678",
		"919812345678":     "919812345678",
		"९८१२३४५६७८":       "919812345678",
		"14155550100":      "",
		"+1 415 555 0100":  "",
		"12345":            "",
		"5812345678":       "",
		"91581234567":      "",
		"915812345678":     "",
		"9181234567890":    "",
		"9812345678901234": "",
		"":                 "",
	} {
		got, ok := SignupPhone(in)
		if got != want || ok != (want != "") {
			t.Errorf("SignupPhone(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

func TestStrangerIsToldOnceADay(t *testing.T) {
	a := &Agent{SignupURL: "https://kaya.example/app"}
	now := time.Now()
	r := a.Stranger("919800000001", "Hi, how do I sign up for this?", now)
	if r == nil || !strings.Contains(r.Text, "sign up in the Kaya app") || !strings.Contains(r.Text, "https://kaya.example/app") {
		t.Fatalf("first message: %+v", r)
	}
	if r := a.Stranger("919800000001", "hello?", now.Add(time.Hour)); r != nil {
		t.Fatalf("second message the same day: %+v", r)
	}
	if r := a.Stranger("919800000002", "namaste", now.Add(time.Hour)); r == nil || !strings.Contains(r.Text, "साइन अप") || !strings.Contains(r.Text, "https://kaya.example/app") {
		t.Fatalf("another number: %+v", r)
	}
	if r := a.Stranger("919800000001", "hello", now.Add(strangerEvery)); r == nil {
		t.Fatal("a day later the number is told again")
	}
	if r := (&Agent{}).Stranger("919800000003", "namaste", now); r == nil || strings.Contains(r.Text, "https://") || strings.Contains(r.Speak, "🙏") {
		t.Fatalf("no link set: %+v", r)
	}
	b := &Agent{}
	for i := range signupMax {
		if r := b.Stranger(fmt.Sprintf("9%09d", i), "hi", now); r == nil {
			t.Fatalf("stranger %d got nothing", i+1)
		}
	}
	if r := b.Stranger("919800000009", "hi", now); r != nil {
		t.Fatalf("past the cap a stranger still got %+v", r)
	}
}

const otpPhone = "919800000011"

func mustOTP(t *testing.T, a *Agent, phone, lang string, now time.Time) *OTP {
	t.Helper()
	o, err := a.StartOTP(phone, lang, now)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestAnOTPIsSixDigitsInTheChosenLanguageWithNoLink(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	for i, lang := range []string{"hi", "en", "kn", "ta", "fr", ""} {
		o := mustOTP(t, a, fmt.Sprintf("98000000%02d", 20+i), lang, now)
		if len(o.Code) != 6 || strings.Trim(o.Code, "0123456789") != "" {
			t.Fatalf("%s: code %q", lang, o.Code)
		}
		if !strings.Contains(o.Text, "*"+o.Code+"*") || !strings.Contains(o.Text, "🔐") || strings.Count(o.Text, "\n") != 2 {
			t.Fatalf("%s: message %q", lang, o.Text)
		}
		if strings.Contains(o.Text, "http") || strings.Contains(o.Text, "wa.me") || strings.Contains(o.Text, "www") {
			t.Fatalf("%s: the code message carries a link: %q", lang, o.Text)
		}
		if !o.Expires.Equal(now.Add(otpFor)) || !o.ResendAt.Equal(now.Add(otpEvery)) {
			t.Fatalf("%s: expires %v resend %v", lang, o.Expires, o.ResendAt)
		}
	}
	want := map[string]string{"hi": "किसी को मत बताइए", "en": "Don't share it", "kn": "ಯಾರಿಗೂ ಹೇಳಬೇಡಿ", "ta": "யாரிடமும் சொல்லாதீர்கள்", "": "किसी को मत बताइए"}
	for lang, w := range want {
		// The sign-in code is called OTP in every language, so it never reads like the link code.
		if got := otpMessage("482913", lang); !strings.Contains(got, w) || !strings.Contains(got, "Kaya Dukaan OTP: *482913*") {
			t.Errorf("%q: %q, want it to contain %q", lang, got, w)
		}
	}
	if _, err := a.StartOTP("12345", "hi", now); !errors.Is(err, ErrBadPhone) {
		t.Fatalf("a bad number: %v", err)
	}
}

func TestOnlyAHashOfTheCodeIsKept(t *testing.T) {
	a := &Agent{}
	o := mustOTP(t, a, otpPhone, "hi", time.Now())
	c := a.su.numbers[otpPhone].code
	if bytes.Contains(c.hash, []byte(o.Code)) || strings.Contains(fmt.Sprintf("%+v", *c), o.Code) {
		t.Fatalf("the code is kept as it is: %+v", *c)
	}
	b := &Agent{}
	mustOTP(t, b, otpPhone, "hi", time.Now())
	if bytes.Equal(a.su.hash(otpPhone, o.Code), b.su.hash(otpPhone, o.Code)) {
		t.Fatal("two servers hash a code the same way")
	}
}

func TestANumberGetsOneCodeAMinuteAndFiveADay(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	mustOTP(t, a, otpPhone, "hi", now)
	var limit *LimitError
	if _, err := a.StartOTP("98000 00011", "hi", now.Add(30*time.Second)); !errors.As(err, &limit) || !errors.Is(err, ErrOTPWait) || limit.After != 30*time.Second {
		t.Fatalf("a second code within a minute: %v", err)
	}
	if _, err := a.StartOTP("919800000012", "hi", now.Add(30*time.Second)); err != nil {
		t.Fatalf("another number waits for nothing: %v", err)
	}
	for i := 1; i < otpPerDay; i++ {
		mustOTP(t, a, otpPhone, "hi", now.Add(time.Duration(i)*otpEvery))
	}
	at := now.Add(time.Hour)
	if _, err := a.StartOTP(otpPhone, "hi", at); !errors.As(err, &limit) || !errors.Is(err, ErrOTPDaily) || limit.After != otpDay-time.Hour {
		t.Fatalf("a sixth code the same day: %v", err)
	}
	mustOTP(t, a, otpPhone, "hi", now.Add(otpDay))
}

func TestAllNumbersTogetherGetACapAnHour(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	for i := range otpPerHour {
		mustOTP(t, a, fmt.Sprintf("9198%08d", i), "hi", now)
	}
	var limit *LimitError
	if _, err := a.StartOTP("919899999999", "hi", now.Add(time.Minute)); !errors.As(err, &limit) || !errors.Is(err, ErrBusy) || limit.After != 59*time.Minute {
		t.Fatalf("past the hourly cap: %v", err)
	}
	mustOTP(t, a, "919899999999", "hi", now.Add(time.Hour))
}

func TestTheNumbersTrackedAreCapped(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	mustOTP(t, a, otpPhone, "hi", now)
	for i := len(a.su.numbers); i < signupMax; i++ {
		a.su.numbers[fmt.Sprintf("9198%08d", 1000+i)] = &otpNumber{sent: []time.Time{now}}
	}
	if _, err := a.StartOTP("919899999999", "hi", now.Add(otpEvery)); !errors.Is(err, ErrBusy) {
		t.Fatalf("past the numbers cap: %v", err)
	}
	if _, err := a.StartOTP(otpPhone, "hi", now.Add(otpEvery)); err != nil {
		t.Fatalf("a number already tracked: %v", err)
	}
	if _, err := a.StartOTP("919899999999", "hi", now.Add(otpDay)); err != nil {
		t.Fatalf("a day later: %v", err)
	}
}

func TestAWrongCodeCountsAndFiveLockTheCode(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	o := mustOTP(t, a, otpPhone, "hi", now)
	wrong := "000000"
	if o.Code == wrong {
		wrong = "111111"
	}
	never := func(SignIn) error { t.Fatal("a wrong code signed in"); return nil }
	for left := otpTries - 1; left > 0; left-- {
		_, err := a.VerifyOTP(context.Background(), otpPhone, wrong, now, never)
		var w *WrongCodeError
		if !errors.As(err, &w) || !errors.Is(err, ErrOTPWrong) || w.Left != left {
			t.Fatalf("wrong code with %d left: %v", left, err)
		}
	}
	if _, err := a.VerifyOTP(context.Background(), otpPhone, wrong, now, never); !errors.Is(err, ErrOTPLocked) {
		t.Fatalf("the fifth wrong code: %v", err)
	}
	if _, err := a.VerifyOTP(context.Background(), otpPhone, o.Code, now, never); !errors.Is(err, ErrOTPNone) {
		t.Fatalf("the right code after the lock: %v", err)
	}
}

func TestAnExpiredOrMissingCodeIsRefused(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	never := func(SignIn) error { t.Fatal("signed in"); return nil }
	o := mustOTP(t, a, otpPhone, "hi", now)
	if _, err := a.VerifyOTP(context.Background(), otpPhone, o.Code, now.Add(otpFor), never); !errors.Is(err, ErrOTPNone) {
		t.Fatalf("after ten minutes: %v", err)
	}
	if _, err := a.VerifyOTP(context.Background(), "919800000099", o.Code, now, never); !errors.Is(err, ErrOTPNone) {
		t.Fatalf("a number that was sent nothing: %v", err)
	}
	first := mustOTP(t, a, otpPhone, "hi", now.Add(otpFor))
	second := mustOTP(t, a, otpPhone, "hi", now.Add(otpFor+otpEvery))
	if first.Code != second.Code {
		if _, err := a.VerifyOTP(context.Background(), otpPhone, first.Code, now.Add(otpFor+otpEvery), never); !errors.Is(err, ErrOTPWrong) {
			t.Fatalf("the code a newer one replaced: %v", err)
		}
	}
	for _, bad := range []string{"", "12345", "1234567", "12a456", "abcdef"} {
		if _, err := a.VerifyOTP(context.Background(), otpPhone, bad, now, never); !errors.Is(err, ErrBadCode) {
			t.Fatalf("%q: %v", bad, err)
		}
	}
	if _, err := a.VerifyOTP(context.Background(), "12345", "123456", now, never); !errors.Is(err, ErrBadPhone) {
		t.Fatalf("a bad number: %v", err)
	}
}

func TestOTPDigits(t *testing.T) {
	for in, want := range map[string]string{"482913": "482913", "482 913": "482913", "482-913": "482913", "४८२९१३": "482913", "48291": "", "4829134": "", "48291x": "", "": ""} {
		if got := otpDigits(in); got != want {
			t.Errorf("otpDigits(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestACodeThatCouldNotBeSentIsDropped(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	o := mustOTP(t, a, otpPhone, "hi", now)
	a.DropOTP(otpPhone)
	if _, err := a.VerifyOTP(context.Background(), otpPhone, o.Code, now, func(SignIn) error { return nil }); !errors.Is(err, ErrOTPNone) {
		t.Fatalf("a dropped code: %v", err)
	}
	if _, err := a.StartOTP(otpPhone, "hi", now.Add(time.Second)); !errors.Is(err, ErrOTPWait) {
		t.Fatalf("a dropped code still counts for the minute: %v", err)
	}
}

func TestGreetingIsInTheShopsLanguage(t *testing.T) {
	for lang, want := range map[string]string{"hi": "नमस्ते", "en": "Hi Kaya", "kn": "ನಮಸ್ಕಾರ", "ta": "வணக்கம்", "fr": "नमस्ते", "": "नमस्ते"} {
		if got := Greeting(lang); !strings.Contains(got, want) {
			t.Errorf("Greeting(%q) = %q", lang, got)
		}
	}
}

func TestStrangerIsAnsweredInTheLanguageItWrites(t *testing.T) {
	now := time.Now()
	for i, c := range []struct{ text, want, not string }{
		{"Hi", "Download the Kaya app here: https://kaya.example/kaya.apk", "साइन अप"},
		{"hello kaya", "only for registered shops", "साइन अप"},
		{"👋", "only for registered shops", "साइन अप"},
		{"namaste bhaiya", "काया ऐप यहाँ से डाउनलोड कीजिए: https://kaya.example/kaya.apk", "registered shops"},
		{"नमस्ते", "रजिस्टर्ड दुकानों", "registered shops"},
	} {
		a := &Agent{SignupURL: "https://kaya.example/kaya.apk"}
		r := a.Stranger(fmt.Sprintf("91980000%04d", i), c.text, now)
		if r == nil || !strings.Contains(r.Text, c.want) || strings.Contains(r.Text, c.not) {
			t.Errorf("%q: got %+v, want %q and not %q", c.text, r, c.want, c.not)
		}
	}
}
