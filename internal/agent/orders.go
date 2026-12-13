package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
	"github.com/dhananjay6561/kaya-dukaan/internal/units"
)

// Questions about an order or its goods, as kept in the pending row.
const (
	pendAskSupplier   pendingKind = "ask_supplier"
	pendSupplierPhone pendingKind = "supplier_phone"
	pendGoods         pendingKind = "goods_came"
)

// newUnit is the unit a new item is counted in when none was said.
const newUnit = "piece"

// notes are lines said before Kaya's question: what she added on her own.
type notes []rich

func (n notes) before(t *turn, r *Reply) *Reply {
	if len(n) == 0 {
		return r
	}
	all := n[0]
	for _, x := range n[1:] {
		all = all.then(x)
	}
	return sayRich(all, t.lang).and(r)
}

// newItemName is goods the shop does not keep, as they will be listed: "aate" heard in Devanagari
// is "Aate", "sugar" is "Sugar". "" for something that is no name.
func newItemName(said string) string {
	name := cleanName(said)
	if !plausibleName(name) {
		return ""
	}
	return name
}

// addItem adds goods the owner named to the shop's stock, counted in the unit said. The amount
// ordered or received becomes how much to reorder next time.
func (t *turn) addItem(ctx context.Context, name, unit string, qty float64) (*store.Product, bool, error) {
	unit = units.Say(unit)
	if unit == "" {
		unit = newUnit
	}
	var id int64
	var created bool
	err := t.a.Store.Atomic(ctx, t.shop.ID, func(ctx context.Context) error {
		var err error
		if id, created, err = t.a.Store.AddProduct(ctx, t.shop.ID, name, unit, qty); err != nil || !created {
			return err
		}
		return t.record(ctx, "stock", "Naya saamaan: "+name, "products", id)
	})
	if err != nil {
		return nil, false, err
	}
	if p := t.product(id); p != nil {
		return p, false, nil
	}
	t.data.products = append(t.data.products, store.Product{ID: id, Name: name, Aliases: []string{strings.ToLower(name)}, Unit: unit, ReorderQty: units.Round(qty), Packs: units.Packs{}})
	return &t.data.products[len(t.data.products)-1], created, nil
}

// supplier finds a distributor the owner named among the shop's, or adds it.
func (t *turn) supplier(ctx context.Context, name string) (*store.Distributor, bool, error) {
	cands := make([]nlu.Candidate, len(t.data.distributors))
	for i, d := range t.data.distributors {
		cands[i] = nlu.Candidate{ID: d.ID, Name: d.Name}
	}
	if m := nlu.FindNames(nlu.Tokens(name), cands); len(m) > 0 {
		if one, _ := nlu.Resolve(m); one != nil {
			return t.data.distributor(&one.ID), false, nil
		}
	}
	name = cleanName(name)
	if !plausibleName(name) {
		return nil, false, nil
	}
	var d store.Distributor
	var created bool
	err := t.a.Store.Atomic(ctx, t.shop.ID, func(ctx context.Context) error {
		var err error
		if d, created, err = t.a.Store.AddDistributor(ctx, t.shop.ID, name); err != nil || !created {
			return err
		}
		return t.record(ctx, "order", "Naya distributor: "+name, "distributors", d.ID)
	})
	if err != nil {
		return nil, false, err
	}
	if have := t.data.distributor(&d.ID); have != nil {
		return have, false, nil
	}
	t.data.distributors = append(t.data.distributors, d)
	return &t.data.distributors[len(t.data.distributors)-1], created, nil
}

