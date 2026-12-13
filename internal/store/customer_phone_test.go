package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestSetCustomerPhoneSavesChangesAndClears(t *testing.T) {
	st, pool, a, _ := twoShops(t)
	ctx := context.Background()
	var cust, owner int64
	if err := pool.QueryRow(ctx, `SELECT id FROM customers WHERE shop_id = $1`, a).Scan(&cust); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM shop_members WHERE shop_id = $1 AND role = 'owner'`, a).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	read := func() (phone string, replied bool, reminder, pending string) {
		t.Helper()
		err := pool.QueryRow(ctx, `SELECT COALESCE(c.phone, ''), c.replied_at IS NOT NULL,
  (SELECT status FROM reminders r WHERE r.customer_id = c.id ORDER BY id DESC LIMIT 1),
  COALESCE((SELECT kind FROM pending p WHERE p.shop_id = c.shop_id), '')
FROM customers c WHERE c.id = $1`, cust).Scan(&phone, &replied, &reminder, &pending)
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	lastAction := func() (summary string, by *int64) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT summary, member_id FROM actions WHERE shop_id = $1 ORDER BY id DESC LIMIT 1`, a).Scan(&summary, &by); err != nil {
			t.Fatal(err)
		}
		return
	}

	if _, err := pool.Exec(ctx, `UPDATE customers SET replied_at = now() WHERE id = $1`, cust); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPending(ctx, a, "send_reminders", map[string]any{"customers": []int64{cust}}, nil); err != nil {
		t.Fatal(err)
	}
	changed, err := st.SetCustomerPhone(ctx, a, cust, "919800000002", false, &owner)
	if err != nil || !changed {
		t.Fatalf("saving a number: %v %v", changed, err)
	}
	phone, replied, reminder, pending := read()
	if phone != "919800000002" || replied || reminder != ReminderExpired || pending != "" {
		t.Fatalf("after saving: phone %q replied %v reminder %s pending %q", phone, replied, reminder, pending)
	}
	if summary, by := lastAction(); summary != "Number save kiya: Ramesh (…0002)" || by == nil || *by != owner {
		t.Fatalf("logged %q by %v", summary, by)
	}

	if changed, err := st.SetCustomerPhone(ctx, a, cust, "919800000002", false, &owner); err != nil || changed {
		t.Fatalf("saving the same number again: %v %v", changed, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE customers SET phone = '98000 00002', replied_at = now() WHERE id = $1`, cust); err != nil {
		t.Fatal(err)
	}
	if changed, err := st.SetCustomerPhone(ctx, a, cust, "919800000002", false, &owner); err != nil || changed {
		t.Fatalf("the same number saved without 91: %v %v", changed, err)
	}
	if _, replied, _, _ := read(); !replied {
		t.Fatal("the same number lost its reply")
	}

	if _, err := st.CreateReminder(ctx, a, cust, 100, "please pay", ReminderApproved); err != nil {
		t.Fatal(err)
	}
	if changed, err := st.SetCustomerPhone(ctx, a, cust, "", false, nil); err != nil || !changed {
		t.Fatalf("clearing: %v %v", changed, err)
	}
	if phone, _, reminder, _ := read(); phone != "" || reminder != ReminderNoPhone {
		t.Fatalf("after clearing: phone %q reminder %s", phone, reminder)
	}
	if summary, _ := lastAction(); summary != "Number hataya: Ramesh" {
		t.Fatalf("logged %q", summary)
	}
	var logged int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM actions WHERE summary LIKE '%9800000002%'`).Scan(&logged); err != nil || logged != 0 {
		t.Fatalf("%d actions hold the whole number (%v)", logged, err)
	}
}

