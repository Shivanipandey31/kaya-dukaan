package agent

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/billing"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// ErrSuspended is returned for work Kaya does on her own, like the daily summary, for a suspended shop.
var ErrSuspended = errors.New("shop is suspended")

// SuspendedReply is the off line, ready to send, when the shop is suspended, and nil otherwise.
// Voice paths call it first so a suspended shop costs no speech to text or spoken reply.
func (a *Agent) SuspendedReply(ctx context.Context, shop *store.Shop, lang string) *Reply {
	if shop.Billing.Status != billing.Suspended {
		return nil
	}
	r := suspendedLine(lang)
	a.finish(ctx, r)
	return r
}

// suspendedLine is only ever Hindi or English, so it never costs a translation.
func suspendedLine(lang string) *Reply {
	if lang != "en" {
		lang = "hi"
	}
	return say(lSuspended, lang).with("suspended", nil)
}

// warnDue adds the plan-ended line to the reply of a due shop, at most once a day.
func (a *Agent) warnDue(ctx context.Context, shop *store.Shop, r *Reply) error {
	b := shop.Billing
	if b.Status != billing.Due || b.SuspendsAt == nil {
		return nil
	}
	first, err := a.Store.WarnDue(ctx, shop.ID)
	if err != nil || !first {
		return err
	}
	text, speak := lPlanDue.fill(timeLeft(time.Until(*b.SuspendsAt), b.DaysLeft)).in(r.Lang)
	r.Text = strings.TrimSpace(r.Text + " " + text)
	r.Speak = strings.TrimSpace(r.Speak + " " + speak)
	return nil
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
