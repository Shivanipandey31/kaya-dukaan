package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// PushToken is a phone's Firebase token, kept for as long as the session that registered it.
// ShopID is the shop the session is kept with, which may not be the one a notification is about,
// and Shops is how many shops the session's number is in, so a notification can name its shop.
type PushToken struct {
	ID     int64
	ShopID int64
	Token  string
	Shops  int
}

// SavePushToken keeps token for a live session kept in the shop, replacing the one the session
// had. A phone has one token and one session covers every shop of its number, so the token is taken
// off every other session, also those of another number that signed in on this phone before and
// never logged out. That is why it runs as the system role. ErrNotFound when the session is not
// live or not kept in this shop.
func (s *Store) SavePushToken(ctx context.Context, shopID, sessionID int64, token, platform string) error {
	return s.inSystem(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM push_tokens WHERE token = $1 AND session_id <> $2`, token, sessionID); err != nil {
			return err
		}
		var id int64
		err := tx.QueryRow(ctx, `INSERT INTO push_tokens (session_id, shop_id, member_id, token, platform)
SELECT s.id, s.shop_id, s.member_id, $3, $4 FROM sessions s
WHERE s.id = $2 AND s.shop_id = $1 AND s.ended_at IS NULL AND s.expires_at > now() AND `+sessionAlive+`
ON CONFLICT (session_id) DO UPDATE SET token = EXCLUDED.token, platform = EXCLUDED.platform, last_seen = now()
RETURNING id`, shopID, sessionID, token, platform).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	})
}

// DropSessionPushToken forgets the token of one of the shop's sessions.
func (s *Store) DropSessionPushToken(ctx context.Context, shopID, sessionID int64) error {
	_, err := s.shop(shopID).exec(ctx, `DELETE FROM push_tokens WHERE shop_id = $1 AND session_id = $2`, shopID, sessionID)
	return err
}

// DropPushToken forgets a token Firebase no longer knows, kept in shop shopID.
func (s *Store) DropPushToken(ctx context.Context, shopID, id int64) error {
	_, err := s.shop(shopID).exec(ctx, `DELETE FROM push_tokens WHERE shop_id = $1 AND id = $2`, shopID, id)
	return err
}

// PushTokens lists the tokens of the live sessions whose number is in the shop, only the owner's
// when ownerOnly, wherever each session signed in: an owner of several shops hears every one of
// them on the phone they signed in on once. A phone's token is listed once. Sessions are kept with
// the shop they signed in to, so this runs as the system role.
func (s *Store) PushTokens(ctx context.Context, shopID int64, ownerOnly bool) ([]PushToken, error) {
	return query(ctx, s.system(), `SELECT * FROM (SELECT DISTINCT ON (p.token) p.id, p.shop_id, p.token,
  (SELECT count(*)::int FROM shop_members o WHERE o.removed_at IS NULL AND (o.phone = `+sessionPhone+` OR o.wa_phone = `+sessionPhone+`))
FROM push_tokens p
JOIN sessions s ON s.id = p.session_id AND s.shop_id = p.shop_id AND s.ended_at IS NULL AND s.expires_at > now()
JOIN shop_members m ON m.shop_id = $1 AND (NOT $2 OR m.role = 'owner') AND `+inNumberShop+`
ORDER BY p.token, p.id) t ORDER BY id`, []any{shopID, ownerOnly}, pgx.RowToStructByPos[PushToken])
}

// DropDeadPushTokens forgets the tokens of sessions that ended or expired, or whose number is in
// no shop any more, in every shop. Sending already skips them; this keeps the table small.
func (s *Store) DropDeadPushTokens(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.system().exec(ctx, `DELETE FROM push_tokens p USING sessions s
WHERE s.id = p.session_id AND (s.ended_at IS NOT NULL OR s.expires_at <= $1 OR s.shop_id <> p.shop_id
  OR NOT EXISTS (SELECT 1 FROM shop_members m WHERE `+inNumberShop+`))`, now)
	return tag.RowsAffected(), err
}
