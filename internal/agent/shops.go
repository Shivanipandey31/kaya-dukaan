package agent

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// maxShops is how many shops one number may own.
const maxShops = 5

// ShopCommand handles a message about the sender's shops before it reaches one of them: "nayi
// dukaan jodo", "Balaji pe chalo", "meri dukaanein". A message meant for another of the shops
// ("Balaji mein Suresh ne 100 diye") switches the number to it and comes back as route, to be
// handled there. Both are nil for any other message. shops is the number's shops, active first;
// heard is the speech-to-text confidence of a voice note, -1 for typed text.
func (a *Agent) ShopCommand(ctx context.Context, phone, text string, heard float64, shops []store.Membership) (r *Reply, route *store.Membership, err error) {
	if len(shops) == 0 || len(shops) == 1 && !shops[0].Shop.Onboarded || heard >= 0 && heard < minHeard {
		return nil, nil, nil
	}
	active := shops[0]
	cmd := nlu.ReadShopCommand(text, shopCands(shops))
	target := findShop(shops, cmd.ShopID)
	if cmd.At {
		if target == nil || target.Shop.ID == active.Shop.ID || !active.Shop.Onboarded {
			return nil, nil, nil
		}
		if err := a.Store.SetActive(ctx, phone, target.Shop.ID); err != nil {
			return nil, nil, err
		}
		return nil, target, nil
	}
	// While a new shop is being set up, what the owner says is its name, unless they go to a shop by name.
	if cmd.Kind == "" || !active.Shop.Onboarded && (cmd.Kind != nlu.SwitchShop || target == nil) {
		return nil, nil, nil
	}
	lang := replyLang(active.Shop.Lang, text)
	if !a.allow(active.Shop.ID, time.Now()) {
		return say(lSlowDown, lang).with("limited", nil), nil, nil
	}
	r, in, err := a.shopTurn(ctx, phone, cmd.Kind, target, shops, lang)
	if err != nil {
		return nil, nil, err
	}
	a.finish(ctx, r)
	if err := a.keepTurn(ctx, in, text, r); err != nil {
		return nil, nil, err
	}
	return r, nil, nil
}

// shopTurn answers a shop command and says which shop's chat the answer belongs to.
func (a *Agent) shopTurn(ctx context.Context, phone, kind string, target *store.Membership, shops []store.Membership, lang string) (*Reply, store.Membership, error) {
	switch kind {
	case nlu.NewShop:
		return a.newShop(ctx, phone, shops, lang)
	case nlu.SwitchShop:
		return a.switchShop(ctx, phone, target, shops, lang)
	}
	return a.listShops(shops, lang), shops[0], nil
}

// newShop opens another shop for the number, which the number's next messages set up. It starts
// with the language and owner's name of a shop the number already owns, so setup only asks its name.
func (a *Agent) newShop(ctx context.Context, phone string, shops []store.Membership, lang string) (*Reply, store.Membership, error) {
	owned := 0
	shopLang, ownerName := lang, ""
	for _, m := range shops {
		if !m.Member.IsOwner() {
			continue
		}
		if !m.Shop.Onboarded {
			if err := a.Store.SetActive(ctx, phone, m.Shop.ID); err != nil {
				return nil, m, err
			}
			return say(lSetupPending, lang).with("ask", nil), m, nil
		}
		if owned == 0 {
			shopLang, ownerName = m.Shop.Lang, m.Shop.OwnerName
		}
		owned++
	}
	if owned >= maxShops {
		return say(lTooManyShops.f(maxShops), lang).with("too_many_shops", nil), shops[0], nil
	}
	sh, err := a.Store.AddShop(ctx, phone, shopLang, ownerName)
	if err != nil {
		return nil, shops[0], err
	}
	owner, err := a.Store.Owner(ctx, sh.ID)
	if err != nil {
		return nil, shops[0], err
	}
	return say(lNewShopName, lang).with("ask", nil), store.Membership{Shop: sh, Member: owner}, nil
}

// switchShop moves the number to target, or to its other shop when it has two and none was named.
func (a *Agent) switchShop(ctx context.Context, phone string, target *store.Membership, shops []store.Membership, lang string) (*Reply, store.Membership, error) {
	active := shops[0]
	if target == nil {
		switch len(shops) {
		case 1:
			return say(lOnlyOneShop, lang).with("shops", nil), active, nil
		case 2:
			target = &shops[1]
		default:
			return say(lWhichShop.fl(shopList(shops)), lang).with("shops", nil), active, nil
		}
	}
	name := shopName(target.Shop)
	if target.Shop.ID == active.Shop.ID {
		return say(lAlreadyIn.fl(name), lang).with("shops", nil), active, nil
	}
	if err := a.Store.SetActive(ctx, phone, target.Shop.ID); err != nil {
		return nil, active, err
	}
	if !target.Shop.Onboarded {
		return say(lSetupPending, lang).with("ask", nil), *target, nil
	}
	return say(lSwitched.fl(name), lang).with("switched", map[string]any{"shop": target.Shop.Name}), *target, nil
}

