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
	if err := st.FinishOnboarding(ctx, shop.ID, "Naya Kirana", "", "hi"); err != nil {
		t.Fatal(err)
	}
	if err := st.MakeSuspended(ctx, shop.ID); err != nil {
		t.Fatal(err)
	}
	return ts, pool, shop.ID, groqCalls
}

// reply reads a 200 answer's reply text and speech; both are empty when Kaya stays silent.
func reply(t *testing.T, res *http.Response) (text, speak string) {
	t.Helper()
	defer res.Body.Close()
	var body struct {
		Reply *struct {
			Text  string `json:"text"`
			Speak string `json:"speak"`
		} `json:"reply"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if body.Reply == nil {
		return "", ""
	}
	return body.Reply.Text, body.Reply.Speak
}

func postVoice(t *testing.T, url string) *http.Response {
	t.Helper()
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
	res, err := http.Post(url, mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestASuspendedShopsWebVoiceNoteCostsNothing(t *testing.T) {
	ts, pool, shopID, groqCalls := suspendedShopServer(t)
	url := fmt.Sprintf("%s/api/shops/%d/voice", ts.URL, shopID)
	if got, speak := reply(t, postVoice(t, url)); got != offLine || speak != "" {
		t.Fatalf("reply %q speaking %q, want only the off line and nothing to speak", got, speak)
	}
	for i := 0; i < 29; i++ {
		if got, _ := reply(t, postVoice(t, url)); got != "" {
			t.Fatalf("voice note %d got %q, want silence after the first off line", i+2, got)
		}
	}
	var owner, kaya int
	if err := pool.QueryRow(context.Background(), `
SELECT count(*) FILTER (WHERE role = 'owner' AND text = '🎙️'), count(*) FILTER (WHERE role = 'kaya')
FROM messages WHERE shop_id = $1`, shopID).Scan(&owner, &kaya); err != nil {
		t.Fatal(err)
	}
	if owner != 20 || kaya != 1 {
		t.Fatalf("chat kept %d voice notes and %d replies, want 20 within the rate limit and 1", owner, kaya)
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
}

func TestASuspendedShopsSummaryButtonSaysTheOffLine(t *testing.T) {
	ts, pool, shopID, groqCalls := suspendedShopServer(t)
	for i := 0; i < 2; i++ {
		res, err := http.Post(fmt.Sprintf("%s/api/shops/%d/summary", ts.URL, shopID), "application/json", nil)
		if err != nil {
			t.Fatal(err)
		}
		if got, speak := reply(t, res); got != offLine || speak != "" {
			t.Fatalf("summary reply %q speaking %q, want the off line and nothing to speak", got, speak)
		}
	}
	var scheduled, owner int
	if err := pool.QueryRow(context.Background(), `
SELECT count(*) FILTER (WHERE role = 'kaya' AND source = 'scheduled'), count(*) FILTER (WHERE role = 'owner')
FROM messages WHERE shop_id = $1`, shopID).Scan(&scheduled, &owner); err != nil {
		t.Fatal(err)
	}
	if scheduled != 2 || owner != 0 {
		t.Fatalf("chat kept %d summary off lines and %d owner messages, want 2 labelled as the summary and none", scheduled, owner)
	}
	if n := groqCalls.Load(); n != 0 {
		t.Fatalf("groq was called %d times", n)
	}
}