// orderItem drafts an order for goods the owner named, from the distributor named or else the one
// saved for them. Goods and a distributor the shop does not have yet are added, and said so. A
// named distributor becomes the goods' own only when they have none; one that differs from the
// saved one gets this order alone.
func (t *turn) orderItem(ctx context.Context, said, from string, qty float64, unit string) (*Reply, error) {
	var n notes
	prod := t.findProduct(said)
	if prod == nil {
		name := newItemName(said)
		if name == "" {
			return sayRich(plain(lWhichProduct).then(rOrderHow), t.lang).with("ask", nil), nil
		}
		var created bool
		var err error
		if prod, created, err = t.addItem(ctx, name, unit, qty); err != nil {
			return nil, err
		}
		if created {
			n = append(n, rNewItem.f(prod.Name))
		}
	}
	dist := t.data.distributor(prod.DistributorID)
	if from != "" {
		named, created, err := t.supplier(ctx, from)
		if err != nil {
			return nil, err
		}
		if named != nil {
			if created {
				n = append(n, rNewSupplier.f(named.Name))
			}
			switch {
			case dist == nil:
				if _, err := t.a.Store.LinkDistributor(ctx, t.shop.ID, prod.ID, named.ID); err != nil {
					return nil, err
				}
				prod.DistributorID, prod.DistributorName = &named.ID, named.Name
				n = append(n, rSupplierSet.f(prod.Name, named.Name))
			case dist.ID != named.ID:
				n = append(n, rOtherSupplier.f(prod.Name, dist.Name, named.Name))
			}
			dist = named
		}
	}
	if dist == nil {
		pe := pendingEntry{ProductID: prod.ID, Qty: qty, Unit: unit, Said: t.text}
		if err := t.setPending(ctx, pendAskSupplier, pe); err != nil {
			return nil, err
		}
		return n.before(t, sayRich(rAskSupplier.f(prod.Name), t.lang).with("ask", nil)), nil
	}
	o := t.orderFor(prod, qty, unit)
	o.DistributorID, o.Distributor = dist.ID, dist.Name
	return t.askOrder(ctx, n, []pendingOrder{o}, len(n) > 0 && prod.Stock == 0)
}

// askOrder asks before anything is sent: first a distributor's missing number when WhatsApp can
// send it, then a quantity never said, then the order itself. fresh leaves out the stock line, for
// goods just added.
func (t *turn) askOrder(ctx context.Context, n notes, orders []pendingOrder, fresh bool) (*Reply, error) {
	if d := t.noNumber(orders); d != nil {
		pe := pendingEntry{Kind: "confirm", Orders: orders, Options: []pendingOpt{{ID: d.ID, Call: d.Name}}, Said: t.text}
		if err := t.setPending(ctx, pendSupplierPhone, pe); err != nil {
			return nil, err
		}
		return n.before(t, sayRich(rAskPhone.f(d.Name), t.lang).with("ask_phone", nil)), nil
	}
	if err := t.setPending(ctx, pendSendOrder, pendingEntry{Orders: orders, Said: t.text}); err != nil {
		return nil, err
	}
	if len(orders) == 1 && orders[0].Qty <= 0 {
		return n.before(t, sayRich(rAskOrderQty.f(orders[0].Distributor, orders[0].Product), t.lang).with("ask", nil)), nil
	}
	var r *Reply
	if len(orders) == 1 {
		o := orders[0]
		ask := lOrderAsk.fl(same(o.Distributor), amt(o.Qty, o.Unit, nil), same(o.Product))
		if p := t.product(o.ProductID); p != nil && !fresh {
			ask = t.stockStatus(p).join(ask)
		}
		r = t.say(ask)
	} else {
		r = t.say(t.lowList(orders))
	}
	return n.before(t, r.with("order_confirm", orders, "Haan, bhej do", "Nahi")), nil
}

// canSend reports whether an order can go out on WhatsApp now, so asking for a number helps.
func (t *turn) canSend() bool {
	return t.a.Sender != nil && t.a.Sender.Connected()
}

// noNumber is the first distributor of the orders that has no number, when one is needed to send.
func (t *turn) noNumber(orders []pendingOrder) *store.Distributor {
	if !t.canSend() {
		return nil
	}
	for _, o := range orders {
		if d := t.data.distributor(&o.DistributorID); d != nil && d.Phone == "" {
			return d
		}
	}
	return nil
}

// lowList asks to send orders for several goods running low.
func (t *turn) lowList(orders []pendingOrder) line {
	var hi, sp, en, dists []string
	seen := map[string]bool{}
	for _, o := range orders {
		p := t.product(o.ProductID)
		switch {
		case p != nil && p.Stock == 0:
			hi = append(hi, o.Product+" khatam")
			sp = append(sp, o.Product+" खत्म")
			en = append(en, o.Product+" out of stock")
		case p != nil:
			left := amt(p.Stock, p.Unit, p.Packs)
			hi = append(hi, o.Product+" sirf "+left.hi)
			sp = append(sp, o.Product+" सिर्फ़ "+left.hiSpeak)
			en = append(en, o.Product+" only "+left.en)
		}
		if !seen[o.Distributor] {
			seen[o.Distributor] = true
			dists = append(dists, o.Distributor)
		}
	}
	d := strings.Join(dists, ", ")
	return line{
		fmt.Sprintf(lLowStock.hi, strings.Join(hi, ", "), d),
		fmt.Sprintf(lLowStock.hiSpeak, strings.Join(sp, ", "), d),
		fmt.Sprintf(lLowStock.en, strings.Join(en, ", "), d),
	}
}

