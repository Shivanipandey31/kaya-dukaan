package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dhananjay6561/kaya-dukaan/internal/billing"
	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// MaxShops is how many shops one number may own.
const MaxShops = 5

// shopAskKey keeps Kaya's last question about a number's shops (add one? which one?) until the
// number answers it, for shopAskFor. It is kept with the number, not a shop, because the answer
// can open another shop. Any other message drops it.
const (
	shopAskKey = "shops"
	shopAskFor = 10 * time.Minute
)

// Shop commands that only answer Kaya: yes or no to "add a new shop?", and no during the setup of
// an added shop.
const (
	addShop     = "add_shop"
	keepShops   = "keep_shops"
	dropNewShop = "drop_new_shop"
)

type shopAsk struct {
	Kind  string  `json:"kind"`            // nlu.NewShop or nlu.SwitchShop
	Shops []int64 `json:"shops,omitempty"` // for nlu.SwitchShop, the shops as numbered in the question
}

// ShopCommand handles a message about the sender's shops before it reaches one of them: "nayi
// dukaan jodo", "Balaji pe chalo", "meri dukaanein", or an answer to Kaya's question about them. A
// message meant for another of the shops ("Balaji mein Suresh ne 100 diye") switches the number to
// it and comes back as route, to be handled there, unless that shop is suspended. Both are nil for
// any other message. shops is the number's shops, active first; heard is the speech-to-text
// confidence of a voice note, -1 for typed text.
func (a *Agent) ShopCommand(ctx context.Context, phone, text string, heard float64, shops []store.Membership) (r *Reply, route *store.Membership, err error) {
	if len(shops) == 0 || len(shops) == 1 && !shops[0].Shop.Onboarded || heard >= 0 && heard < minHeard {
		return nil, nil, nil
	}
	active := shops[0]
	cmd, err := a.readShopCmd(ctx, phone, text, shops)
	if err != nil {
		return nil, nil, err
	}
	target := findShop(shops, cmd.ShopID)
	switch {
	case cmd.At && (target == nil || target.Shop.ID == active.Shop.ID || !target.Shop.Onboarded):
		return nil, nil, nil
	case cmd.At && target.Shop.Billing.Status != billing.Suspended:
		if err := a.Store.SetActive(ctx, phone, target.Shop.ID); err != nil {
			return nil, nil, err
		}
		return nil, target, nil
	case !cmd.At && cmd.Kind == "":
		return nil, nil, nil
	}
	lang := replyLang(active.Shop.Lang, text)
	if !a.allow(active.Shop.ID, time.Now()) {
		return say(lSlowDown, lang).with("limited", nil), nil, nil
	}
	in := active
	if cmd.At {
		r = say(lOtherShopOff.fl(shopName(target.Shop), shopName(active.Shop)), lang).with("shop_off", map[string]any{"shop": target.Shop.Name})
	} else if r, in, err = a.shopTurn(ctx, phone, cmd.Kind, target, shops, lang); err != nil {
		return nil, nil, err
	}
	a.finish(ctx, r)
	if err := a.keepTurn(ctx, in, text, r); err != nil {
		return nil, nil, err
	}
	return r, nil, nil
}

// readShopCmd reads a message about the number's shops: an answer to Kaya's last question about
// them, a no during the setup of an added shop, or a shop command.
func (a *Agent) readShopCmd(ctx context.Context, phone, text string, shops []store.Membership) (nlu.ShopCmd, error) {
	var ask shopAsk
	asked, err := a.Store.TakeContactState(ctx, phone, shopAskKey, &ask, "", nil, 0)
	if err != nil {
		return nlu.ShopCmd{}, err
	}
	yes, no := nlu.YesNo(text)
	switch {
	case asked && ask.Kind == nlu.NewShop && yes:
		return nlu.ShopCmd{Kind: addShop}, nil
	case asked && ask.Kind == nlu.NewShop && no:
		return nlu.ShopCmd{Kind: keepShops}, nil
	case asked && ask.Kind == nlu.SwitchShop:
		if id := nlu.PickShop(text, askedShops(ask.Shops, shops)); id != 0 {
			return nlu.ShopCmd{Kind: nlu.SwitchShop, ShopID: id}, nil
		}
	case no && newShopInSetup(shops):
		return nlu.ShopCmd{Kind: dropNewShop}, nil
	}
	var people []nlu.Candidate
	if len(shops) > 1 {
		list, err := a.Store.Customers(ctx, shops[0].Shop.ID)
		if err != nil {
			return nlu.ShopCmd{}, err
		}
		for _, c := range list {
			people = append(people, nlu.Candidate{ID: c.ID, Name: c.Name, Aliases: c.Aliases})
		}
	}
	return nlu.ReadShopCommand(text, shopCands(shops), people), nil
}

