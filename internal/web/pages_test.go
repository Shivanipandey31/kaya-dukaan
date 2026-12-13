package web

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestTheLandingPageIsAtTheRootAndTheDashboardAtApp(t *testing.T) {
	_, ts := newTestServer(t, nil)
	for path, want := range map[string]string{
		"/":           "The voice khata",
		"/app":        `id="shopSelect"`,
		"/login.html": `id="laterBtn"`,
	} {
		res, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusOK || !strings.Contains(string(body), want) {
			t.Errorf("%s: %d, want 200 with %q", path, res.StatusCode, want)
		}
	}
}

func TestTheDashboardNeedsASessionWhenLoginIsRequired(t *testing.T) {
	st := testStore(t)
	s, ts := newTestServer(t, nil)
	s.Store = st
	x := twoShops(t, st)
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(path string, cookie *http.Cookie) *http.Response {
		t.Helper()
		req, _ := http.NewRequest("GET", ts.URL+path, nil)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res, err := noFollow.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res
	}

	if res := get("/app", nil); res.StatusCode != http.StatusOK {
		t.Fatalf("open login, no session: %d, want the dashboard", res.StatusCode)
	}

	s.LoginRequired = true
	if res := get("/app", nil); res.StatusCode != http.StatusFound || res.Header.Get("Location") != "/login.html" {
		t.Fatalf("required login, no session: %d to %q, want a redirect to /login.html", res.StatusCode, res.Header.Get("Location"))
	}
	if res := get("/app", &http.Cookie{Name: userCookie, Value: "not-a-session"}); res.StatusCode != http.StatusFound {
		t.Fatalf("required login, unknown cookie: %d, want a redirect", res.StatusCode)
	}
	if res := get("/app.html", nil); res.StatusCode != http.StatusMovedPermanently || res.Header.Get("Location") != "/app" {
		t.Fatalf("/app.html: %d to %q, want it sent to /app", res.StatusCode, res.Header.Get("Location"))
	}
	cookie := &http.Cookie{Name: userCookie, Value: signIn(t, st, x.a.ID, x.aOwner.ID, "web")}
	if res := get("/app", cookie); res.StatusCode != http.StatusOK || res.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("required login, signed in: %d %q, want the dashboard, not cached", res.StatusCode, res.Header.Get("Cache-Control"))
	}
}