// supplierAnswer reads the name given to "Aata kisse mangwate hain?": "Dhananjay", "Dhananjay se",
// "DJ se mangwate hain", "unka naam Ramu hai".
func supplierAnswer(in *nlu.Intent, text string) string {
	if in.Distributor != "" {
		return in.Distributor
	}
	switch in.Type {
	case nlu.Unknown, nlu.Balance, nlu.Greeting, nlu.Reorder:
	default:
		return ""
	}
	if in.Customer != "" {
		return in.Customer
	}
	var name []string
	for _, w := range nlu.Tokens(text) {
		c := nlu.Canon(w)
		if answerStop[c] {
			if len(name) > 0 {
				break
			}
			continue
		}
		for _, r := range w {
			if r >= '0' && r <= '9' {
				return ""
			}
		}
		name = append(name, w)
	}
	if len(name) == 0 || len(name) > 3 {
		return ""
	}
	return strings.Join(name, " ")
}

var answerStop = map[string]bool{}

func init() {
	for _, w := range strings.Fields("se ko unka inka uska unke naam name is hai hain he mangvate mangwate mangate mangata mangvata from distributor supplier mera mere meri wo vo voh woh ji") {
		answerStop[nlu.Canon(w)] = true
	}
	delete(answerStop, nlu.Canon("ji"))
}

// supplierGiven goes on with the order once the owner names who supplies the goods.
func (t *turn) supplierGiven(ctx context.Context, pe pendingEntry) (*Reply, error) {
	name := supplierAnswer(t.intent, t.text)
	if name == "" {
		return nil, nil
	}
	prod := t.product(pe.ProductID)
	if err := t.a.Store.ClearPending(ctx, t.shop.ID); err != nil || prod == nil {
		return nil, err
	}
	return t.orderItem(ctx, prod.Name, name, pe.Qty, pe.Unit)
}

// phoneGiven saves the number the owner sent for a distributor, then asks to send the order, or
// sends it when the owner already said yes.
func (t *turn) phoneGiven(ctx context.Context, pe pendingEntry) (*Reply, error) {
	if len(pe.Options) == 0 {
		return nil, nil
	}
	d := t.data.distributor(&pe.Options[0].ID)
	if d == nil || d.Phone != "" {
		// Gone, or given a number some other way (the dashboard, or a later message): the question is
		// answered, and this message is read as itself.
		return nil, t.a.Store.ClearPending(ctx, t.shop.ID)
	}
	// Only a message that could be a number answers the question: one with no words ("12345"), or
	// with a long run of digits ("Gupta ji ka number 98000 00312"). "10 kilo aata bhejo" has digits
	// but is a new message, read as itself; the question is dropped as for any other reply.
	text := nlu.Translit(t.text)
	n := digits(text)
	if n == 0 || (n < minPhoneDigits && strings.ContainsFunc(text, unicode.IsLetter)) {
		return nil, nil
	}
	phone, ok := phoneIn(text)
	if !ok {
		return sayRich(rBadPhone.then(rAskPhone.f(pe.Options[0].Call)), t.lang).with("ask_phone", nil), nil
	}
	err := t.a.Store.SetPhone(ctx, t.shop.ID, d.ID, phone)
	switch {
	case errors.Is(err, store.ErrMemberPhone):
		return t.say(lPhoneIsMember.f(d.Name)).with("ask_phone", nil), nil
	case errors.Is(err, store.ErrNotFound):
		return nil, t.a.Store.ClearPending(ctx, t.shop.ID)
	case err != nil:
		return nil, err
	}
	d.Phone = phone
	if err := t.a.Store.ClearPending(ctx, t.shop.ID); err != nil {
		return nil, err
	}
	saved := notes{plain(lPhoneSaved.f(d.Name))}
	if pe.Kind == "send" {
		return t.sendOrders(ctx, saved, pe.Orders)
	}
	return t.askOrder(ctx, saved, pe.Orders, true)
}

// sendOrders places orders the owner said yes to, asking first for a number still missing.
func (t *turn) sendOrders(ctx context.Context, n notes, orders []pendingOrder) (*Reply, error) {
	if d := t.noNumber(orders); d != nil {
		pe := pendingEntry{Kind: "send", Orders: orders, Options: []pendingOpt{{ID: d.ID, Call: d.Name}}, Said: t.text}
		if err := t.setPending(ctx, pendSupplierPhone, pe); err != nil {
			return nil, err
		}
		return n.before(t, sayRich(rAskPhone.f(d.Name), t.lang).with("ask_phone", nil)), nil
	}
	r, err := t.placeOrders(ctx, orders)
	if err != nil {
		return nil, err
	}
	return n.before(t, r), nil
}

