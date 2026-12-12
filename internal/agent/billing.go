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