func (a *Agent) listShops(shops []store.Membership, lang string) *Reply {
	if len(shops) == 1 {
		return say(lOnlyOneShop, lang).with("shops", nil)
	}
	return say(lShopsList.fl(shopList(shops), shopName(shops[0].Shop)), lang).with("shops", nil)
}

// keepTurn writes a shop command and Kaya's answer to the chat of the shop the answer is about.
func (a *Agent) keepTurn(ctx context.Context, in store.Membership, said string, r *Reply) error {
	who := memberID(in.Member)
	if _, err := a.Store.AddMessage(ctx, in.Shop.ID, store.Message{Role: "owner", Text: said, Lang: r.Lang, Source: "whatsapp", MemberID: who}); err != nil {
		return err
	}
	meta, _ := json.Marshal(map[string]any{"card": r.Card})
	if _, err := a.Store.AddMessage(ctx, in.Shop.ID, store.Message{Role: "kaya", Text: r.Text, Speak: r.Speak, Lang: r.Lang, Source: "whatsapp", Meta: meta, MemberID: who}); err != nil {
		return err
	}
	a.changed(in.Shop.ID)
	return nil
}

// shopIntent answers a shop command the model found in a message to a shop. On the dashboard there
// is no number, and the shop is picked at the top.
func (t *turn) shopIntent(ctx context.Context) (*Reply, error) {
	if len(t.in.Shops) == 0 || t.member == nil {
		return t.say(lShopsOnPhone).with("shops", nil), nil
	}
	var target *store.Membership
	for i, m := range t.in.Shops {
		if t.intent.Shop != "" && strings.EqualFold(m.Shop.Name, t.intent.Shop) {
			target = &t.in.Shops[i]
		}
	}
	r, _, err := t.a.shopTurn(ctx, t.member.Phone, t.intent.Type, target, t.in.Shops, t.lang)
	return r, err
}

// otherShop is the sender's other shop that a message names, when it reached this shop anyway, so
// an entry is never written into the wrong shop's khata.
func (t *turn) otherShop() string {
	if t.intent.Shop == "" || strings.EqualFold(t.intent.Shop, t.shop.Name) {
		return ""
	}
	switch t.intent.Type {
	case nlu.NewShop, nlu.SwitchShop, nlu.ListShops:
		return ""
	}
	for _, m := range t.in.Shops {
		if strings.EqualFold(m.Shop.Name, t.intent.Shop) {
			return m.Shop.Name
		}
	}
	return ""
}

// Label is the shop's name in bold, put before every WhatsApp reply to a number with more than one
// shop, so the owner always sees which khata a reply is about.
func Label(shop *store.Shop, lang string) string {
	text, _ := shopName(shop).in(lang)
	return "*[" + text + "]*"
}

// Labelled is text with the shop's label before it, when phone belongs to more than one shop.
func (a *Agent) Labelled(ctx context.Context, phone string, shop *store.Shop, text, lang string) (string, error) {
	shops, err := a.Store.PhoneShops(ctx, phone)
	if err != nil || len(shops) < 2 {
		return text, err
	}
	return Label(shop, lang) + " " + text, nil
}

func shopName(shop *store.Shop) line {
	if shop.Name == "" {
		return lUnnamedShop
	}
	return line{shop.Name, shop.Name, shop.Name}
}

// shopList names the shops in order, the active one first.
func shopList(shops []store.Membership) line {
	var out line
	for i, m := range shops {
		n := shopName(m.Shop)
		if i > 0 {
			out = line{out.hi + ", ", out.hiSpeak + ", ", out.en + ", "}
		}
		out = line{out.hi + n.hi, out.hiSpeak + n.hiSpeak, out.en + n.en}
	}
	return out
}

func shopCands(shops []store.Membership) []nlu.Candidate {
	var out []nlu.Candidate
	for _, m := range shops {
		if m.Shop.Name != "" {
			out = append(out, nlu.Candidate{ID: m.Shop.ID, Name: m.Shop.Name})
		}
	}
	return out
}

func findShop(shops []store.Membership, id int64) *store.Membership {
	for i := range shops {
		if id != 0 && shops[i].Shop.ID == id {
			return &shops[i]
		}
	}
	return nil
}
