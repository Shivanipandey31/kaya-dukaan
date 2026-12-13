package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	KindCustomer    = "customer"
	KindDistributor = "distributor"
)

// A number's reply counts as a contact's only while a shop has written to it recently. Its
// messages are passed on to the shop only within ReplyWindow after the shop last sent it an order,
// a cancel or a reminder, and at most RepliesPerWindow of them.
const (
	ContactWindow    = 30 * 24 * time.Hour
	FreshWindow      = 72 * time.Hour
	ReplyWindow      = 24 * time.Hour
	RepliesPerWindow = 3
)

// ContactRef is a shop's customer or distributor found by phone: which shop and which row, nothing
// more, since the lookup reads across shops.
type ContactRef struct {
	ShopID int64
	Kind   string
	ID     int64
	// Fresh is whether the shop sent this phone a reminder or an order within FreshWindow.
	Fresh bool
	// Sent is when the shop last sent this phone a reminder, an order or an order's cancel, and
	// Open whether that was within ReplyWindow.
	Sent time.Time
	Open bool
}

// Contact is a customer or distributor of one shop, read inside that shop.
type Contact struct {
	Kind         string
	ID           int64
	Name         string
	Phone        string
	RemindersOff bool
}

// phoneKey is how a saved number is compared: its digits without leading zeros. The indexes on
// customers and distributors use the same expression.
func phoneKey(col string) string {
	return `ltrim(regexp_replace(` + col + `, '[^0-9]', '', 'g'), '0')`
}

// PhoneKeys are the saved forms that match a WhatsApp number: its digits, and for an Indian number
// also the ten digits a shop may have saved without 91.
func PhoneKeys(phone string) []string {
	var b strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := strings.TrimLeft(b.String(), "0")
	if len(d) < 6 {
		return nil
	}
	keys := []string{d}
	if len(d) == 12 && strings.HasPrefix(d, "91") {
		keys = append(keys, d[2:])
	}
	return keys
}

// ContactsByPhone finds every shop that saved phone as a customer or distributor and sent it a
// reminder or an order within ContactWindow, the most recent first. An order undone after it was
// sent counts as written to again when it was undone, since that sends the distributor a cancel. Like MemberByPhone it reads
// across shops, so it runs as the system role, and it returns only ids.
func (s *Store) ContactsByPhone(ctx context.Context, phone string) ([]ContactRef, error) {
	keys := PhoneKeys(phone)
	if len(keys) == 0 {
		return nil, nil
	}
	return query(ctx, s.system(), `
SELECT shop_id, kind, id, last > now() - make_interval(secs => $3), last, last > now() - make_interval(secs => $4) FROM (
  SELECT c.shop_id, 'customer' AS kind, c.id,
         (SELECT max(r.sent_at) FROM reminders r WHERE r.customer_id = c.id AND r.shop_id = c.shop_id) AS last
  FROM customers c WHERE `+phoneKey("c.phone")+` = ANY($1)
  UNION ALL
  SELECT d.shop_id, 'distributor', d.id,
         (SELECT GREATEST(max(o.sent_at), max(o.undone_at) FILTER (WHERE o.sent_at IS NOT NULL))
          FROM orders o WHERE o.distributor_id = d.id AND o.shop_id = d.shop_id)
  FROM distributors d WHERE `+phoneKey("d.phone")+` = ANY($1)
) x WHERE last > now() - make_interval(secs => $2)
ORDER BY last DESC, kind, shop_id, id`, []any{keys, ContactWindow.Seconds(), FreshWindow.Seconds(), ReplyWindow.Seconds()}, func(r pgx.CollectableRow) (ContactRef, error) {
		var c ContactRef
		err := r.Scan(&c.ShopID, &c.Kind, &c.ID, &c.Fresh, &c.Sent, &c.Open)
		return c, err
	})
}

