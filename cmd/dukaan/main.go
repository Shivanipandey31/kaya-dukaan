package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/billing"
	"github.com/dhananjay6561/kaya-dukaan/internal/db"
	"github.com/dhananjay6561/kaya-dukaan/internal/groq"
	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
	"github.com/dhananjay6561/kaya-dukaan/internal/voice"
	"github.com/dhananjay6561/kaya-dukaan/internal/wa"
	"github.com/dhananjay6561/kaya-dukaan/internal/web"
)

// env reads a setting. A value still reading your_… is a placeholder from .env.example and counts
// as unset, so a copied example file runs without keys.
func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" && !strings.HasPrefix(v, "your_") {
		return v
	}
	return def
}

func envFloat(key string, def float64) float64 {
	if v, err := strconv.ParseFloat(env(key, ""), 64); err == nil {
		return v
	}
	return def
}

// clockHHMM reads SUMMARY_TIME ("9:00" or "21:00") as the HH:MM the scheduler compares against, so
// the time Kaya promises is the time the summary goes out.
func clockHHMM(s string) (string, bool) {
	t, err := time.Parse("15:04", strings.TrimSpace(s))
	if err != nil {
		return "21:00", false
	}
	return t.Format("15:04"), true
}

func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()

	dbURL := env("DATABASE_URL", "postgres://dukaan:dukaan@localhost:5432/dukaan?sslmode=disable")
	pool, err := db.Open(ctx, dbURL, log)
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}
	st := store.New(pool)
	st.Periods = billing.Periods{
		Trial: billing.ParsePeriod(env("TRIAL_PERIOD", ""), billing.DefaultTrial),
		Grace: billing.ParsePeriod(env("GRACE_PERIOD", ""), billing.DefaultGrace),
	}
	if n, err := st.StartTrials(ctx); err != nil {
		log.Error("start trials", "err", err)
		os.Exit(1)
	} else if n > 0 {
		log.Info("existing shops put on a trial", "count", n)
	}
	log.Info("billing", "trial", st.Periods.Trial, "grace", st.Periods.Grace)
	if err := st.SeedDemo(ctx); err != nil {
		log.Error("seed", "err", err)
		os.Exit(1)
	}
	demo, err := st.DemoShop(ctx)
	if err != nil || demo == nil {
		log.Error("demo shop missing", "err", err)
		os.Exit(1)
	}
	applyDemoPhones(ctx, st, demo.ID, log)

	summaryAt, ok := clockHHMM(env("SUMMARY_TIME", "21:00"))
	if !ok {
		log.Warn("SUMMARY_TIME is not HH:MM, using 21:00", "value", env("SUMMARY_TIME", ""))
	}
	ag := &agent.Agent{Store: st, Fallback: nlu.Rules{}, SummaryAt: summaryAt, SignupURL: env("SIGNUP_URL", ""), Log: log}
	switch mode := env("WHATSAPP_SIGNUP", "open"); mode {
	case "code":
		ag.SignupOnly = true
	case "open":
	default:
		log.Warn("WHATSAPP_SIGNUP is open or code, using open", "value", mode)
	}
	srv := &web.Server{Store: st, Agent: ag, Log: log, AdminPassword: env("ADMIN_PASSWORD", ""), AdminKey: []byte(env("ADMIN_SESSION_KEY", ""))}
	switch mode := env("WEB_LOGIN", "open"); mode {
	case "required":
		srv.LoginRequired = true
	case "open":
	default:
		log.Warn("WEB_LOGIN is open or required, using open", "value", mode)
	}
	ag.OnChange = srv.Notify
	if srv.TrustProxy, err = web.ParseTrustProxy(env("TRUST_PROXY", "")); err != nil {
		log.Error("settings", "err", err)
		os.Exit(1)
	}
	if srv.AdminPassword != "" {
		log.Info("super admin page on /admin")
		if n := len(srv.AdminKey); n > 0 && n < 32 {
			log.Warn("ADMIN_SESSION_KEY is shorter than 32 bytes; use a long random value", "bytes", n)
		}
	} else {
		log.Info("ADMIN_PASSWORD not set: the super admin page is off")
	}

	if key := env("GROQ_API_KEY", ""); key != "" {
		models := append([]string{env("GROQ_LLM_MODEL", "openai/gpt-oss-120b")}, strings.Split(env("GROQ_LLM_FALLBACK", "openai/gpt-oss-20b,llama-3.3-70b-versatile"), ",")...)
		g := groq.New(key, env("GROQ_STT_MODEL", "whisper-large-v3-turbo"), models...)
		srv.Groq = g
		ag.Parser = nlu.LLM{Client: g}
		ag.Translate = g
		log.Info("groq on: whisper speech-to-text and llm understanding")
	} else {
		log.Info("GROQ_API_KEY not set: browser speech recognition and the built-in parser")
	}
	if key := env("ELEVENLABS_API_KEY", ""); key != "" {
		opts := voice.DefaultOptions()
		opts.Model = env("ELEVENLABS_MODEL", opts.Model)
		opts.Tag = env("ELEVENLABS_STYLE_TAG", opts.Tag)
		opts.Stability = envFloat("ELEVENLABS_STABILITY", opts.Stability)
		opts.Similarity = envFloat("ELEVENLABS_SIMILARITY", opts.Similarity)
		opts.Speed = envFloat("ELEVENLABS_SPEED", opts.Speed)
		opts.Warm = env("ELEVENLABS_WARM_EQ", "true") == "true"
		srv.TTS = voice.NewElevenLabs(key, env("ELEVENLABS_VOICE_ID", "EXAVITQu4vr4xnSDxMaL"), opts)
		log.Info("elevenlabs on: spoken replies")
	}

	srv.WAWant = env("WHATSAPP_ENABLED", "false") == "true"
	if srv.WAWant {
		owner := digits(env("WHATSAPP_OWNER_PHONE", ""))
		client, err := wa.New(ctx, dbURL, log, func(ctx context.Context, in wa.Incoming) (*wa.Outgoing, error) {
			return handleWhatsApp(ctx, srv, ag, st, owner, in)
		})
		if err != nil {
			log.Error("whatsapp disabled", "err", err)
		} else {
			srv.WA = client
			ag.Sender = client
			if err := client.Start(ctx); err != nil {
				log.Error("whatsapp start", "err", err)
			}
			go srv.WatchWhatsApp(ctx)
		}
	}
	go dailySummaries(ctx, srv, ag, st, log, summaryAt)
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if n, err := ag.FlushReminders(ctx); err != nil {
					log.Warn("flush reminders", "err", err)
				} else if n > 0 {
					log.Info("queued reminders sent", "count", n)
				}
				if _, err := st.DropExpiredContactState(ctx); err != nil {
					log.Warn("expired contact state", "err", err)
				}
			}
		}
	}()

	addr := ":" + env("PORT", "3000")
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Error("http", "err", err)
		os.Exit(1)
	}
	log.Info("kaya dukaan is up", "url", "http://localhost"+addr)
	err = serve(ctx, httpServer(srv), ln, shutdownGrace)
	if errors.Is(err, context.DeadlineExceeded) {
		log.Warn("requests still open at shutdown were cut", "after", shutdownGrace)
	} else if err != nil {
		log.Error("http", "err", err)
		os.Exit(1)
	}
}

