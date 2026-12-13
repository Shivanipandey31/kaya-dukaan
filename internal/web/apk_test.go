package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestTheAppIsOfferedForDownloadOnlyWhenSet(t *testing.T) {
	get := func(s *Server) *http.Response {
		t.Helper()
		ts := httptest.NewServer(s.Routes())
		t.Cleanup(ts.Close)
		res, err := http.Get(ts.URL + "/kaya.apk")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { res.Body.Close() })
		return res
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	if res := get(&Server{Log: log}); res.StatusCode != http.StatusNotFound {
		t.Fatalf("no APK_FILE: status %d, want 404", res.StatusCode)
	}
	if res := get(&Server{Log: log, APKFile: filepath.Join(t.TempDir(), "missing.apk")}); res.StatusCode != http.StatusNotFound {
		t.Fatalf("missing file: status %d, want 404", res.StatusCode)
	}

	apk := filepath.Join(t.TempDir(), "app-debug.apk")
	if err := os.WriteFile(apk, []byte("PK fake apk"), 0o600); err != nil {
		t.Fatal(err)
	}
	res := get(&Server{Log: log, APKFile: apk})
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || string(body) != "PK fake apk" {
		t.Fatalf("status %d, body %q", res.StatusCode, body)
	}
	if ct := res.Header.Get("Content-Type"); ct != "application/vnd.android.package-archive" {
		t.Errorf("Content-Type %q", ct)
	}
	if cd := res.Header.Get("Content-Disposition"); cd != `attachment; filename="kaya-dukaan.apk"` {
		t.Errorf("Content-Disposition %q", cd)
	}
}