// ContactRepliesSince counts the messages of the shop's contacts in refs that were passed on to the
// shop after since.
func (s *Store) ContactRepliesSince(ctx context.Context, shopID int64, refs []ContactRef, since time.Time) (int, error) {
	var kinds []string
	var ids []int64
	for _, r := range refs {
		if r.ShopID == shopID {
			kinds, ids = append(kinds, r.Kind), append(ids, r.ID)
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	var n int
	err := s.shop(shopID).row(ctx, `SELECT count(*) FROM messages m
WHERE m.shop_id = $1 AND m.role = 'contact' AND m.created_at > $2
  AND EXISTS (SELECT 1 FROM unnest($3::text[], $4::bigint[]) k(kind, id)
              WHERE m.meta->'contact'->>'kind' = k.kind AND m.meta->'contact'->>'id' = k.id::text)`, shopID, since, kinds, ids).Scan(&n)
	return n, err
}

// Contact reads one customer or distributor of the shop.
func (s *Store) Contact(ctx context.Context, shopID int64, kind string, id int64) (*Contact, error) {
	sql := `SELECT id, name, COALESCE(phone, ''), reminders_off_at IS NOT NULL FROM customers WHERE id = $2 AND shop_id = $1`
	if kind == KindDistributor {
		sql = `SELECT id, name, COALESCE(phone, ''), FALSE FROM distributors WHERE id = $2 AND shop_id = $1`
	}
	c := Contact{Kind: kind}
	err := s.shop(shopID).row(ctx, sql, shopID, id).Scan(&c.ID, &c.Name, &c.Phone, &c.RemindersOff)
	if err != nil {
		return nil, found(err)
	}
	return &c, nil
}

// SetRemindersOff stops (off) or restarts reminders from the shop to every customer saved with
// phone, and returns the customers whose setting changed. Stopping also drops their reminders still
// waiting for WhatsApp, so a START later does not send an old balance.
func (s *Store) SetRemindersOff(ctx context.Context, shopID int64, phone string, off bool) ([]string, error) {
	keys := PhoneKeys(phone)
	if len(keys) == 0 {
		return nil, nil
	}
	var names []string
	err := s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
UPDATE customers SET reminders_off_at = CASE WHEN $3 THEN now() END
WHERE shop_id = $1 AND `+phoneKey("phone")+` = ANY($2) AND (reminders_off_at IS NULL) = $3
RETURNING id, name`, shopID, keys, off)
		if err != nil {
			return err
		}
		var ids []int64
		for rows.Next() {
			var id int64
			var name string
			if err := rows.Scan(&id, &name); err != nil {
				return err
			}
			ids, names = append(ids, id), append(names, name)
		}
		if err := rows.Err(); err != nil || !off || len(ids) == 0 {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE reminders SET status = 'opted_out' WHERE shop_id = $1 AND status = 'approved' AND customer_id = ANY($2)`, shopID, ids)
		return err
	})
	return names, err
}

// MarkReplied records that the customers of the shop saved with phone have replied to Kaya's
// number, so their next reminder may carry the khata lines.
func (s *Store) MarkReplied(ctx context.Context, shopID int64, phone string) error {
	keys := PhoneKeys(phone)
	if len(keys) == 0 {
		return nil
	}
	_, err := s.shop(shopID).exec(ctx, `UPDATE customers SET replied_at = now()
WHERE shop_id = $1 AND `+phoneKey("phone")+` = ANY($2) AND replied_at IS NULL`, shopID, keys)
	return err
}

// IsMember reports whether phone, in any form a shop may have saved it, is a current owner or
// helper of some shop. It reads across shops, so only the answer leaves the store.
func (s *Store) IsMember(ctx context.Context, phone string) (bool, error) {
	keys := PhoneKeys(phone)
	if len(keys) == 0 {
		return false, nil
	}
	if ten := keys[len(keys)-1]; len(ten) == 10 {
		keys = append(keys, "91"+ten)
	}
	var yes bool
	err := s.system().row(ctx, `SELECT EXISTS (SELECT 1 FROM shop_members WHERE (phone = ANY($1) OR wa_phone = ANY($1)) AND removed_at IS NULL)`, keys).Scan(&yes)
	return yes, err
}

// ErrMemberPhone is a number of the shop's own owner or helper. Kaya reads its messages as the
// shop's, so it cannot also be one of the shop's customers.
var ErrMemberPhone = errors.New("this number is a member of the shop")

// ErrBadPhone is a number too short to be anyone's.
var ErrBadPhone = errors.New("not a phone number")

// SharedPhoneError is a number already saved for another customer of the shop, as Name.
type SharedPhoneError struct{ Name string }

func (e *SharedPhoneError) Error() string { return "this number is already saved for " + e.Name }

// LastFour shows a saved number as …0002, the most of it the shop's pages and replies show.
func LastFour(phone string) string {
	d := []rune(strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone))
	if len(d) < 4 {
		return ""
	}
	return "…" + string(d[len(d)-4:])
}

func samePhone(a, b string) bool {
	for _, x := range PhoneKeys(a) {
		if slices.Contains(PhoneKeys(b), x) {
			return true
		}
	}
	return a == b
}