const shutdownGrace = 5 * time.Second

// httpServer serves the dashboard; its live streams end as soon as shutdown starts, since they
// never finish on their own.
func httpServer(srv *web.Server) *http.Server {
	hs := &http.Server{Handler: srv.Routes(), ReadHeaderTimeout: 10 * time.Second}
	hs.RegisterOnShutdown(srv.CloseStreams)
	return hs
}

// serve answers on ln until ctx ends. Then it waits up to grace for the requests already running,
// cuts the rest, and only then returns; Serve itself returns the moment shutdown starts.
func serve(ctx context.Context, hs *http.Server, ln net.Listener, grace time.Duration) error {
	stopped := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), grace)
		defer cancel()
		err := hs.Shutdown(shut)
		if err != nil {
			err = errors.Join(err, hs.Close())
		}
		stopped <- err
	}()
	if err := hs.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-stopped
}

func applyDemoPhones(ctx context.Context, st *store.Store, demoID int64, log *slog.Logger) {
	if p := digits(env("WHATSAPP_OWNER_PHONE", "")); p != "" {
		if err := st.AttachPhone(ctx, demoID, p); err != nil {
			log.Warn("owner phone", "err", err)
		}
	}
	if p := digits(env("DEMO_DISTRIBUTOR_PHONE", "")); p != "" {
		if err := st.SetDistributorPhone(ctx, demoID, "Gupta Traders", p); err != nil {
			log.Warn("distributor phone", "err", err)
		}
	}
	if p := digits(env("DEMO_CUSTOMER_PHONE", "")); p != "" {
		if err := st.SetCustomersPhone(ctx, demoID, p); err != nil {
			log.Warn("customer phone", "err", err)
		}
	}
}

