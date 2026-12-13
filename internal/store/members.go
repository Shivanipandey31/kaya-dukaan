package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/dhananjay6561/kaya-dukaan/internal/billing"
)

const (
	RoleOwner  = "owner"
	RoleHelper = "helper"
)

// Member is a phone that can talk to Kaya for a shop: its owner, or a helper the owner added.
type Member struct {
	ID        int64     `json:"id"`
	ShopID    int64     `json:"shop_id"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	AddedBy   *int64    `json:"added_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	// WAPhone is the owner's WhatsApp linked for chatting with Kaya, when it is not Phone.
	WAPhone string `json:"-"`
}

// ChatPhone is the number Kaya writes to this member on WhatsApp.
func (m *Member) ChatPhone() string {
	if m.WAPhone != "" {
		return m.WAPhone
	}
	return m.Phone
}

func (m *Member) IsOwner() bool { return m != nil && m.Role == RoleOwner }

func (m *Member) IsHelper() bool { return m != nil && m.Role == RoleHelper }

// Writer is the member who wrote an entry or action, or sent a message, as the dashboard shows it.
type Writer struct {
	MemberID int64  `json:"member_id"`
	Role     string `json:"role"`
	Name     string `json:"name,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

// WebPhonePrefix starts the placeholder number of a shop made on the dashboard, which has no WhatsApp.
const WebPhonePrefix = "web-"

func IsWebPhone(phone string) bool { return strings.HasPrefix(phone, WebPhonePrefix) }

// MaskPhone shows a number as 98xxxx12: enough to tell helpers apart, not enough to call them.
func MaskPhone(phone string) string {
	if IsWebPhone(phone) {
		return ""
	}
	var d []byte
	for i := 0; i < len(phone); i++ {
		if phone[i] >= '0' && phone[i] <= '9' {
			d = append(d, phone[i])
		}
	}
	if len(d) > 10 {
		d = d[len(d)-10:]
	}
	if len(d) < 6 {
		return ""
	}
	return string(d[:2]) + "xxxx" + string(d[len(d)-2:])
}

const memberCols = `id, shop_id, phone, role, added_by, created_at, COALESCE(wa_phone, '')`

func scanMember(r pgx.Row) (*Member, error) {
	var m Member
	if err := r.Scan(&m.ID, &m.ShopID, &m.Phone, &m.Role, &m.AddedBy, &m.CreatedAt, &m.WAPhone); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

// Membership is one shop a WhatsApp number belongs to, and as whom.
type Membership struct {
	Shop   *Shop
	Member *Member
}

// PhoneShops lists the shops a WhatsApp number belongs to, its active shop first: the one it last
// opened, switched to, joined or linked. A linked WhatsApp keeps its own active time, so switching
// on it never moves the owner's sign-in number. It is the one lookup across shops, so it runs as
// the system role.
func (s *Store) PhoneShops(ctx context.Context, phone string) ([]Membership, error) {
	var out []Membership
	err := s.inSystem(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+memberCols+` FROM shop_members WHERE (phone = $1 OR wa_phone = $1) AND removed_at IS NULL
ORDER BY COALESCE(CASE WHEN phone = $1 THEN active_at ELSE wa_active_at END, created_at) DESC, id DESC`, phone)
		if err != nil {
			return err
		}
		members, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*Member, error) { return scanMember(r) })
		if err != nil {
			return err
		}
		for _, m := range members {
			shop, err := s.scanShop(tx.QueryRow(ctx, `SELECT `+shopCols+` FROM shops WHERE id = $1`, m.ShopID))
			if err != nil {
				return err
			}
			if shop != nil {
				out = append(out, Membership{Shop: shop, Member: m})
			}
		}
		return nil
	})
	return out, err
}

// MemberByPhone finds the active shop of a WhatsApp number, and as whom. Both are nil for a number
// no shop knows.
func (s *Store) MemberByPhone(ctx context.Context, phone string) (*Shop, *Member, error) {
	list, err := s.PhoneShops(ctx, phone)
	if err != nil || len(list) == 0 {
		return nil, nil, err
	}
	return list[0].Shop, list[0].Member, nil
}

// SetActive makes shopID the shop a number's next messages go to.
func (s *Store) SetActive(ctx context.Context, phone string, shopID int64) error {
	return s.inSystem(ctx, func(tx pgx.Tx) error {
		return changed(tx.Exec(ctx, `UPDATE shop_members SET
    active_at = CASE WHEN phone = $1 THEN clock_timestamp() ELSE active_at END,
    wa_active_at = CASE WHEN wa_phone = $1 THEN clock_timestamp() ELSE wa_active_at END
WHERE (phone = $1 OR wa_phone = $1) AND shop_id = $2 AND removed_at IS NULL`, phone, shopID))
	})
}

// Members lists the shop's current members, the owner first.
func (s *Store) Members(ctx context.Context, shopID int64) ([]Member, error) {
	return query(ctx, s.shop(shopID), `SELECT `+memberCols+` FROM shop_members WHERE shop_id = $1 AND removed_at IS NULL
ORDER BY role = 'owner' DESC, id`, []any{shopID}, func(r pgx.CollectableRow) (Member, error) {
		m, err := scanMember(r)
		if err != nil {
			return Member{}, err
		}
		return *m, nil
	})
}

// Member is a current member of the shop, nil once removed.
func (s *Store) Member(ctx context.Context, shopID, memberID int64) (*Member, error) {
	return scanMember(s.shop(shopID).row(ctx, `SELECT `+memberCols+` FROM shop_members WHERE id = $2 AND shop_id = $1 AND removed_at IS NULL`, shopID, memberID))
}

// Owner is the shop's owner member, nil for a shop with no number (the demo shop before one is attached).
func (s *Store) Owner(ctx context.Context, shopID int64) (*Member, error) {
	return scanMember(s.shop(shopID).row(ctx, `SELECT `+memberCols+` FROM shop_members WHERE shop_id = $1 AND role = 'owner' AND removed_at IS NULL`, shopID))
}

// ChattedOnWhatsApp reports whether anyone in the shop has written to Kaya on WhatsApp yet.
func (s *Store) ChattedOnWhatsApp(ctx context.Context, shopID int64) (bool, error) {
	var yes bool
	err := s.shop(shopID).row(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE shop_id = $1 AND role = 'owner' AND source = 'whatsapp')`, shopID).Scan(&yes)
	return yes, err
}

