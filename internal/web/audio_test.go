package web

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dhananjay6561/kaya-dukaan/internal/db"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// testStore gives the test its own Postgres database under KD_TEST_DB.
func testStore(t *testing.T) *store.Store {
	t.Helper()
	admin := os.Getenv("KD_TEST_DB")
	if admin == "" {
		t.Skip("set KD_TEST_DB to run web tests against Postgres")
	}
	ctx := context.Background()
	adminPool, err := pgxpool.New(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("kd_test_%d", rand.Int63())
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, strings.Replace(admin, "/postgres?", "/"+name+"?", 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = adminPool.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		adminPool.Close()
	})
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return store.New(pool)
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