// handleWhatsApp answers one message to the Kaya number. The sender's number finds its shops, and
// whether it is the owner or a helper in each. A message goes to the number's active shop, unless
// it is about the shops themselves ("Balaji pe chalo") or names another of them ("Balaji mein
// Suresh ne 100 diye"). A number no shop knows may send its sign-up code or a helper code, or be a
// shop's customer or distributor answering a message Kaya sent them; with WHATSAPP_SIGNUP=code
// anything else gets where to sign up and nothing is saved, and otherwise it starts a shop. Replies
// to a number with more than one shop start with the shop's name.
func handleWhatsApp(ctx context.Context, srv *web.Server, ag *agent.Agent, st *store.Store, owner string, in wa.Incoming) (*wa.Outgoing, error) {
	shops, err := st.PhoneShops(ctx, in.Phone)
	if err != nil {
		return nil, err
	}
	var shop *store.Shop
	var member *store.Member
	if len(shops) > 0 {
		shop, member = shops[0].Shop, shops[0].Member
	}
	if len(in.Audio) == 0 {
		r, handled, err := ag.VerifySignup(ctx, in.Phone, in.Text, shop, member)
		if err != nil {
			return nil, err
		}
		if handled {
			if r == nil {
				return nil, nil
			}
			return labelled(ctx, st, in.Phone, &wa.Outgoing{Text: r.Text}, r.Lang)
		}
		var from int64
		if shop != nil {
			from = shop.ID
		}
		r, handled, err = ag.Join(ctx, in.Phone, in.Text, from)
		if err != nil {
			return nil, err
		}
		if handled {
			return labelled(ctx, st, in.Phone, &wa.Outgoing{Text: r.Text}, r.Lang)
		}
	}
	if shop != nil && len(in.Audio) == 0 {
		r, route, err := ag.ShopCommand(ctx, in.Phone, in.Text, -1, shops)
		if err != nil {
			return nil, err
		}
		if r != nil {
			return labelled(ctx, st, in.Phone, voiced(ctx, srv, &wa.Outgoing{Text: r.Text}, r.Speak), r.Lang)
		}
		if route != nil {
			shop, member = route.Shop, route.Member
		}
	}
	if shop == nil && (owner == "" || in.Phone != owner) {
		reply, handled, err := ag.Contact(ctx, contactInput(srv, in))
		if err != nil {
			return nil, err
		}
		if handled {
			if reply == "" {
				return nil, nil
			}
			return &wa.Outgoing{Text: reply}, nil
		}
	}
	if shop == nil {
		switch {
		case owner != "" && in.Phone == owner:
			demo, err := st.DemoShop(ctx)
			if err != nil || demo == nil {
				return nil, fmt.Errorf("demo shop: %w", err)
			}
			if err := st.AttachPhone(ctx, demo.ID, owner); err != nil {
				return nil, err
			}
		case ag.SignupOnly:
			if r := ag.Stranger(in.Phone, in.Text, time.Now()); r != nil {
				return &wa.Outgoing{Text: r.Text}, nil
			}
			return nil, nil
		default:
			created, err := st.CreateShop(ctx, in.Phone)
			if err != nil {
				return nil, err
			}
			srv.Notify(created.ID)
		}
		if shops, err = st.PhoneShops(ctx, in.Phone); err != nil || len(shops) == 0 {
			return nil, fmt.Errorf("new shop for %s not found: %w", store.MaskPhone(in.Phone), err)
		}
		shop, member = shops[0].Shop, shops[0].Member
	}
	said := in.Text
	if len(in.Audio) > 0 {
		said = "🎙️"
	}
	if off, done, err := suspendedReply(ctx, st, ag, in.Phone, shop, member, said); done || err != nil {
		return off, err
	}
	input := agent.Input{Text: in.Text, STTConfidence: -1, Source: "whatsapp", Member: member, Shops: shops}
	heard := ""
	if len(in.Audio) > 0 {
		if srv.Groq == nil {
			return &wa.Outgoing{Text: "Voice note sunne ke liye GROQ_API_KEY set nahi hai. Abhi text mein likh kar bhejiye, jaise: Ramesh ne 200 udhaar liya."}, nil
		}
		lang := shop.Lang
		if lang == "" {
			lang = "hi"
		}
		t, err := srv.Transcribe(ctx, shop.ID, in.Audio, "note.ogg", lang)
		if err != nil {
			return &wa.Outgoing{Text: "Awaaz samajhne mein dikkat aayi, ek baar phir bhejiye."}, nil
		}
		input.Text, input.Lang, input.STTConfidence = t.Text, t.Lang, t.Confidence
		if input.Text != "" {
			heard = "🎙️ " + input.Text + "\n\n"
		}
		r, route, err := ag.ShopCommand(ctx, in.Phone, input.Text, input.STTConfidence, shops)
		if err != nil {
			return nil, err
		}
		if r != nil {
			out, err := labelled(ctx, st, in.Phone, voiced(ctx, srv, &wa.Outgoing{Text: r.Text}, r.Speak), r.Lang)
			if out != nil {
				out.Text = heard + out.Text
			}
			return out, err
		}
		if route != nil {
			shop, member, input.Member = route.Shop, route.Member, route.Member
			if off, done, err := suspendedReply(ctx, st, ag, in.Phone, shop, member, said); done || err != nil {
				return off, err
			}
		}
		audioID, err := st.SaveAudio(ctx, shop.ID, in.AudioMime, in.Audio)
		if err != nil {
			return nil, err
		}
		input.AudioID = &audioID
	}
	reply, err := ag.Handle(ctx, shop.ID, input)
	if errors.Is(err, agent.ErrNotMember) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out, err := labelled(ctx, st, in.Phone, voiced(ctx, srv, &wa.Outgoing{Text: reply.WhatsAppText()}, reply.Speak), reply.Lang)
	if out != nil {
		out.Text = heard + out.Text
	}
	return out, err
}

