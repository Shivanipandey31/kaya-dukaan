package agent

import (
	"testing"
	"time"
)

func TestTimeLeftIsSaidInTheRightUnit(t *testing.T) {
	cases := []struct {
		d      time.Duration
		days   int
		hi, en string
	}{
		{7 * 24 * time.Hour, 7, "7 दिन", "7 days"},
		{30 * time.Hour, 2, "2 दिन", "2 days"},
		{24 * time.Hour, 1, "1 दिन", "1 day"},
		{23*time.Hour + time.Minute, 1, "24 घंटे", "24 hours"},
		{time.Hour, 1, "1 घंटा", "1 hour"},
		{119 * time.Second, 1, "2 मिनट", "2 minutes"},
		{10 * time.Second, 1, "1 मिनट", "1 minute"},
		{0, 0, "1 मिनट", "1 minute"},
	}
	for _, c := range cases {
		l := timeLeft(c.d, c.days)
		if hi, _ := l.in("hi"); hi != c.hi {
			t.Errorf("%s: got %q want %q", c.d, hi, c.hi)
		}
		if en, _ := l.in("en"); en != c.en {
			t.Errorf("%s: got %q want %q", c.d, en, c.en)
		}
	}
	text, _ := lPlanDue.fill(timeLeft(90*time.Second, 1)).in("hi")
	if want := "आपका प्लान खत्म हो गया है, 2 मिनट में सर्विस रुक जाएगी।"; text != want {
		t.Errorf("got %q want %q", text, want)
	}
}
