package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/billing"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// ErrSuspended is returned for work Kaya does on her own, like the daily summary, for a suspended shop.
var ErrSuspended = errors.New("shop is suspended")

// SuspendedReply is the off line, ready to send and kept in the chat, when the shop is suspended,
// and nil otherwise. Voice paths call it first so a suspended shop costs no speech to text.
func (a *Agent) SuspendedReply(ctx context.Context, shop *store.Shop, lang, source string) (*Reply, error) {
	if shop.Billing.Status != billing.Suspended {
		return nil, nil
	}
	r := suspendedLine(lang)
	a.finish(ctx, r)
	meta, _ := json.Marshal(map[string]any{"card": r.Card})
	if _, err := a.Store.AddMessage(ctx, shop.ID, store.Message{Role: "kaya", Text: r.Text, Speak: r.Speak, Lang: r.Lang, Source: source, Meta: meta}); err != nil {
		return nil, err
	}
	a.changed(shop.ID)
	return r, nil
}

// suspendedLine is only ever Hindi or English, so it never costs a translation.
func suspendedLine(lang string) *Reply {
	if lang != "en" {
		lang = "hi"
	}
	return say(lSuspended, lang).with("suspended", nil)
}

// warnDue adds the plan-ended line to the reply of a due shop, at most once a day. The reply may
// already have written to the khata, so a failure is only logged.
func (a *Agent) warnDue(ctx context.Context, shop *store.Shop, r *Reply) {
	b := shop.Billing
	if b.Status != billing.Due || b.SuspendsAt == nil {
		return
	}
	first, err := a.Store.WarnDue(ctx, shop.ID)
	if err != nil {
		a.Log.Warn("due warning", "shop", shop.ID, "err", err)
		return
	}
	if !first {
		return
	}
	text, speak := lPlanDue.fill(timeLeft(time.Until(*b.SuspendsAt), b.DaysLeft)).in(r.Lang)
	r.Text = strings.TrimSpace(r.Text + "\n" + text)
	r.Speak = strings.TrimSpace(r.Speak + " " + speak)
}

func (a *Agent) suspendedShops(ctx context.Context) ([]int64, error) {
	shops, err := a.Store.Shops(ctx)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, sh := range shops {
		if sh.Billing.Status == billing.Suspended {
			ids = append(ids, sh.ID)
		}
	}
	return ids, nil
}
