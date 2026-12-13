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
		"/login.html": `id="openShop"`,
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
	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	for _, link := range []string{`href="/app"`, "<title>Kaya Dukaan</title>"} {
		if !strings.Contains(string(body), link) {
			t.Errorf("the landing page is missing %s", link)
		}
	}
}
