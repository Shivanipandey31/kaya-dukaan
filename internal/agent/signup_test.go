package agent

import (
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
		"14155550100":      "14155550100",
		"12345":            "",
		"5812345678":       "",
		"91581234567":      "",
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

func TestSignupCode(t *testing.T) {
	for in, want := range map[string]string{
		"KAYA 482913":   "482913",
		"kaya: 482 913": "482913",
		"Kaaya 482913":  "482913",
		"kayaa-482913":  "482913",
		"काया ४८२९१३":   "482913",
		"482913":        "482913",
		"KAYA 48291":    "",
		"KAYA":          "",
		"Ramesh ne 200": "",
		"KAYA 4829131":  "",
	} {
		if got, _ := signupCode(in); got != want {
			t.Errorf("signupCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSignupCodeNamed(t *testing.T) {
	for in, want := range map[string]bool{"KAYA 482913": true, "काया ४८२९१३": true, "482913": false, "code 482913": false} {
		if _, named := signupCode(in); named != want {
			t.Errorf("signupCode(%q) named %v, want %v", in, named, want)
		}
	}
}

func TestStartSignup(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	if _, err := a.StartSignup("12345", now); err != ErrBadPhone {
		t.Fatalf("a short number: %v", err)
	}
	first, err := a.StartSignup("9812345678", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Code) != 6 || first.Phone != "919812345678" || first.Token == "" || !first.Expires.Equal(now.Add(signupFor)) {
		t.Fatalf("start: %+v", first)
	}
	if st := a.SignupStatus(first.Token, now); st.Status != "waiting" {
		t.Fatalf("a new sign-up is %+v", st)
	}
	second, err := a.StartSignup("+91 98123 45678", now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if st := a.SignupStatus(first.Token, now.Add(time.Minute)); st.Status != "expired" {
		t.Fatalf("a replaced sign-up is %+v", st)
	}
	if _, err := a.StartSignup("9812345678", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := a.StartSignup("9812345678", now.Add(3*time.Minute)); err != ErrTooManyCodes {
		t.Fatalf("a fourth code within the hour: %v", err)
	}
	if _, err := a.StartSignup("9812345678", now.Add(61*time.Minute)); err != nil {
		t.Fatalf("a code an hour later: %v", err)
	}
	if st := a.SignupStatus(second.Token, now.Add(time.Minute+signupFor+time.Second)); st.Status != "expired" {
		t.Fatalf("a sign-up past ten minutes is %+v", st)
	}
	if st := a.SignupStatus("made-up", now); st.Status != "expired" {
		t.Fatalf("an unknown token is %+v", st)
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
}