var (
	addNow  = map[string]bool{}
	keepFor = map[string]bool{}
)

func init() {
	for _, w := range strings.Fields("jodo joro jod jor jodna jorna jodiye joriye add confirm kanfarm kanferm conferm") {
		addNow[nlu.Canon(w)] = true
	}
	for _, w := range strings.Fields("pending pemding baad bad later rakho rakh rakhna rakhiye wait") {
		keepFor[nlu.Canon(w)] = true
	}
}

// goodsAnswer reads the answer to "add it to stock now, or keep it pending?". add and keep are both
// false for something else.
func goodsAnswer(in *nlu.Intent, text string) (add, keep bool) {
	if in.Type == nlu.No {
		return false, true
	}
	for _, w := range nlu.Tokens(text) {
		if keepFor[nlu.Canon(w)] {
			return false, true
		}
	}
	for _, w := range nlu.Tokens(text) {
		if addNow[nlu.Canon(w)] {
			return true, false
		}
	}
	return agrees(in), false
}

// goodsCame answers the question asked once orders were placed.
func (t *turn) goodsCame(ctx context.Context, pe pendingEntry) (*Reply, error) {
	add, keep := goodsAnswer(t.intent, t.text)
	if !add && !keep {
		return nil, nil
	}
	if err := t.a.Store.ClearPending(ctx, t.shop.ID); err != nil {
		return nil, err
	}
	if keep {
		name := ""
		if aw, err := t.awaited(ctx); err == nil {
			for _, a := range aw {
				if a.ID == pe.OrderIDs[0] {
					name = a.Product
				}
			}
		}
		if name == "" {
			name = "Maal"
		}
		return sayRich(rGoodsKept.shows(name), t.lang).with("goods_awaited", nil), nil
	}
	aw, err := t.awaited(ctx)
	if err != nil {
		return nil, err
	}
	var pick []store.Awaited
	for _, a := range aw {
		for _, id := range pe.OrderIDs {
			if a.ID == id {
				pick = append(pick, a)
			}
		}
	}
	if len(pick) == 0 {
		return sayRich(rNoAwaited, t.lang).with("stock", nil), nil
	}
	return t.receiveAll(ctx, pick)
}

func (t *turn) awaited(ctx context.Context) ([]store.Awaited, error) {
	return t.a.Store.AwaitedGoods(ctx, t.shop.ID)
}

// receive is "Dhananjay wala maal aa gaya" or "saara pending maal aa gaya". Goods named by item are
// that item's oldest order; by distributor, all of theirs; "saara" is everything awaited. With
// nothing named, a single awaited order is taken, and several are listed to pick from.
func (t *turn) receive(ctx context.Context) (*Reply, error) {
	in := t.intent
	aw, err := t.awaited(ctx)
	if err != nil {
		return nil, err
	}
	if len(aw) == 0 {
		return sayRich(rNoAwaited, t.lang).with("stock", nil), nil
	}
	var pick []store.Awaited
	switch {
	case in.Product != "":
		if p := t.findProduct(in.Product); p != nil {
			for _, a := range aw {
				if a.ProductID == p.ID {
					pick = append(pick, a)
					break
				}
			}
		}
	case in.Distributor != "":
		for _, a := range aw {
			if sameName(a.Distributor, in.Distributor) {
				pick = append(pick, a)
			}
		}
	case in.All || len(aw) == 1:
		pick = aw
	}
	if len(pick) == 0 {
		return t.awaitedList(aw), nil
	}
	return t.receiveAll(ctx, pick)
}

func sameName(a, b string) bool {
	m := nlu.FindNames(nlu.Tokens(b), []nlu.Candidate{{ID: 1, Name: a}})
	return strings.EqualFold(a, b) || len(m) > 0
}

func (t *turn) awaitedList(aw []store.Awaited) *Reply {
	var parts []string
	for _, a := range aw {
		parts = append(parts, fmt.Sprintf("%s %s %s (%s)", units.Num(a.Qty), units.Say(a.Unit), a.Product, a.Distributor))
	}
	return sayRich(rAwaitedList.shows(strings.Join(parts, ", "), aw[0].Distributor), t.lang).with("goods_awaited", aw)
}

