package agent

import (
	"context"
	"errors"
	"regexp"

	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// phoneRe finds a number written in a message, with spaces, dashes or a +91 in it.
var phoneRe = regexp.MustCompile(`\+?\d[\d\s-]{8,16}\d`)

// phoneIn is the Indian mobile number in text, as the owner typed it or as a shared contact card
// gives it.
func phoneIn(text string) (string, bool) {
	for _, m := range phoneRe.FindAllString(text, -1) {
		if p, ok := SignupPhone(m); ok {
			return p, true
		}
	}
	return "", false
}

// shownNumber is how a reminder question shows where it goes: ", 98xxxx12" for a number from the
// phone's contacts that Kaya has not sent to yet, else the last four digits. Shown, never spoken.
func shownNumber(c store.Customer) string {
	if c.PhoneCheck {
		return ", " + store.MaskPhone(c.Phone)
	}
	return lastFour(c.Phone)
}

// askPhone asks the owner for a customer's number, after lead, and waits for it.
func (t *turn) askPhone(ctx context.Context, cust *store.Customer, call string, lead line) (*Reply, error) {
	if err := t.setPending(ctx, pendAskPhone, pendingEntry{Customers: []int64{cust.ID}, Said: t.text}); err != nil {
		return nil, err
	}
	return t.say(lead.join(lAskPhone.f(call))).with("ask_phone", nil), nil
}

// savePhone saves the number the owner sent for a customer, then asks before the reminder goes.
// The owner wrote or shared it, so it needs no second look.
func (t *turn) savePhone(ctx context.Context, id int64, phone string, clear func() error) (*Reply, error) {
	c := t.data.customer(id)
	if c == nil {
		return nil, clear()
	}
	_, err := t.a.Store.SetCustomerPhone(ctx, t.shop.ID, id, phone, false, t.memberID())
	var taken *store.SharedPhoneError
	switch {
	case errors.As(err, &taken):
		return t.say(lPhoneTaken.f(taken.Name, c.Name)).with("ask_phone", nil), nil
	case errors.Is(err, store.ErrMemberPhone):
		return t.say(lPhoneIsMember.f(c.Name)).with("ask_phone", nil), nil
	case errors.Is(err, store.ErrNotFound):
		return nil, clear()
	case err != nil:
		return nil, err
	}
	if err := clear(); err != nil {
		return nil, err
	}
	c.Phone, c.PhoneCheck = phone, false
	r, err := t.askRemind(ctx, c, c.Name)
	if err != nil {
		return nil, err
	}
	saved := t.say(lPhoneSaved.f(c.Name))
	saved.Saved = true
	return saved.and(r), nil
}
