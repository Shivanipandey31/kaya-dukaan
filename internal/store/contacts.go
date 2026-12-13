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

// A number's reply counts as a contact's only while a shop has written to it recently.
const (
	ContactWindow = 30 * 24 * time.Hour
	FreshWindow   = 72 * time.Hour
)

// ContactRef is a shop's customer or distributor found by phone: which shop and which row, nothing
// more, since the lookup reads across shops.
type ContactRef struct {
	ShopID int64
	Kind   string
	ID     int64
	// Fresh is whether the shop sent this phone a reminder or an order within FreshWindow.
	Fresh bool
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
// reminder or an order within ContactWindow, the most recent first. Like MemberByPhone it reads
// across shops, so it runs as the system role, and it returns only ids.
func (s *Store) ContactsByPhone(ctx context.Context, phone string) ([]ContactRef, error) {
	keys := PhoneKeys(phone)
	if len(keys) == 0 {
		return nil, nil
	}
	return query(ctx, s.system(), `
SELECT shop_id, kind, id, last > now() - make_interval(secs => $3) FROM (
  SELECT c.shop_id, 'customer' AS kind, c.id,
         (SELECT max(r.sent_at) FROM reminders r WHERE r.customer_id = c.id AND r.shop_id = c.shop_id) AS last
  FROM customers c WHERE `+phoneKey("c.phone")+` = ANY($1)
  UNION ALL
  SELECT d.shop_id, 'distributor', d.id,
         (SELECT max(o.sent_at) FROM orders o WHERE o.distributor_id = d.id AND o.shop_id = d.shop_id)
  FROM distributors d WHERE `+phoneKey("d.phone")+` = ANY($1)
) x WHERE last > now() - make_interval(secs => $2)
ORDER BY last DESC, kind, shop_id, id`, []any{keys, ContactWindow.Seconds(), FreshWindow.Seconds()}, func(r pgx.CollectableRow) (ContactRef, error) {
		var c ContactRef
		err := r.Scan(&c.ShopID, &c.Kind, &c.ID, &c.Fresh)
		return c, err
	})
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
	err := s.system().row(ctx, `SELECT EXISTS (SELECT 1 FROM shop_members WHERE phone = ANY($1) AND removed_at IS NULL)`, keys).Scan(&yes)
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
// customer of the shop gets a *SharedPhoneError unless shared allows it. changed is false when the
// number stays the same.
func (s *Store) SetCustomerPhone(ctx context.Context, shopID, customerID int64, phone string, shared bool, memberID *int64) (changed bool, err error) {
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
		if phone != "" && !shared {
			var other string
			err := tx.QueryRow(ctx, `SELECT name FROM customers WHERE shop_id = $1 AND id <> $2 AND `+phoneKey("phone")+` = ANY($3)
ORDER BY id LIMIT 1`, shopID, customerID, PhoneKeys(phone)).Scan(&other)
			if err == nil {
				return &SharedPhoneError{Name: other}
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		changed = true
		if _, err := tx.Exec(ctx, `UPDATE customers SET phone = NULLIF($3, ''), replied_at = NULL WHERE id = $2 AND shop_id = $1`,
			shopID, customerID, phone); err != nil {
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

// checkPhone refuses a number too short to be anyone's, and one of the shop's own members.
func checkPhone(ctx context.Context, tx pgx.Tx, shopID int64, phone string) error {
	keys := PhoneKeys(phone)
	if len(keys) == 0 {
		return ErrBadPhone
	}
	if ten := keys[len(keys)-1]; len(ten) == 10 {
		keys = append(keys, "91"+ten)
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

// CheckPhone is checkPhone on its own, before Kaya asks the owner about a number, and also names
// the shop's other customer or distributor already saved with it ("" for none). kind and id are
// the contact the number is meant for.
func (s *Store) CheckPhone(ctx context.Context, shopID int64, kind string, id int64, phone string) (sharedWith string, err error) {
	err = s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		if err := checkPhone(ctx, tx, shopID, phone); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
SELECT name FROM (
  SELECT name, 'customer' AS kind, id FROM customers WHERE shop_id = $1 AND `+phoneKey("phone")+` = ANY($2)
  UNION ALL
  SELECT name, 'distributor', id FROM distributors WHERE shop_id = $1 AND `+phoneKey("phone")+` = ANY($2)
) x WHERE NOT (kind = $3 AND id = $4) ORDER BY kind, id LIMIT 1`, shopID, PhoneKeys(phone), kind, id).Scan(&sharedWith)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	})
	return sharedWith, err
}

// SetDistributorPhoneByID saves phone as the distributor's number and logs it with only its last
// four digits.
func (s *Store) SetDistributorPhoneByID(ctx context.Context, shopID, distributorID int64, phone string, memberID *int64) error {
	return s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		if err := checkPhone(ctx, tx, shopID, phone); err != nil {
			return err
		}
		var name string
		err := tx.QueryRow(ctx, `UPDATE distributors SET phone = $3 WHERE id = $2 AND shop_id = $1 RETURNING name`,
			shopID, distributorID, phone).Scan(&name)
		if err != nil {
			return found(err)
		}
		_, err = tx.Exec(ctx, `
INSERT INTO actions (shop_id, kind, summary, ref_table, ref_id, member_id) VALUES ($1, 'distributor', $2, 'distributors', $3, `+memberOf("$1", "$4")+`)`,
			shopID, "Number save kiya: "+name+" ("+LastFour(phone)+")", distributorID, memberID)
		return err
	})
}

// UnsentOrder is an order confirmed for a distributor that never went out.
type UnsentOrder struct {
	ID      int64
	Message string
}

// UnsentOrders lists the distributor's confirmed orders of the last day that were never sent or undone.
func (s *Store) UnsentOrders(ctx context.Context, shopID, distributorID int64) ([]UnsentOrder, error) {
	return query(ctx, s.shop(shopID), `SELECT id, message FROM orders
WHERE shop_id = $1 AND distributor_id = $2 AND status = 'confirmed' AND undone_at IS NULL AND created_at > now() - interval '1 day'
ORDER BY id`, []any{shopID, distributorID}, func(r pgx.CollectableRow) (UnsentOrder, error) {
		var o UnsentOrder
		err := r.Scan(&o.ID, &o.Message)
		return o, err
	})
}
