package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// Session is one signed-in website or app. Only the hash of its token is kept. It belongs to the
// number that signed in, and opens every shop that number is in: ShopID, MemberID and Role are the
// shop it was signed in to until a request picks another, and HomeShop and HomeMember stay where
// the row is kept.
type Session struct {
	ID         int64     `json:"id"`
	ShopID     int64     `json:"shop_id"`
	MemberID   int64     `json:"member_id"`
	Role       string    `json:"role"`
	Client     string    `json:"client"`
	Device     string    `json:"device"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeen   time.Time `json:"last_seen"`
	ExpiresAt  time.Time `json:"expires_at"`
	Phone      string    `json:"-"`
	HomeShop   int64     `json:"-"`
	HomeMember int64     `json:"-"`
}

// sessionPhone is the number a session signed in with; one from before numbers were kept has its member's.
const sessionPhone = `COALESCE(NULLIF(s.phone, ''), (SELECT h.phone FROM shop_members h WHERE h.id = s.member_id AND h.removed_at IS NULL))`

const sessionCols = `s.id, s.shop_id, s.member_id, COALESCE(m.role, ''), s.client, s.device, s.created_at, s.last_seen, s.expires_at, COALESCE(` + sessionPhone + `, '')`

// sessionAlive is a session whose number is still in a shop: the one it signed in to, or, for a
// session that kept its number, any other.
const sessionAlive = `(EXISTS (SELECT 1 FROM shop_members h WHERE h.id = s.member_id AND h.shop_id = s.shop_id AND h.removed_at IS NULL)
  OR s.phone <> '' AND EXISTS (SELECT 1 FROM shop_members o WHERE o.removed_at IS NULL AND (o.phone = s.phone OR o.wa_phone = s.phone)))`

// liveSession is a session not ended or expired at $now.
const liveSession = `s.ended_at IS NULL AND s.expires_at > `

// inNumberShop matches member m when it is the session's number in its shop, by sign-in number or
// linked WhatsApp.
const inNumberShop = `m.removed_at IS NULL AND (m.phone = ` + sessionPhone + ` OR m.wa_phone = ` + sessionPhone + `)`

func scanSession(r pgx.Row) (*Session, error) {
	var x Session
	if err := r.Scan(&x.ID, &x.ShopID, &x.MemberID, &x.Role, &x.Client, &x.Device, &x.CreatedAt, &x.LastSeen, &x.ExpiresAt, &x.Phone); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	x.HomeShop, x.HomeMember = x.ShopID, x.MemberID
	return &x, nil
}

func collectSession(r pgx.CollectableRow) (Session, error) {
	x, err := scanSession(r)
	if err != nil {
		return Session{}, err
	}
	return *x, nil
}

// CreateSession keeps a new session for a current member of the shop and returns its id. phone is
// the number that signed in, so the session ends when that number stops being the member's.
func (s *Store) CreateSession(ctx context.Context, shopID, memberID int64, tokenHash, phone, client, device string, expires time.Time) (int64, error) {
	var id int64
	err := s.shop(shopID).row(ctx, `INSERT INTO sessions (shop_id, member_id, token_hash, phone, client, device, expires_at)
SELECT $1, m.id, $3, $4, $5, $6, $7 FROM shop_members m WHERE m.id = $2 AND m.shop_id = $1 AND m.removed_at IS NULL
RETURNING id`, shopID, memberID, tokenHash, phone, client, device, expires).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return id, err
}

// SessionByToken finds a live session by its token's hash: not ended, not expired, and its number
// still in a shop, the one it signed in to or any other. Role is "" when it is no longer in the one
// it signed in to. The token names no shop, so this lookup runs as the system role. A session last
// seen more than touchEvery ago is marked seen now and kept for another keep. nil when there is none.
func (s *Store) SessionByToken(ctx context.Context, tokenHash string, now time.Time, touchEvery, keep time.Duration) (*Session, error) {
	var x *Session
	err := s.inSystem(ctx, func(tx pgx.Tx) error {
		var err error
		x, err = scanSession(tx.QueryRow(ctx, `SELECT `+sessionCols+` FROM sessions s
LEFT JOIN shop_members m ON m.id = s.member_id AND m.shop_id = s.shop_id AND m.removed_at IS NULL
WHERE s.token_hash = $1 AND `+liveSession+`$2 AND `+sessionAlive, tokenHash, now))
		if err != nil || x == nil || now.Sub(x.LastSeen) < touchEvery {
			return err
		}
		x.LastSeen, x.ExpiresAt = now, now.Add(keep)
		_, err = tx.Exec(ctx, `UPDATE sessions SET last_seen = $2, expires_at = $3 WHERE id = $1`, x.ID, x.LastSeen, x.ExpiresAt)
		return err
	})
	return x, err
}

// ShopSessions lists the live sessions that open the shop, wherever they signed in: every one for
// the owner, so a helper's lost phone can be signed out too, or only those of phone when it is not
// "". Role is each number's role in this shop. Sessions of a number are kept with the shop it
// signed in to, so this runs as the system role.
func (s *Store) ShopSessions(ctx context.Context, shopID int64, phone string, now time.Time) ([]Session, error) {
	return query(ctx, s.system(), `SELECT `+sessionCols+` FROM sessions s
JOIN shop_members m ON m.shop_id = $1 AND `+inNumberShop+`
WHERE `+liveSession+`$3 AND ($2 = '' OR `+sessionPhone+` = $2)
ORDER BY s.last_seen DESC, s.id DESC`, []any{shopID, phone, now}, collectSession)
}

// EndShopSession signs out a session that opens the shop, any of them as the owner may, or only
// one of phone's when it is not "". It forgets the session's push token with it, so a signed-out
// phone hears nothing more from any shop. ErrNotFound when it is not such a session or already ended.
func (s *Store) EndShopSession(ctx context.Context, shopID int64, phone string, id int64) error {
	return s.inSystem(ctx, func(tx pgx.Tx) error {
		return endSession(ctx, tx, `UPDATE sessions s SET ended_at = now()
WHERE s.id = $2 AND s.ended_at IS NULL AND ($3 = '' OR `+sessionPhone+` = $3)
  AND EXISTS (SELECT 1 FROM shop_members m WHERE m.shop_id = $1 AND `+inNumberShop+`)
RETURNING s.id, s.shop_id`, shopID, id, phone)
	})
}

// EndSession signs a session out on its own request, kept in shop shopID. ErrNotFound when it is
// already ended.
func (s *Store) EndSession(ctx context.Context, shopID, id int64) error {
	return s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		return endSession(ctx, tx, `UPDATE sessions SET ended_at = now()
WHERE id = $2 AND shop_id = $1 AND ended_at IS NULL RETURNING id, shop_id`, shopID, id)
	})
}

// endSession ends the session the update returns, and forgets its phone's push token with it.
func endSession(ctx context.Context, tx pgx.Tx, update string, args ...any) error {
	var id, shopID int64
	if err := tx.QueryRow(ctx, update, args...).Scan(&id, &shopID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	_, err := tx.Exec(ctx, `DELETE FROM push_tokens WHERE shop_id = $1 AND session_id = $2`, shopID, id)
	return err
}

// NumberMember is phone's member in the shop, by sign-in number or linked WhatsApp, nil when the
// number is not in it. It runs as the shop's own role, so a shop's rows are all it can see.
func (s *Store) NumberMember(ctx context.Context, shopID int64, phone string) (*Member, error) {
	if phone == "" {
		return nil, nil
	}
	return scanMember(s.shop(shopID).row(ctx, `SELECT `+memberCols+` FROM shop_members
WHERE shop_id = $1 AND removed_at IS NULL AND (phone = $2 OR wa_phone = $2) ORDER BY role = 'owner' DESC, id LIMIT 1`, shopID, phone))
}