// suspendedReply is the off line for a suspended shop, or silence; done is false for a shop that
// is not suspended.
func suspendedReply(ctx context.Context, st *store.Store, ag *agent.Agent, phone string, shop *store.Shop, member *store.Member, said string) (*wa.Outgoing, bool, error) {
	off, suspended, err := ag.SuspendedReply(ctx, shop, agent.Input{Text: said, Source: "whatsapp", Member: member})
	if errors.Is(err, agent.ErrNotMember) {
		return nil, true, nil
	}
	if err != nil || !suspended {
		return nil, suspended, err
	}
	if off == nil {
		return nil, true, nil
	}
	out, err := labelled(ctx, st, phone, &wa.Outgoing{Text: off.Text}, off.Lang)
	return out, true, err
}

// labelled puts the active shop's name before a reply to a number with more than one shop.
func labelled(ctx context.Context, st *store.Store, phone string, out *wa.Outgoing, lang string) (*wa.Outgoing, error) {
	shops, err := st.PhoneShops(ctx, phone)
	if err != nil {
		return nil, err
	}
	if len(shops) > 1 {
		out.Text = agent.Label(shops[0].Shop, lang) + " " + out.Text
	}
	return out, nil
}

// voiced adds Kaya's spoken reply as a voice note, when ElevenLabs and ffmpeg are there.
func voiced(ctx context.Context, srv *web.Server, out *wa.Outgoing, speak string) *wa.Outgoing {
	if srv.TTS != nil && voice.FFmpegAvailable() {
		if mp3, err := srv.TTS.Speak(ctx, speak); err == nil {
			if ogg, secs, err := voice.ToVoiceNote(ctx, mp3); err == nil {
				out.Voice, out.Seconds = ogg, secs
			}
		}
	}
	return out
}

