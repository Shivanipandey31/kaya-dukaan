package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/dbtest"
	"github.com/dhananjay6561/kaya-dukaan/internal/groq"
	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

const offLine = "सर्विस अभी बंद है। दोबारा चालू करने के लिए एडमिन से संपर्क करें।"

// suspendedShopServer serves a database with one suspended shop, and counts calls to Groq.
func suspendedShopServer(t *testing.T) (ts *httptest.Server, pool *pgxpool.Pool, shopID int64, groqCalls *atomic.Int32) {
	t.Helper()
	pool = dbtest.New(t)
	ctx := context.Background()
	groqCalls = &atomic.Int32{}
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		groqCalls.Add(1)
		http.Error(w, "should not be called", http.StatusInternalServerError)
	}))
	t.Cleanup(fake.Close)
	old := groq.BaseURL
	groq.BaseURL = fake.URL
	t.Cleanup(func() { groq.BaseURL = old })

	st := store.New(pool)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	g := groq.New("test-key", "whisper-large-v3-turbo", "test-model")
	ag := &agent.Agent{Store: st, Fallback: nlu.Rules{}, Parser: nlu.LLM{Client: g}, Translate: g, Log: log}
	s := &Server{Store: st, Agent: ag, Groq: g, Log: log}
	ts = httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	shop, err := st.CreateShop(ctx, "web-billing-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.FinishOnboarding(ctx, shop.ID, "Naya Kirana", "hi"); err != nil {
		t.Fatal(err)
	}
	if err := st.MakeSuspended(ctx, shop.ID); err != nil {
		t.Fatal(err)
	}
	return ts, pool, shop.ID, groqCalls
}

func replyText(t *testing.T, res *http.Response) string {
	t.Helper()
	defer res.Body.Close()
	var body struct {
		Reply struct {
			Text string `json:"text"`
		} `json:"reply"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	return body.Reply.Text
}

func TestASuspendedShopsWebVoiceNoteCostsNothing(t *testing.T) {
	ts, pool, shopID, groqCalls := suspendedShopServer(t)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("audio", "note.webm")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("fake webm voice note")); err != nil {
		t.Fatal(err)
	}
	if err := mw.WriteField("lang", "hi-IN"); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	res, err := http.Post(fmt.Sprintf("%s/api/shops/%d/voice", ts.URL, shopID), mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	if got := replyText(t, res); got != offLine {
		t.Fatalf("reply %q, want only the off line", got)
	}
	if n := groqCalls.Load(); n != 0 {
		t.Fatalf("groq was called %d times for a suspended shop", n)
	}
	var audio int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM audio`).Scan(&audio); err != nil {
		t.Fatal(err)
	}
	if audio != 0 {
		t.Fatalf("%d voice notes were saved for a suspended shop", audio)
	}
	var kept string
	if err := pool.QueryRow(context.Background(), `SELECT text FROM messages WHERE shop_id = $1 AND role = 'kaya'`, shopID).Scan(&kept); err != nil || kept != offLine {
		t.Fatalf("chat kept %q (%v), want the off line", kept, err)
	}
}

func TestASuspendedShopsSummaryButtonSaysTheOffLine(t *testing.T) {
	ts, _, shopID, groqCalls := suspendedShopServer(t)
	res, err := http.Post(fmt.Sprintf("%s/api/shops/%d/summary", ts.URL, shopID), "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := replyText(t, res); got != offLine {
		t.Fatalf("summary reply %q, want the off line", got)
	}
	if n := groqCalls.Load(); n != 0 {
		t.Fatalf("groq was called %d times", n)
	}
}