// SetCustomerPhone saves phone as the customer's number, or clears it when phone is "", and logs
// it as memberID's change with only the last four digits. A new number has not replied yet, and
// gets neither the reminders approved for the old one nor a reminder question still waiting on
// this customer, since the owner saw the old number's digits. A number already saved for another
// customer of the shop is refused with a *SharedPhoneError naming that customer. check marks a
// number the owner has not seen yet, picked from the phone's contacts: Kaya shows it and asks once
// before the first reminder goes to it. changed is false when the number stays the same.
func (s *Store) SetCustomerPhone(ctx context.Context, shopID, customerID int64, phone string, check bool, memberID *int64) (changed bool, err error) {
	err = s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		var name, old string
		err := tx.QueryRow(ctx, `SELECT name, COALESCE(phone, '') FROM customers WHERE id = $2 AND shop_id = $1 FOR UPDATE`,
			shopID, customerID).Scan(&name, &old)
		if err != nil {
			return found(err)
		}
		if phone != "" {
			if err := checkPhone(ctx, tx, shopID, phone); err != nil {
				return err
			}
		}
		if samePhone(old, phone) {
			return nil
		}
		if phone != "" {
			var other string
			err := tx.QueryRow(ctx, `SELECT name FROM customers WHERE shop_id = $1 AND id <> $2 AND `+phoneKey("phone")+` = ANY($3)
ORDER BY id LIMIT 1`, shopID, customerID, mobileKeys(phone)).Scan(&other)
			if err == nil {
				return &SharedPhoneError{Name: other}
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		changed = true
		if _, err := tx.Exec(ctx, `UPDATE customers SET phone = NULLIF($3, ''), replied_at = NULL, phone_check = $4 AND $3 <> '' WHERE id = $2 AND shop_id = $1`,
			shopID, customerID, phone, check); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE reminders SET status = CASE WHEN $3 = '' THEN 'no_phone' ELSE 'expired' END
WHERE shop_id = $1 AND customer_id = $2 AND status = 'approved'`, shopID, customerID, phone); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM pending WHERE shop_id = $1 AND kind = 'send_reminders'
  AND payload->'customers' @> jsonb_build_array($2::bigint)`, shopID, customerID); err != nil {
			return err
		}
		summary := "Number hataya: " + name
		if phone != "" {
			summary = "Number save kiya: " + name + " (" + LastFour(phone) + ")"
		}
		_, err = tx.Exec(ctx, `
INSERT INTO actions (shop_id, kind, summary, ref_table, ref_id, member_id) VALUES ($1, 'customer', $2, 'customers', $3, `+memberOf("$1", "$4")+`)`,
			shopID, summary, customerID, memberID)
		return err
	})
	return changed, err
}

// mobileKeys are PhoneKeys with the 91 form of ten digits too, so 98… and 9198… are one number.
func mobileKeys(phone string) []string {
	keys := PhoneKeys(phone)
	if len(keys) > 0 {
		if ten := keys[len(keys)-1]; len(ten) == 10 {
			keys = append(keys, "91"+ten)
		}
	}
	return keys
}

// checkPhone refuses a number too short to be anyone's, and one of the shop's own members.
func checkPhone(ctx context.Context, tx pgx.Tx, shopID int64, phone string) error {
	keys := mobileKeys(phone)
	if len(keys) == 0 {
		return ErrBadPhone
	}
	var member bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shop_members WHERE shop_id = $1 AND removed_at IS NULL
  AND phone NOT LIKE '`+WebPhonePrefix+`%' AND `+phoneKey("phone")+` = ANY($2))`, shopID, keys).Scan(&member); err != nil {
		return err
	}
	if member {
		return ErrMemberPhone
	}
	return nil
}

// PhoneSeen records that the owner said haan to a reminder showing the customers' numbers, so
// Kaya no longer asks about them first.
func (s *Store) PhoneSeen(ctx context.Context, shopID int64, customerIDs []int64) error {
	_, err := s.shop(shopID).exec(ctx, `UPDATE customers SET phone_check = FALSE WHERE shop_id = $1 AND id = ANY($2) AND phone_check`, shopID, customerIDs)
	return err
}

// NoPhone is a khata with no number: what the owner's app needs to look it up in the contacts.
type NoPhone struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
}

// CustomersWithoutPhone lists the shop's khatas that have no number, oldest first.
func (s *Store) CustomersWithoutPhone(ctx context.Context, shopID int64) ([]NoPhone, error) {
	return query(ctx, s.shop(shopID), `SELECT id, name, aliases FROM customers
WHERE shop_id = $1 AND COALESCE(phone, '') = '' ORDER BY id`, []any{shopID}, func(r pgx.CollectableRow) (NoPhone, error) {
		var c NoPhone
		err := r.Scan(&c.ID, &c.Name, &c.Aliases)
		return c, err
	})
}
