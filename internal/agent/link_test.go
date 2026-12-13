package agent

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestFindLinkCode(t *testing.T) {
	for in, want := range map[string]string{
		"नमस्ते काया 🙏 मेरा लिंक कोड: KAYA-7Q4M2X": "7Q4M2X",
		"Hi Kaya 🙏 My link code: KAYA-7Q4M2X":      "7Q4M2X",
		"kaya-7q4m2x":                              "7Q4M2X",
		"Kaya 7Q4M2X please":                       "7Q4M2X",
		"code:KAYA – 7Q4M2X।":                      "7Q4M2X",
		"ನನ್ನ ಕೋಡ್ KAYA-7Q4M2X":                    "7Q4M2X",
		"Kaya bataao":                              "",
		"Kaya 1000rs udhaar":                       "",
		"kaya: aaj ka hisaab":                      "",
		"KAYA 482913":                              "",
		"Kaya-Dukaan":                              "",
	} {
		if got := findLinkCode(in); got != want {
			t.Errorf("findLinkCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestALinkCodeIsTheSameInEveryLanguage(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	shape := regexp.MustCompile(`^KAYA-[` + linkLetters + `]{6}$`)
	for i, lang := range []string{"hi", "en", "kn", "ta"} {
		c, err := a.NewLinkCode(int64(i+1), 1, lang, now)
		if err != nil {
			t.Fatal(err)
		}
		if !shape.MatchString(c.Code) || !mixed(strings.TrimPrefix(c.Code, "KAYA-")) {
			t.Fatalf("%s: code %q", lang, c.Code)
		}
		if !strings.HasPrefix(c.Text, Greeting(lang)) || !strings.HasSuffix(c.Text, c.Code) || findLinkCode(c.Text) != strings.TrimPrefix(c.Code, "KAYA-") {
			t.Fatalf("%s: line %q", lang, c.Text)
		}
		if !c.Expires.Equal(now.Add(linkFor)) {
			t.Fatalf("%s: expires %v", lang, c.Expires)
		}
	}
}

func TestAShopHasOneLiveLinkCodeAndTenAnHour(t *testing.T) {
	a := &Agent{}
	now := time.Now()
	first, err := a.NewLinkCode(7, 1, "hi", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.NewLinkCode(7, 1, "hi", now); err != nil {
		t.Fatal(err)
	}
	if c := a.links.claimLink(strings.TrimPrefix(first.Code, "KAYA-"), now); c != nil {
		t.Fatal("a replaced code still works")
	}
	for i := 2; i < linksPerHr; i++ {
		if _, err := a.NewLinkCode(7, 1, "hi", now); err != nil {
			t.Fatal(err)
		}
	}
	var limit *LimitError
	if _, err := a.NewLinkCode(7, 1, "hi", now); !errors.As(err, &limit) || !errors.Is(err, ErrLinkBusy) {
		t.Fatalf("code %d in an hour: %v", linksPerHr+1, err)
	}
	other, err := a.NewLinkCode(8, 1, "hi", now)
	if err != nil {
		t.Fatalf("another shop: %v", err)
	}
	if strings.Contains(string(a.links.byShop[8].hash), strings.TrimPrefix(other.Code, "KAYA-")) {
		t.Fatal("the code is kept as it is")
	}
	if _, err := a.NewLinkCode(7, 1, "hi", now.Add(time.Hour)); err != nil {
		t.Fatalf("an hour later: %v", err)
	}
}
