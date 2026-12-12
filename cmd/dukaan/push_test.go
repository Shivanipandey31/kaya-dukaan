package main

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/dbtest"
	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/push"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

type phones struct {
	mu   sync.Mutex
	got  []push.Message
	sent chan struct{}
}

func (p *phones) Send(_ context.Context, m push.Message) error {
	p.mu.Lock()
	p.got = append(p.got, m)
	p.mu.Unlock()
	p.sent <- struct{}{}
	return nil
}

func TestPushIsOffWithoutFirebaseSettings(t *testing.T) {
	t.Setenv("FCM_CREDENTIALS_FILE", "")
	t.Setenv("FCM_PROJECT_ID", "")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	p := newPusher(context.Background(), nil, log)
	if p != nil {
		t.Fatal("push is on with no settings")
	}
	if summaryByPush(context.Background(), p, 1, &agent.Reply{}) {
		t.Fatal("the summary skipped WhatsApp with push off")
	}
	t.Setenv("FCM_CREDENTIALS_FILE", t.TempDir()+"/missing.json")
	if newPusher(context.Background(), nil, log) != nil {
		t.Fatal("push is on with a key file that is not there")
	}
}

func TestTheSummaryGoesToTheOwnersAppInsteadOfWhatsApp(t *testing.T) {
	ctx := context.Background()
	st := store.New(dbtest.New(t))
	if err := st.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	demo, err := st.DemoShop(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AttachPhone(ctx, demo.ID, "919800000001"); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	ag := &agent.Agent{Store: st, Fallback: nlu.Rules{}, Log: log}
	reply, err := ag.DailySummary(ctx, demo.ID, "scheduled")
	if err != nil {
		t.Fatal(err)
	}
	ph := &phones{sent: make(chan struct{}, 4)}
	p := push.New(ph, st, log)
	run, stop := context.WithCancel(ctx)
	defer stop()
	go p.Run(run)

	if summaryByPush(ctx, p, demo.ID, reply) {
		t.Fatal("sent by push with no phone signed in")
	}
	owner, err := st.Owner(ctx, demo.ID)
	if err != nil {
		t.Fatal(err)
	}
	sid, err := st.CreateSession(ctx, demo.ID, owner.ID, "h1", "app", "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SavePushToken(ctx, demo.ID, sid, "owner-phone", "android"); err != nil {
		t.Fatal(err)
	}
	if !summaryByPush(ctx, p, demo.ID, reply) {
		t.Fatal("the owner has the app, but the summary went to WhatsApp")
	}
	select {
	case <-ph.sent:
	case <-time.After(5 * time.Second):
		t.Fatal("no notification")
	}
	got := ph.got[0]
	want := "आज का हिसाब तैयार है। कुछ ग्राहकों का उधार 14 दिन से बाकी है।"
	if s := reply.Card.Data.(*store.DaySummary); len(s.Overdue) == 0 {
		want = "आज का हिसाब तैयार है। देखने के लिए खोलिए।"
	}
	if got.Token != "owner-phone" || got.Body != want || got.Data["screen"] != "home" {
		t.Fatalf("sent %+v, want body %q", got, want)
	}

	if err := st.EndSession(ctx, demo.ID, owner.ID, sid); err != nil {
		t.Fatal(err)
	}
	if summaryByPush(ctx, p, demo.ID, reply) {
		t.Fatal("a signed-out phone still takes the summary from WhatsApp")
	}
}