// receiveAll adds each order's goods to stock as said for it. A size Kaya has to ask about stops
// there, and the rest stay awaited.
func (t *turn) receiveAll(ctx context.Context, aw []store.Awaited) (*Reply, error) {
	var out *Reply
	for _, a := range aw {
		r, err := t.receiveOne(ctx, a, 0, "")
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = r
		} else {
			out = out.and(r)
		}
		if !r.Saved {
			break
		}
	}
	return out, nil
}

func (t *turn) receiveOne(ctx context.Context, a store.Awaited, qty float64, unit string) (*Reply, error) {
	if qty <= 0 {
		qty, unit = a.Qty, a.Unit
	}
	id := a.ID
	t.target = &id
	defer func() { t.target = nil }()
	t.intent = &nlu.Intent{Type: nlu.StockIn, Product: a.Product, Qty: qty, Unit: unit, Lang: t.intent.Lang}
	return t.moveStock(ctx)
}

// awaitedFor is the order a stock line for prod fills: the one asked for, or the oldest awaited
// for prod, from the distributor named if one was.
func (t *turn) awaitedFor(ctx context.Context, prod *store.Product, from string) (*store.Awaited, error) {
	aw, err := t.awaited(ctx)
	if err != nil {
		return nil, err
	}
	for i, a := range aw {
		switch {
		case t.target != nil:
			if a.ID == *t.target {
				return &aw[i], nil
			}
		case a.ProductID == prod.ID && (from == "" || sameName(a.Distributor, from)):
			return &aw[i], nil
		}
	}
	return nil, nil
}

// askGoods follows placed orders with the question whether their goods go into stock now.
func (t *turn) askGoods(ctx context.Context, r *Reply, ids []int64) (*Reply, error) {
	if len(ids) == 0 || t.member.IsHelper() {
		return r, nil
	}
	if err := t.setPending(ctx, pendGoods, pendingEntry{OrderIDs: ids, Said: t.text}); err != nil {
		return nil, err
	}
	card := r.Card
	r = r.and(sayRich(rGoodsAsk, t.lang))
	r.Card, r.Options = card, []string{"Abhi jodo", "Pending rakho"}
	return r, nil
}

// Goods confirms that an awaited order's goods came, or stops waiting for them, from the
// dashboard's stock tab. Owners and helpers may, as both write stock.
func (a *Agent) Goods(ctx context.Context, shopID, orderID int64, m *store.Member, drop bool) (*Reply, error) {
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
	if m, err = a.member(ctx, shopID, m); err != nil {
		return nil, err
	}
	data, err := a.load(ctx, shopID)
	if err != nil {
		return nil, err
	}
	t := turn{a: a, shop: shop, data: data, in: Input{Source: "web", Member: m}, intent: &nlu.Intent{Type: nlu.Receive}, lang: shop.Lang, member: m}
	aw, err := t.awaited(ctx)
	if err != nil {
		return nil, err
	}
	var got *store.Awaited
	for i := range aw {
		if aw[i].ID == orderID {
			got = &aw[i]
		}
	}
	if got == nil {
		return nil, store.ErrNotFound
	}
	var r *Reply
	if drop {
		err = a.Store.Atomic(ctx, shopID, func(ctx context.Context) error {
			if err := a.Store.DropGoods(ctx, shopID, orderID); err != nil {
				return err
			}
			return t.record(ctx, "stock", fmt.Sprintf("Maal ka intezaar band: %s %s %s (%s)", units.Num(got.Qty), got.Unit, got.Product, got.Distributor), "", 0)
		})
		if err != nil {
			return nil, err
		}
		r = sayRich(rGoodsDropped.f(got.Product, got.Distributor), t.lang).with("stock", nil)
	} else if r, err = t.receiveOne(ctx, *got, 0, ""); err != nil {
		return nil, err
	}
	t.tag(r)
	a.finish(ctx, r)
	meta, _ := json.Marshal(map[string]any{"card": r.Card, "options": r.Options, "saved": r.Saved})
	if _, err := a.Store.AddMessage(ctx, shopID, store.Message{Role: "kaya", Text: r.Text, Speak: r.Speak, Lang: r.Lang, Source: "web", Meta: meta, MemberID: memberID(m)}); err != nil {
		return nil, err
	}
	a.changed(shopID)
	return r, nil
}

// minPhoneDigits is the fewest digits a message needs to be read as a mobile number someone typed,
// whole or nearly: a shorter run is a quantity or a price.
const minPhoneDigits = 7

// digits counts the ASCII digits in s.
func digits(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n++
		}
	}
	return n
}