func TestSetCustomerPhoneRefusesMembersAndOtherShops(t *testing.T) {
	st, pool, a, b := twoShops(t)
	ctx := context.Background()
	var mine, theirs int64
	if err := pool.QueryRow(ctx, `SELECT id FROM customers WHERE shop_id = $1`, a).Scan(&mine); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM customers WHERE shop_id = $1`, b).Scan(&theirs); err != nil {
		t.Fatal(err)
	}
	for _, phone := range []string{"911111111111", "1111111111"} {
		if _, err := st.SetCustomerPhone(ctx, a, mine, phone, false, nil); !errors.Is(err, ErrMemberPhone) {
			t.Errorf("the owner's own number %s: %v", phone, err)
		}
	}
	if _, err := st.SetCustomerPhone(ctx, a, mine, "12", false, nil); !errors.Is(err, ErrBadPhone) {
		t.Errorf("a number too short: %v", err)
	}
	if _, err := st.SetCustomerPhone(ctx, a, mine, "922222222222", false, nil); err != nil {
		t.Errorf("another shop's owner may be this shop's customer: %v", err)
	}
	if _, err := st.SetCustomerPhone(ctx, a, theirs, "919800000002", false, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another shop's customer: %v", err)
	}
	var phone string
	if err := pool.QueryRow(ctx, `SELECT COALESCE(phone, '') FROM customers WHERE id = $1`, theirs).Scan(&phone); err != nil || phone != "" {
		t.Fatalf("another shop's customer got %q (%v)", phone, err)
	}
}

func TestACustomersNumberShowsOnlyItsLastFourDigits(t *testing.T) {
	raw, err := json.Marshal(Customer{ID: 1, Name: "Ramesh", Phone: "919800000002"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "98000") || !strings.Contains(string(raw), `"phone":"…0002"`) {
		t.Fatalf("customer JSON: %s", raw)
	}
	if raw, _ := json.Marshal(Customer{ID: 1, Name: "Ramesh"}); strings.Contains(string(raw), "phone") {
		t.Fatalf("a customer without a number: %s", raw)
	}
}

func TestANumberOnAnotherKhataIsRefusedWithItsName(t *testing.T) {
	st, pool, a, b := twoShops(t)
	ctx := context.Background()
	var ramesh, theirs int64
	if err := pool.QueryRow(ctx, `SELECT id FROM customers WHERE shop_id = $1`, a).Scan(&ramesh); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM customers WHERE shop_id = $1`, b).Scan(&theirs); err != nil {
		t.Fatal(err)
	}
	suresh, err := st.CreateCustomer(ctx, a, "Suresh", []string{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetCustomerPhone(ctx, b, theirs, "919800000002", false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetCustomerPhone(ctx, a, ramesh, "919800000002", false, nil); err != nil {
		t.Fatalf("another shop's customer with the same number: %v", err)
	}
	var shared *SharedPhoneError
	for _, phone := range []string{"919800000002", "9800000002"} {
		for _, check := range []bool{false, true} {
			if _, err := st.SetCustomerPhone(ctx, a, suresh, phone, check, nil); !errors.As(err, &shared) || shared.Name != "Ramesh" {
				t.Fatalf("%s for a second customer (check %v): %v", phone, check, err)
			}
		}
	}
	if c, _ := st.Customer(ctx, a, suresh); c.Phone != "" {
		t.Fatalf("saved %q on a second khata", c.Phone)
	}
	if c, _ := st.Customer(ctx, a, ramesh); c.Phone != "919800000002" {
		t.Fatalf("the first customer lost the number: %q", c.Phone)
	}
}

func TestANumberFromContactsIsCheckedOnceAndTheListShowsOnlyKhatasWithoutOne(t *testing.T) {
	st, _, a, b := twoShops(t)
	ctx := context.Background()
	list, err := st.CustomersWithoutPhone(ctx, a)
	if err != nil || len(list) != 1 {
		t.Fatalf("khatas without a number: %v %v", list, err)
	}
	ramesh := list[0].ID
	suresh, err := st.CreateCustomer(ctx, a, "Suresh", []string{"suresh bhai"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetCustomerPhone(ctx, a, ramesh, "919800000002", true, nil); err != nil {
		t.Fatal(err)
	}
	list, err = st.CustomersWithoutPhone(ctx, a)
	if err != nil || len(list) != 1 || list[0].ID != suresh || list[0].Name != "Suresh" || len(list[0].Aliases) != 1 {
		t.Fatalf("after saving Ramesh's number: %+v %v", list, err)
	}
	if theirs, _ := st.CustomersWithoutPhone(ctx, b); len(theirs) != 1 || theirs[0].Name == "Suresh" {
		t.Fatalf("another shop's list: %+v", theirs)
	}
	if c, _ := st.Customer(ctx, a, ramesh); !c.PhoneCheck {
		t.Fatal("a number from contacts is not marked to be checked")
	}
	if err := st.PhoneSeen(ctx, b, []int64{ramesh}); err != nil {
		t.Fatal(err)
	}
	if c, _ := st.Customer(ctx, a, ramesh); !c.PhoneCheck {
		t.Fatal("another shop marked the number seen")
	}
	if err := st.PhoneSeen(ctx, a, []int64{ramesh}); err != nil {
		t.Fatal(err)
	}
	if c, _ := st.Customer(ctx, a, ramesh); c.PhoneCheck {
		t.Fatal("still to be checked after the owner's haan")
	}
	if _, err := st.SetCustomerPhone(ctx, a, ramesh, "919800000003", false, nil); err != nil {
		t.Fatal(err)
	}
	if c, _ := st.Customer(ctx, a, ramesh); c.PhoneCheck {
		t.Fatal("a number the owner sent on WhatsApp is to be checked")
	}
	if _, err := st.SetCustomerPhone(ctx, a, ramesh, "", true, nil); err != nil {
		t.Fatal(err)
	}
	if c, _ := st.Customer(ctx, a, ramesh); c.PhoneCheck || c.Phone != "" {
		t.Fatalf("a cleared number: %+v", c)
	}
}