// Linked is what linking a WhatsApp changed.
type Linked struct {
	Old    string // the number it replaced, "" for none
	Others bool   // phone was already in other shops, which stay its active one
}

// LinkWhatsApp makes phone the owner's WhatsApp for chatting with Kaya in this shop. Linking the
// owner's own sign-in number clears the link. Like a helper code, linking adds a shop to the number:
// a shop it only started (as join deletes) is deleted, and a number in other shops keeps them and
// stays in its active one, so a link it was talked into sending never takes its next messages. A
// number that is already a helper in this shop gets ErrAlreadyMember. The replaced number's
// sessions end.
func (s *Store) LinkWhatsApp(ctx context.Context, shopID, ownerID int64, phone string) (out Linked, err error) {
	var old string
	err = s.inSystem(ctx, func(tx pgx.Tx) error {
		var own string
		err := tx.QueryRow(ctx, `SELECT phone, COALESCE(wa_phone, '') FROM shop_members
WHERE id = $1 AND shop_id = $2 AND role = 'owner' AND removed_at IS NULL FOR UPDATE`, ownerID, shopID).Scan(&own, &old)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var taken bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shop_members WHERE (phone = $1 OR wa_phone = $1) AND shop_id = $2 AND removed_at IS NULL AND id <> $3)`,
			phone, shopID, ownerID).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return ErrAlreadyMember
		}
		if phone != own {
			if _, err := tx.Exec(ctx, `DELETE FROM shops s USING `+startedShop+` AND NOT EXISTS (SELECT 1 FROM pending p
  WHERE p.shop_id = s.id AND p.kind = 'onboard' AND jsonb_typeof(p.payload->'held') = 'array' AND p.payload->'held' <> '[]'::jsonb)`, phone, shopID); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shop_members WHERE (phone = $1 OR wa_phone = $1) AND shop_id <> $2 AND removed_at IS NULL)`,
				phone, shopID).Scan(&out.Others); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `UPDATE shop_members SET wa_phone = NULLIF($3, phone),
    wa_active_at = CASE WHEN $3 = phone THEN NULL WHEN $4 THEN '-infinity'::timestamptz ELSE clock_timestamp() END,
    active_at = CASE WHEN $3 = phone THEN clock_timestamp() ELSE active_at END
WHERE id = $1 AND shop_id = $2`, ownerID, shopID, phone, out.Others)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAlreadyMember
		}
		if err != nil || old == "" || old == phone {
			return err
		}
		return endPhoneSessions(ctx, tx, ownerID, old)
	})
	if err != nil {
		return Linked{}, err
	}
	if old != phone {
		out.Old = old
	}
	return out, nil
}

