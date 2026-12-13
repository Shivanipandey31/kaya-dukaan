package agent

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/dhananjay6561/kaya-dukaan/internal/billing"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// Proposal is a number the app found in the phone's contacts (or the owner typed) for a customer
// or distributor Kaya could not message. Contact is the name it is saved under on the phone, ""
// when typed. Nothing is saved until the owner says haan.
type Proposal struct {
	Kind    string
	ID      int64
	Phone   string
	Contact string
	Member  *store.Member
	Lang    string
}

// ErrOwnerOnly is a helper proposing a number: like sending reminders and orders, only the owner can.
var ErrOwnerOnly = errors.New("only the owner can do this")

// ProposePhone asks the owner, in the shop's chat, whether to save p's number and send what could
// not go: "Contacts mein Ramesh Kumar mila. Isi number par Ramesh ko reminder bhejun? (…7890)".
// The haan is read like any other, so a wrong match is caught before anything is saved or sent.
func (a *Agent) ProposePhone(ctx context.Context, shopID int64, p Proposal) (*Reply, error) {
	ctx, unlock, err := a.lockShop(ctx, shopID)
	if err != nil {
		return nil, err
	}
	defer unlock()
	shop, err := a.Store.Shop(ctx, shopID)
	if err != nil {
		return nil, err
	}
	if shop == nil {
		return nil, store.ErrNotFound
	}
	if p.Member, err = a.member(ctx, shopID, p.Member); err != nil {
		return nil, err
	}
	if p.Member.IsHelper() {
		return nil, ErrOwnerOnly
	}
	lang := inputLang(p.Lang, shop.Lang)
	var r *Reply
	switch {
	case shop.Billing.Status == billing.Suspended:
		r = suspendedLine(lang)
	case shop.Paused:
		r = say(lIsPaused, lang).with("paused", nil)
	default:
		pe := pendingEntry{Kind: p.Kind, Phone: p.Phone, Contact: p.Contact}
		switch p.Kind {
		case store.KindCustomer:
			c, err := a.Store.Customer(ctx, shopID, p.ID)
			if err != nil {
				return nil, err
			}
			pe.CustomerID, pe.Name = c.ID, c.Name
		case store.KindDistributor:
			d, err := a.distributorOf(ctx, shopID, p.ID)
			if err != nil {
				return nil, err
			}
			pe.Distributor, pe.Name = d.ID, d.Name
		default:
			return nil, store.ErrNotFound
		}
		shared, err := a.Store.CheckPhone(ctx, shopID, p.Kind, p.ID, p.Phone)
		if err != nil {
			return nil, err
		}
		pe.Shared = shared
		if err := a.Store.SetPending(ctx, shopID, string(pendConfirmPhone), pe, memberID(p.Member)); err != nil {
			return nil, err
		}
		t := turn{a: a, shop: shop, lang: lang, member: p.Member}
		r = t.askPhone(pe)
	}
	a.finish(ctx, r)
	keep := store.Message{Role: "kaya", Text: r.Text, Speak: r.Speak, Lang: r.Lang, Source: "app", MemberID: memberID(p.Member)}
	keep.Meta, _ = json.Marshal(map[string]any{"card": r.Card, "options": r.Options})
	if _, err := a.Store.AddMessage(ctx, shopID, keep); err != nil {
		return nil, err
	}
	a.changed(shopID)
	return r, nil
}

func (a *Agent) distributorOf(ctx context.Context, shopID, id int64) (*store.Distributor, error) {
	list, err := a.Store.Distributors(ctx, shopID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, store.ErrNotFound
}

// askPhone is the question for a proposed number, warning when someone else has it too.
func (t *turn) askPhone(pe pendingEntry) *Reply {
	var l line
	switch {
	case pe.Contact != "" && pe.Kind == store.KindDistributor:
		l = lProposeOrder.f(pe.Contact, pe.Name)
	case pe.Contact != "":
		l = lProposeRemind.f(pe.Contact, pe.Name)
	case pe.Kind == store.KindDistributor:
		l = lTypedOrder.f(pe.Name)
	default:
		l = lTypedRemind.f(pe.Name)
	}
	if pe.Shared != "" {
		l = lPhoneShared.f(pe.Shared).join(l)
	}
	r := t.say(l)
	r.Text += endsIn(pe.Phone)
	return r.with("confirm_phone", map[string]any{"kind": pe.Kind, "name": pe.Name, "contact": pe.Contact, "phone": store.LastFour(pe.Phone)}, "Haan", "Nahi")
}

// savePhone saves the number the owner said haan to, then sends what could not go before: the
// customer's reminder, or the distributor's orders of the last day that were never sent.
func (t *turn) savePhone(ctx context.Context, pe pendingEntry) (*Reply, error) {
	var err error
	if pe.Kind == store.KindDistributor {
		err = t.a.Store.SetDistributorPhoneByID(ctx, t.shop.ID, pe.Distributor, pe.Phone, t.memberID())
	} else {
		_, err = t.a.Store.SetCustomerPhone(ctx, t.shop.ID, pe.CustomerID, pe.Phone, true, t.memberID())
	}
	if errors.Is(err, store.ErrMemberPhone) || errors.Is(err, store.ErrBadPhone) {
		return t.say(lPhoneIsMember.f(pe.Name)).with("phone", nil), nil
	}
	if err != nil {
		return nil, err
	}
	saved := t.say(lPhoneSaved.f(pe.Name))
	saved.Saved = true
	if pe.Kind == store.KindDistributor {
		next, err := t.sendUnsentOrders(ctx, pe)
		if err != nil || next == nil {
			return saved, err
		}
		return saved.and(next), nil
	}
	if t.data, err = t.a.load(ctx, t.shop.ID); err != nil {
		return nil, err
	}
	next, err := t.sendReminders(ctx, []int64{pe.CustomerID})
	if err != nil {
		return nil, err
	}
	return saved.and(next), nil
}

func (t *turn) sendUnsentOrders(ctx context.Context, pe pendingEntry) (*Reply, error) {
	orders, err := t.a.Store.UnsentOrders(ctx, t.shop.ID, pe.Distributor)
	if err != nil {
		return nil, err
	}
	if len(orders) == 0 {
		return nil, nil
	}
	if t.a.Sender == nil || !t.a.Sender.Connected() {
		return t.say(lOrderSaved.f(pe.Name)), nil
	}
	sent := map[string]bool{}
	for _, o := range orders {
		if !sent[o.Message] {
			if err := t.a.Sender.SendText(ctx, pe.Phone, o.Message); err != nil {
				t.a.Log.Warn("order send failed", "err", err)
				return t.say(lOrderSaved.f(pe.Name)), nil
			}
			sent[o.Message] = true
		}
		if err := t.a.Store.SetOrderStatus(ctx, t.shop.ID, o.ID, store.OrderSent); err != nil {
			t.a.Log.Warn("order sent but not marked", "order", o.ID, "err", err)
		}
	}
	return t.say(lOrderSent.f(pe.Name)), nil
}
