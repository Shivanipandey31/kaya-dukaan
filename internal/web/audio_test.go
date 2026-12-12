package web

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/dbtest"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// testStore gives the test its own Postgres database under KD_TEST_DB.
func testStore(t *testing.T) *store.Store {
	t.Helper()
	return store.New(dbtest.New(t))
}

func TestAudioIsServedOnlyUnderItsOwnShop(t *testing.T) {
	st := testStore(t)
	s, ts := newTestServer(t, nil)
	s.Store = st
	ctx := context.Background()
	a, err := st.CreateShop(ctx, "919800000021")
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.CreateShop(ctx, "919800000022")
	if err != nil {
		t.Fatal(err)
	}
	audio, err := st.SaveAudio(ctx, a.ID, "audio/ogg; codecs=opus", []byte("shop a voice"))
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) (int, string, string) {
		t.Helper()
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header.Get("Content-Type"), string(body)
	}

	code, ct, body := get(fmt.Sprintf("/api/shops/%d/audio/%d", a.ID, audio))
	if code != http.StatusOK || ct != "audio/ogg" || body != "shop a voice" {
		t.Fatalf("own shop: %d %q %q", code, ct, body)
	}
	for _, path := range []string{
		fmt.Sprintf("/api/shops/%d/audio/%d", b.ID, audio),
		fmt.Sprintf("/api/shops/%d/audio/%d", a.ID, audio+1),
		fmt.Sprintf("/api/shops/%d/audio/x", a.ID),
		fmt.Sprintf("/api/audio/%d", audio),
	} {
		if code, _, body := get(path); code != http.StatusNotFound || strings.Contains(body, "shop a voice") {
			t.Fatalf("%s: %d %q, want 404", path, code, body)
		}
	}
}