// endPhoneSessions ends the sessions a number signed in to as this member, once it is no longer theirs.
func endPhoneSessions(ctx context.Context, tx pgx.Tx, memberID int64, phone string) error {
	_, err := tx.Exec(ctx, `UPDATE sessions SET ended_at = now() WHERE member_id = $1 AND phone = $2 AND ended_at IS NULL`, memberID, phone)
	return err
}

// UnlinkWhatsApp clears the owner's linked WhatsApp and returns it; ErrNotFound when there is none.
// Like every change to a member's numbers it runs as the system role: a shop's own role may only
// mark a member removed.
func (s *Store) UnlinkWhatsApp(ctx context.Context, shopID, ownerID int64) (string, error) {
	var old string
	err := s.inSystem(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT COALESCE(wa_phone, '') FROM shop_members
WHERE id = $2 AND shop_id = $1 AND role = 'owner' AND removed_at IS NULL FOR UPDATE`, shopID, ownerID).Scan(&old)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && old == "" {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE shop_members SET wa_phone = NULL, wa_active_at = NULL WHERE id = $2 AND shop_id = $1`, shopID, ownerID); err != nil {
			return err
		}
		return endPhoneSessions(ctx, tx, ownerID, old)
	})
	return old, err
}

// DropNewShop deletes a shop that phone owns and has not named yet, when the number has another
// shop to go back to. It reports whether it deleted one.
func (s *Store) DropNewShop(ctx context.Context, phone string, shopID int64) (bool, error) {
	var n int64
	err := s.inSystem(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
DELETE FROM shops s USING shop_members m
WHERE s.id = $2 AND m.shop_id = s.id AND m.phone = $1 AND m.role = 'owner' AND m.removed_at IS NULL
  AND NOT s.onboarded AND s.name = '' AND NOT s.is_demo AND NOT EXISTS (SELECT 1 FROM entries e WHERE e.shop_id = s.id)
  AND EXISTS (SELECT 1 FROM shop_members o WHERE (o.phone = $1 OR o.wa_phone = $1) AND o.removed_at IS NULL AND o.shop_id <> s.id)`, phone, shopID)
		n = tag.RowsAffected()
		return err
	})
	return n > 0, err
}

// startedShop finds, with shops s, the only shop number $1 belongs to when it just started it (setup
// not done, nothing written, not marked paid) and it is not shop $2: joining or linking deletes it.
const startedShop = `shop_members m WHERE m.phone = $1 AND m.role = 'owner' AND m.removed_at IS NULL AND s.id = m.shop_id AND s.id <> $2
  AND NOT s.onboarded AND NOT s.is_demo AND s.paid_until IS NULL AND NOT EXISTS (SELECT 1 FROM entries e WHERE e.shop_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM shop_members o WHERE (o.phone = $1 OR o.wa_phone = $1) AND o.removed_at IS NULL AND o.shop_id <> s.id)`

// RemoveMember takes a helper out of the shop. The row stays, so what they wrote still says who
// wrote it. The number's next message goes to its other shop, or starts a shop of its own if it has
// none. The owner cannot be removed.
func (s *Store) RemoveMember(ctx context.Context, shopID, memberID int64) error {
	return s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE shop_members SET removed_at = now()
WHERE id = $2 AND shop_id = $1 AND role = 'helper' AND removed_at IS NULL`, shopID, memberID)
		if err = changed(tag, err); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM push_tokens WHERE shop_id = $1 AND member_id = $2`, shopID, memberID)
		return err
	})
}

var (
	ErrBadCode       = errors.New("join code is wrong, used or expired")
	ErrAlreadyMember = errors.New("this number is already in the shop")
	ErrShopOff       = errors.New("the code's shop is suspended")
	// ErrHeldEntries means the number's own shop, still in setup, holds entries Kaya promised to
	// write; JoinDroppingHeld joins once the person agrees to lose them.
	ErrHeldEntries = errors.New("the number's shop holds entries said during setup")
)

func codeHash(code string) string {
	sum := sha256.Sum256([]byte("kaya-join:" + code))
	return hex.EncodeToString(sum[:])
}

// NewJoinCode makes the shop's 6-digit helper code, valid for ttl. It replaces any code the shop
// had, so a shop has one live code at a time. Only its hash is kept.
func (s *Store) NewJoinCode(ctx context.Context, shopID int64, by *int64, ttl time.Duration) (string, error) {
	for range 5 {
		n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
		if err != nil {
			return "", err
		}
		code := fmt.Sprintf("%06d", n.Int64())
		_, err = s.shop(shopID).exec(ctx, `
INSERT INTO join_codes (shop_id, code_hash, created_by, expires_at)
VALUES ($1, $2, (SELECT m.id FROM shop_members m WHERE m.id = $3 AND m.shop_id = $1), now() + make_interval(secs => $4))
ON CONFLICT (shop_id) DO UPDATE SET code_hash = EXCLUDED.code_hash, created_by = EXCLUDED.created_by,
  expires_at = EXCLUDED.expires_at, created_at = now()`, shopID, codeHash(code), by, ttl.Seconds())
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			continue
		}
		return code, err
	}
	return "", errors.New("could not make a unique join code")
}

// Join adds phone to the shop whose live code this is, as a helper, makes it the number's active
// shop, and uses the code up. The number may belong to other shops too. A suspended shop gets
// ErrShopOff and keeps its code. When the number's only shop is one it just started (setup not
// done, nothing written, as when a helper says hello first), that shop is deleted, unless it holds
// entries said during setup (ErrHeldEntries). A number already in the shop gets ErrAlreadyMember
// and the code stays live for the right phone.
func (s *Store) Join(ctx context.Context, phone, code string) (*Shop, *Member, error) {
	return s.join(ctx, phone, code, false)
}

// JoinDroppingHeld is Join for a number that agreed to lose the entries it said during setup.
func (s *Store) JoinDroppingHeld(ctx context.Context, phone, code string) (*Shop, *Member, error) {
	return s.join(ctx, phone, code, true)
}

func (s *Store) join(ctx context.Context, phone, code string, dropHeld bool) (*Shop, *Member, error) {
	var shop *Shop
	var m *Member
	err := s.inSystem(ctx, func(tx pgx.Tx) error {
		var shopID int64
		var by *int64
		err := tx.QueryRow(ctx, `SELECT shop_id, created_by FROM join_codes WHERE code_hash = $1 AND expires_at > now() FOR UPDATE`,
			codeHash(code)).Scan(&shopID, &by)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrBadCode
		}
		if err != nil {
			return err
		}
		if sh, err := s.scanShop(tx.QueryRow(ctx, `SELECT `+shopCols+` FROM shops WHERE id = $1`, shopID)); err != nil {
			return err
		} else if sh == nil || sh.Billing.Status == billing.Suspended {
			return ErrShopOff
		}
		const started = startedShop
		if !dropHeld {
			var held bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shops s, `+started+` AND EXISTS (SELECT 1 FROM pending p
  WHERE p.shop_id = s.id AND p.kind = 'onboard' AND jsonb_typeof(p.payload->'held') = 'array' AND p.payload->'held' <> '[]'::jsonb))`,
				phone, shopID).Scan(&held); err != nil {
				return err
			}
			if held {
				return ErrHeldEntries
			}
		}
		var linked bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shop_members WHERE wa_phone = $1 AND shop_id = $2 AND removed_at IS NULL)`, phone, shopID).Scan(&linked); err != nil {
			return err
		} else if linked {
			return ErrAlreadyMember
		}
		if _, err := tx.Exec(ctx, `DELETE FROM join_codes WHERE shop_id = $1`, shopID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM shops s USING `+started, phone, shopID); err != nil {
			return err
		}
		m, err = scanMember(tx.QueryRow(ctx, `INSERT INTO shop_members (shop_id, phone, role, added_by, active_at) VALUES ($1, $2, 'helper', $3, clock_timestamp()) RETURNING `+memberCols,
			shopID, phone, by))
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAlreadyMember
		}
		if err != nil {
			return err
		}
		shop, err = s.scanShop(tx.QueryRow(ctx, `SELECT `+shopCols+` FROM shops WHERE id = $1`, shopID))
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return shop, m, nil
}
