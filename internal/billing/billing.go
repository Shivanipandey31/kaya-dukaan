package billing

import (
	"math"
	"strconv"
	"strings"
	"time"
)

type Status string

const (
	Trial     Status = "trial"
	Active    Status = "active"
	Due       Status = "due"
	Suspended Status = "suspended"
)

const (
	DefaultTrial = 30 * 24 * time.Hour
	DefaultGrace = 7 * 24 * time.Hour
)

// Periods are how long a new shop's trial lasts and how long a due shop keeps working.
type Periods struct {
	Trial time.Duration
	Grace time.Duration
}

func Defaults() Periods { return Periods{Trial: DefaultTrial, Grace: DefaultGrace} }

// ParsePeriod reads "30d" or any Go duration like "10m". Empty, bad or non-positive values give def.
func ParsePeriod(s string, def time.Duration) time.Duration {
	s = strings.TrimSpace(s)
	if days, ok := strings.CutSuffix(s, "d"); ok {
		if n, err := strconv.ParseFloat(days, 64); err == nil && n > 0 && n < 1e5 {
			return time.Duration(n * float64(24*time.Hour))
		}
		return def
	}
	if d, err := time.ParseDuration(s); err == nil && d > 0 {
		return d
	}
	return def
}

// State is a shop's billing as of one moment. It is worked out on read, never stored.
type State struct {
	Status      Status     `json:"status"`
	Plan        string     `json:"plan"`
	PaidUntil   *time.Time `json:"paid_until,omitempty"`
	SuspendsAt  *time.Time `json:"suspends_at,omitempty"`
	DaysLeft    int        `json:"days_left"`
	AdminPaused bool       `json:"admin_paused"`
}

// Derive works out the status. The demo shop is never billed. A shop with no paid_until has not
// been given a trial yet and keeps working. DaysLeft counts whole days, rounded up, until the
// next change: the end of the paid time, or the suspension once due.
func Derive(now time.Time, paidUntil *time.Time, plan string, adminPaused, demo bool, grace time.Duration) State {
	s := State{Plan: plan, AdminPaused: adminPaused, Status: Trial}
	if plan == "paid" {
		s.Status = Active
	}
	if demo {
		s.Status, s.AdminPaused = Active, false
		return s
	}
	if paidUntil != nil {
		end := paidUntil.Add(grace)
		s.PaidUntil, s.SuspendsAt = paidUntil, &end
		switch {
		case now.After(end):
			s.Status = Suspended
		case now.After(*paidUntil):
			s.Status = Due
			s.DaysLeft = daysUntil(now, end)
		default:
			s.DaysLeft = daysUntil(now, *paidUntil)
		}
	}
	if adminPaused {
		s.Status, s.DaysLeft = Suspended, 0
	}
	return s
}

func daysUntil(now, t time.Time) int {
	return int(math.Ceil(t.Sub(now).Hours() / 24))
}
