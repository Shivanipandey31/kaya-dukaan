package store

import (
	"context"
	"fmt"
	"time"
)

func (s *Store) updateShop(ctx context.Context, shopID int64, sql string, args ...any) error {
	tag, err := s.pool.Exec(ctx, sql, append([]any{shopID}, args...)...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("shop %d not found", shopID)
	}
	return nil
}

// MarkPaid extends the shop's paid time by d, from now or from the end of the time already paid.
func (s *Store) MarkPaid(ctx context.Context, shopID int64, d time.Duration) error {
	if d <= 0 {
		return fmt.Errorf("paid period must be positive, got %s", d)
	}
	return s.updateShop(ctx, shopID, `
UPDATE shops SET paid_until = GREATEST(now(), COALESCE(paid_until, now())) + make_interval(secs => $2), plan = 'paid'
WHERE id = $1`, d.Seconds())
}

// SetAdminPaused is the super admin's switch. No owner message can change it.
func (s *Store) SetAdminPaused(ctx context.Context, shopID int64, paused bool) error {
	return s.updateShop(ctx, shopID, `UPDATE shops SET admin_paused = $2 WHERE id = $1`, paused)
}

// MakeOverdue ends the paid time now, so the shop is due at once and suspended after the grace.
func (s *Store) MakeOverdue(ctx context.Context, shopID int64) error {
	return s.updateShop(ctx, shopID, `UPDATE shops SET paid_until = now() WHERE id = $1`)
}

// MakeSuspended ends the paid time and the grace, so the shop is suspended at once.
func (s *Store) MakeSuspended(ctx context.Context, shopID int64) error {
	return s.updateShop(ctx, shopID, `UPDATE shops SET paid_until = now() - make_interval(secs => $2) WHERE id = $1`,
		(s.Periods.Grace + time.Second).Seconds())
}