// contactInput is a contact's message for the agent. A voice note is only heard with Groq, and
// then for the shop it goes to.
func contactInput(srv *web.Server, in wa.Incoming) agent.ContactInput {
	c := agent.ContactInput{Phone: in.Phone, Text: in.Text, Audio: in.Audio, AudioMime: in.AudioMime}
	if len(in.Audio) > 0 && srv.Groq != nil {
		c.Hear = func(ctx context.Context, shop *store.Shop) (string, error) {
			lang := shop.Lang
			if lang == "" {
				lang = "hi"
			}
			t, err := srv.Transcribe(ctx, shop.ID, in.Audio, "note.ogg", lang)
			if err != nil {
				return "", err
			}
			return t.Text, nil
		}
	}
	return c
}

// dailySummaries speaks each shop's day at SUMMARY_TIME (IST): on the dashboard, and on WhatsApp
// to the owner's phone. Helpers never get it.
func dailySummaries(ctx context.Context, srv *web.Server, ag *agent.Agent, st *store.Store, log *slog.Logger, at string) {
	ist := time.FixedZone("IST", 19800)
	done := map[int64]string{}
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		now := time.Now().In(ist)
		if now.Format("15:04") != at {
			continue
		}
		shops, err := st.Shops(ctx)
		if err != nil {
			continue
		}
		phones, notes := ownerSummaries(ctx, ag, shops, done, now.Format("2006-01-02"), log)
		if srv.WA == nil || !srv.WA.Connected() {
			continue
		}
		for _, phone := range phones {
			out := voiced(ctx, srv, &wa.Outgoing{Text: notes[phone].text}, notes[phone].speak)
			if err := srv.WA.SendVoice(ctx, phone, out); err != nil {
				log.Warn("daily summary send", "phone", store.MaskPhone(phone), "err", err)
			}
		}
	}
}

type summaryNote struct{ text, speak string }

// ownerSummaries makes each shop's summary for day, once, and joins them by the owner's number, so
// an owner with several shops gets one message with a part for each, under its name.
func ownerSummaries(ctx context.Context, ag *agent.Agent, shops []store.Shop, done map[int64]string, day string, log *slog.Logger) ([]string, map[string]*summaryNote) {
	var phones []string
	notes := map[string]*summaryNote{}
	parts := map[string][]summaryNote{}
	for _, shop := range shops {
		if !shop.Onboarded || done[shop.ID] == day {
			continue
		}
		done[shop.ID] = day
		reply, err := ag.DailySummary(ctx, shop.ID, "scheduled")
		if errors.Is(err, agent.ErrSuspended) {
			continue
		}
		if err != nil {
			log.Warn("daily summary", "shop", shop.ID, "err", err)
			continue
		}
		if shop.Phone == "" || strings.HasPrefix(shop.Phone, "web-") {
			continue
		}
		if _, ok := parts[shop.Phone]; !ok {
			phones = append(phones, shop.Phone)
		}
		parts[shop.Phone] = append(parts[shop.Phone], summaryNote{
			text:  agent.Label(&shop, reply.Lang) + "\n" + reply.Text,
			speak: shop.Name + ". " + reply.Speak,
		})
		notes[shop.Phone] = &summaryNote{text: reply.Text, speak: reply.Speak}
	}
	for _, phone := range phones {
		if p := parts[phone]; len(p) > 1 {
			n := &summaryNote{}
			for i, part := range p {
				if i > 0 {
					n.text, n.speak = n.text+"\n\n", n.speak+" "
				}
				n.text, n.speak = n.text+part.text, n.speak+part.speak
			}
			notes[phone] = n
		}
	}
	return phones, notes
}