// shopTurn answers a shop command and says which shop's chat the answer belongs to.
func (a *Agent) shopTurn(ctx context.Context, phone, kind string, target *store.Membership, shops []store.Membership, lang string) (*Reply, store.Membership, error) {
	switch kind {
	case nlu.NewShop, addShop:
		return a.newShop(ctx, phone, shops, lang, kind == addShop)
	case keepShops:
		return say(lNoNewShop, lang).with("cancelled", nil), shops[0], nil
	case dropNewShop:
		return a.dropNewShop(ctx, phone, shops, lang)
	case nlu.SwitchShop:
		return a.switchShop(ctx, phone, target, shops, lang)
	}
	return a.listShops(shops, lang), shops[0], nil
}

// newShop opens another shop for the number once it said yes to "nayi dukaan jodun?", and the
// number's next messages set it up. It starts with the language and owner's name of a shop the
// number already owns, so setup only asks its name.
func (a *Agent) newShop(ctx context.Context, phone string, shops []store.Membership, lang string, confirmed bool) (*Reply, store.Membership, error) {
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
	if owned >= MaxShops {
		return say(lTooManyShops.f(MaxShops), lang).with("too_many_shops", nil), shops[0], nil
	}
	if !confirmed {
		if err := a.Store.SetContactState(ctx, phone, shopAskKey, shopAsk{Kind: nlu.NewShop}, shopAskFor); err != nil {
			return nil, shops[0], err
		}
		return say(lAskNewShop, lang).with("ask", nil), shops[0], nil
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
// With more, it asks which one, by name or number. Leaving an added shop before it has a name
// takes that shop back.
func (a *Agent) switchShop(ctx context.Context, phone string, target *store.Membership, shops []store.Membership, lang string) (*Reply, store.Membership, error) {
	active := shops[0]
	if target == nil {
		switch len(shops) {
		case 1:
			return say(lOnlyOneShop, lang).with("shops", nil), active, nil
		case 2:
			target = &shops[1]
		default:
			ask := shopAsk{Kind: nlu.SwitchShop}
			for _, m := range shops {
				ask.Shops = append(ask.Shops, m.Shop.ID)
			}
			if err := a.Store.SetContactState(ctx, phone, shopAskKey, ask, shopAskFor); err != nil {
				return nil, active, err
			}
			return say(lWhichShop.fl(shopList(shops, true)), lang).with("shops", nil), active, nil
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
	switched := say(lSwitched.fl(name), lang).with("switched", map[string]any{"shop": target.Shop.Name})
	if !newShopInSetup(shops) {
		return switched, *target, nil
	}
	l, dropped, err := a.dropUnnamed(ctx, phone, active, *target)
	if err != nil || !dropped {
		return switched, *target, err
	}
	return say(l, lang).with("switched", map[string]any{"shop": target.Shop.Name}), *target, nil
}

// dropNewShop answers a no during the setup of an added shop: the shop is taken back, and the
// number goes back to the shop it was in.
func (a *Agent) dropNewShop(ctx context.Context, phone string, shops []store.Membership, lang string) (*Reply, store.Membership, error) {
	back := shops[1]
	if err := a.Store.SetActive(ctx, phone, back.Shop.ID); err != nil {
		return nil, shops[0], err
	}
	l, dropped, err := a.dropUnnamed(ctx, phone, shops[0], back)
	if err != nil {
		return nil, back, err
	}
	if !dropped {
		l = lSwitched.fl(shopName(back.Shop))
	}
	return say(l, lang).with("switched", map[string]any{"shop": back.Shop.Name}), back, nil
}

// dropUnnamed deletes an added shop that has no name yet, and says so, with how many entries said
// during its setup were not written.
func (a *Agent) dropUnnamed(ctx context.Context, phone string, unnamed, back store.Membership) (line, bool, error) {
	held, err := a.heldInSetup(ctx, unnamed.Shop.ID)
	if err != nil {
		return line{}, false, err
	}
	dropped, err := a.Store.DropNewShop(ctx, phone, unnamed.Shop.ID)
	if err != nil || !dropped {
		return line{}, false, err
	}
	a.changed(unnamed.Shop.ID)
	l := lNewShopDropped.fl(shopName(back.Shop))
	if held > 0 {
		l = l.join(lHeldNotKept.f(held))
	}
	return l, true, nil
}

// newShopInSetup is whether the number's open shop is one it added and has not named yet.
func newShopInSetup(shops []store.Membership) bool {
	return len(shops) > 1 && shops[0].Member.IsOwner() && !shops[0].Shop.Onboarded && shops[0].Shop.Name == ""
}

// askedShops is the shops a "which shop?" question numbered, in that order, as the number still has them.
func askedShops(ids []int64, shops []store.Membership) []nlu.Candidate {
	var out []nlu.Candidate
	for _, id := range ids {
		if m := findShop(shops, id); m != nil {
			out = append(out, nlu.Candidate{ID: id, Name: m.Shop.Name})
		}
	}
	return out
}

func (a *Agent) listShops(shops []store.Membership, lang string) *Reply {
	if len(shops) == 1 {
		return say(lOnlyOneShop, lang).with("shops", nil)
	}
	return say(lShopsList.fl(shopList(shops, false), shopName(shops[0].Shop)), lang).with("shops", nil)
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
	phone := t.in.Phone
	if phone == "" {
		phone = t.member.Phone
	}
	r, in, err := t.a.shopTurn(ctx, phone, t.intent.Type, target, t.in.Shops, t.lang)
	if err != nil || in.Shop == nil || in.Shop.ID == t.shop.ID {
		return r, err
	}
	// The answer is about another shop, such as one just switched to: it goes in that shop's chat
	// too, so a shop still in setup knows Kaya has asked its name.
	return r, t.a.keepTurn(ctx, in, t.text, r)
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

// shopList names the shops in order, the active one first, numbered from 1 when asked.
func shopList(shops []store.Membership, numbered bool) line {
	var out line
	for i, m := range shops {
		n := shopName(m.Shop)
		if numbered {
			p := strconv.Itoa(i+1) + ". "
			n = line{p + n.hi, p + n.hiSpeak, p + n.en}
		}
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

// shopNameMax is the longest shop name, as setup on WhatsApp keeps it.
const shopNameMax = 60

var (
	ErrShopNameEmpty = errors.New("the shop needs a name")
	ErrShopNameLong  = fmt.Errorf("a shop's name can be at most %d letters", shopNameMax)
	ErrShopNameBad   = errors.New("a shop's name cannot have symbols like < > { } [ ] | or a link")
	ErrShopNameTaken = errors.New("another of this number's shops has this name")
)

// ShopName is a shop name typed on the dashboard with its spaces tidied, or why it is refused.
func ShopName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return "", ErrShopNameEmpty
	case utf8.RuneCountInString(name) > shopNameMax:
		return "", ErrShopNameLong
	case strings.IndexFunc(name, func(r rune) bool { return unicode.IsControl(r) || strings.ContainsRune("<>{}[]`\"\\|", r) }) >= 0,
		strings.Contains(strings.ToLower(name), "http"), strings.Contains(strings.ToLower(name), "www."):
		return "", ErrShopNameBad
	}
	return name, nil
}

// AddShop adds a shop named name for phone, signed in on the dashboard with shop open: the
// dashboard's "nayi dukaan jodo", which only asks the name. As on WhatsApp the number owns it even
// when it is only a helper elsewhere, may own MaxShops at most, and the shop starts with the
// language and owner's name of a shop the number owns (the open one when it is), or the open
// shop's language when it owns none. It keeps that shop's linked WhatsApp, so nothing new is
// linked. The number's WhatsApp is told how to switch to it, but stays in its active shop.
func (a *Agent) AddShop(ctx context.Context, phone string, open int64, name string) (*store.Shop, error) {
	name, err := ShopName(name)
	if err != nil {
		return nil, err
	}
	shops, err := a.Store.PhoneShops(ctx, phone)
	if err != nil {
		return nil, err
	}
	var from *store.Membership
	lang := ""
	for i, m := range shops {
		if sameShopName(m.Shop.Name, name) {
			return nil, ErrShopNameTaken
		}
		if m.Shop.ID == open {
			lang = m.Shop.Lang
		}
		if m.Member.IsOwner() && m.Shop.Onboarded && (from == nil || m.Shop.ID == open) {
			from = &shops[i]
		}
	}
	add := store.NamedShop{Name: name, Lang: lang}
	tell := phone
	if from != nil {
		add.Lang, add.OwnerName = from.Shop.Lang, from.Shop.OwnerName
		if from.Member.Phone == phone && from.Member.WAPhone != "" {
			add.WAPhone, tell = from.Member.WAPhone, from.Member.WAPhone
		}
	}
	sh, err := a.Store.AddNamedShop(ctx, phone, add, MaxShops)
	if err != nil {
		return nil, err
	}
	if err := a.Store.StartTrial(ctx, sh.ID); err != nil {
		return sh, err
	}
	a.changed(sh.ID)
	a.notify(ctx, sh.ID, tell, fmt.Sprintf(linkLine(shopAdded, sh.Lang), name))
	return a.Store.Shop(ctx, sh.ID)
}

func sameShopName(a, b string) bool {
	return a != "" && strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(b), " "))
}
