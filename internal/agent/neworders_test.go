package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// newShop moves the rig to a set-up shop of its own with no products and no distributors, like a
// real one on its first day.
func (r *rig) newShop() {
	r.t.Helper()
	ctx := context.Background()
	sh, err := r.st.CreateShop(ctx, "919800000301")
	if err != nil {
		r.t.Fatal(err)
	}
	if err := r.st.FinishOnboarding(ctx, sh.ID, "Naya Kirana", "Verma ji", "hi"); err != nil {
		r.t.Fatal(err)
	}
	if err := r.st.StartTrial(ctx, sh.ID); err != nil {
		r.t.Fatal(err)
	}
	r.shop = sh.ID
}

func (r *rig) product(name string) *store.Product {
	r.t.Helper()
	ps, err := r.st.Products(context.Background(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	for i := range ps {
		if ps[i].Name == name {
			return &ps[i]
		}
	}
	return nil
}

func (r *rig) distributor(name string) *store.Distributor {
	r.t.Helper()
	ds, err := r.st.Distributors(context.Background(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	for i := range ds {
		if ds[i].Name == name {
			return &ds[i]
		}
	}
	return nil
}

func (r *rig) awaited() []store.Awaited {
	r.t.Helper()
	aw, err := r.st.AwaitedGoods(context.Background(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	return aw
}

func (r *rig) stock(name string) float64 {
	r.t.Helper()
	p := r.product(name)
	if p == nil {
		r.t.Fatalf("no product %s", name)
	}
	return p.Stock
}

func TestANewShopOrdersNewGoodsFromANewDistributor(t *testing.T) {
	r := newRig(t)
	r.newShop()
	r.sender.setConnected(true)
	rep := r.expect("धनजय को 10 किलो आटे का ओर्डर भीज दो।", "🆕 Aata नया सामान है, स्टॉक में जोड़ दिया।")
	contains(t, "the reply", rep.Text, "🆕 Dhanajay नए डिस्ट्रीब्यूटर हैं", "🔗 अब से Aata Dhanajay से मंगवाया जाएगा।", "📱 Dhanajay का नंबर भेजिए")
	if strings.Contains(rep.Text, "कौन सा सामान") {
		t.Fatalf("asked which item when one was named: %q", rep.Text)
	}
	checkSpeakable(t, rep)
	p := r.product("Aata")
	if p == nil || p.Stock != 0 || p.Unit != "kilo" || p.ReorderQty != 10 || p.DistributorName != "Dhanajay" {
		t.Fatalf("the new item: %+v", p)
	}
	if r.pending() != string(pendSupplierPhone) || len(r.sender.messages()) != 0 || len(r.orders()) != 0 {
		t.Fatalf("pending %q, sent %v, orders %v", r.pending(), r.sender.messages(), r.orders())
	}

	r.expect("12345", "ये नंबर सही नहीं लगा")
	if r.pending() != string(pendSupplierPhone) {
		t.Fatalf("a wrong number dropped the question: %q", r.pending())
	}
	rep = r.expect("98000 00311", "✅ Dhanajay का नंबर सेव कर लिया।")
	contains(t, "the reply", rep.Text, "Dhanajay को 10 kilo Aata का ऑर्डर भेजूँ?")
	if strings.Contains(rep.Text, "स्टॉक खत्म") {
		t.Fatalf("a new item was called out of stock: %q", rep.Text)
	}
	if d := r.distributor("Dhanajay"); d == nil || d.Phone != "919800000311" {
		t.Fatalf("the number was not saved: %+v", d)
	}
	r.expect("ok", "हाँ")
	if len(r.sender.messages()) != 0 || len(r.orders()) != 0 {
		t.Fatalf("an order went out without a yes: %v", r.sender.messages())
	}

	rep = r.expect("haan, bhej do", "Dhanajay को व्हाट्सऐप पर मिल गया")
	contains(t, "the reply", rep.Text, "📦 स्टॉक में अभी जोड़ दूँ (confirm), या pending रखूँ?")
	if got := r.sentTo("919800000311"); len(got) != 1 || !strings.Contains(got[0], "Aata: 10 kilo") {
		t.Fatalf("sent %v", got)
	}
	if len(rep.Options) != 2 || rep.Options[0] != "अभी जोड़ो" || rep.Options[1] != "पेंडिंग रखो" {
		t.Fatalf("options %v", rep.Options)
	}

	r.expect("pending rakho", "pending रखा")
	if r.stock("Aata") != 0 || len(r.awaited()) != 1 {
		t.Fatalf("keeping it pending changed stock to %v (awaited %v)", r.stock("Aata"), r.awaited())
	}
	r.expect("aaj ka hisaab sunao", "⏳ 1 ऑर्डर का माल pending है।")

	rep = r.expect("aata aa gaya", "Aata की 10 kilo जोड़ दी।")
	contains(t, "the reply", rep.Text, "📦 Dhanajay वाला ऑर्डर आ गया।")
	if r.stock("Aata") != 10 || len(r.awaited()) != 0 {
		t.Fatalf("stock %v, awaited %v", r.stock("Aata"), r.awaited())
	}
	r.expect("aata aa gaya", "Aata कितनी kilo?")
	if r.stock("Aata") != 10 {
		t.Fatalf("the goods were added twice: %v", r.stock("Aata"))
	}
	if strings.Contains(r.expect("aaj ka hisaab sunao", "आज का हिसाब").Text, "pending") {
		t.Fatal("the summary still says goods are pending")
	}
}

func TestTheModelsOrderForANewItemGoesTheSameWay(t *testing.T) {
	r := newRig(t)
	r.newShop()
	r.a.Parser = modelReads(nlu.Intent{Type: nlu.Reorder, Product: "Sugar", Distributor: "Dhananjay", Qty: 1, Unit: "kg", Lang: "en"})
	rep := r.expect("Can you order 1 kg of sugar for me from Dhananjay?", "🆕 Sugar is a new item, added to your stock.")
	contains(t, "the reply", rep.Text, "Send Dhananjay an order for 1 kg of Sugar?")
	r.a.Parser = modelReads(nlu.Intent{Type: nlu.Yes, Lang: "en"})
	r.expect("yes", "Order confirmed and ready for Dhananjay.")
	if o := r.orders(); len(o) != 1 || o[0].DistributorName != "Dhananjay" || o[0].Qty != 1 || o[0].Goods != store.GoodsAwaited {
		t.Fatalf("orders %+v", o)
	}
}

func TestAnItemWithNoDistributorAsksWhoSuppliesIt(t *testing.T) {
	r := newRig(t)
	r.newShop()
	rep := r.expect("5 kilo maida mangwa do", "🆕 Maida नया सामान है")
	contains(t, "the reply", rep.Text, "🤔 Maida किससे मंगवाते हैं? उनका नाम बताइए।")
	if r.pending() != string(pendAskSupplier) {
		t.Fatalf("pending %q", r.pending())
	}
	rep = r.expect("Ramu Traders se", "🆕 Ramu Traders नए डिस्ट्रीब्यूटर हैं")
	contains(t, "the reply", rep.Text, "Ramu Traders को 5 kilo Maida का ऑर्डर भेजूँ?")
	if p := r.product("Maida"); p == nil || p.DistributorName != "Ramu Traders" {
		t.Fatalf("Maida's distributor: %+v", p)
	}
	r.expect("nahi", "कैंसल कर दिया")
	if len(r.orders()) != 0 {
		t.Fatal("an order was saved after a no")
	}
	rep = r.expect("maida mangwa do", "Ramu Traders को 5 kilo Maida का ऑर्डर भेजूँ?")
	if strings.Contains(rep.Text, "🆕") {
		t.Fatalf("Maida or Ramu Traders was added twice: %q", rep.Text)
	}
	if ps, _ := r.st.Products(context.Background(), r.shop); len(ps) != 1 {
		t.Fatalf("products %+v", ps)
	}
}

func TestANamedDistributorGetsThisOrderOnly(t *testing.T) {
	r := newRig(t)
	rep := r.expect("Dhananjay ko 2 bori cheeni ka order bhej do", "Cheeni आम तौर पर Shree Balaji Agencies से आता है। ये ऑर्डर Dhananjay को जाएगा")
	contains(t, "the reply", rep.Text, "🆕 Dhananjay नए डिस्ट्रीब्यूटर हैं", "Dhananjay को 2 bori Cheeni का ऑर्डर भेजूँ?")
	r.expect("haan, bhej do", "Dhananjay के लिए तैयार है")
	if o := r.orders(); len(o) != 1 || o[0].DistributorName != "Dhananjay" {
		t.Fatalf("orders %+v", o)
	}
	if p := r.product("Cheeni"); p.DistributorName != "Shree Balaji Agencies" {
		t.Fatalf("Cheeni's saved distributor became %q", p.DistributorName)
	}
	r.expect("Gupta Traders ko 1 bori cheeni ka order bhej do", "ये ऑर्डर Gupta Traders को जाएगा")
	if r.distributor("Gupta Traders") == nil || len(r.mustDistributors()) != 4 {
		t.Fatalf("a saved distributor was added again: %+v", r.mustDistributors())
	}
}

func (r *rig) mustDistributors() []store.Distributor {
	r.t.Helper()
	ds, err := r.st.Distributors(context.Background(), r.shop)
	if err != nil {
		r.t.Fatal(err)
	}
	return ds
}

func TestASavedDistributorWithoutANumberIsAskedForOneAfterYes(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	r.expect("aata ka order bhej do", "📱 Gupta Traders का नंबर भेजिए")
	r.expect("9800000312", "Gupta Traders को 10 bori Aata का ऑर्डर भेजूँ?")
	r.expect("haan", "Gupta Traders को व्हाट्सऐप पर मिल गया")
	if len(r.sentTo("919800000312")) != 1 {
		t.Fatalf("sent %v", r.sender.messages())
	}

	r = newRig(t)
	r.expect("2 bori cheeni bik gayi", "ऑर्डर भेजूँ")
	r.sender.setConnected(true)
	r.expect("haan, bhej do", "📱 Shree Balaji Agencies का नंबर भेजिए")
	if len(r.sender.messages()) != 0 || len(r.orders()) != 0 {
		t.Fatal("sent before the number came")
	}
	r.expect("+91 98000 00313", "Shree Balaji Agencies को व्हाट्सऐप पर मिल गया")
	if len(r.sentTo("919800000313")) != 1 || len(r.orders()) != 1 {
		t.Fatalf("sent %v, orders %v", r.sender.messages(), r.orders())
	}
}

func TestOrderedGoodsAddedNowCountOnceAndUndoTakesThemBack(t *testing.T) {
	r := newRig(t)
	before := r.stock("Aata")
	r.expect("aata ka order bhej do", "Gupta Traders को 10 bori Aata का ऑर्डर भेजूँ?")
	r.expect("haan, bhej do", "📦")
	r.expect("abhi jodo", "Aata की 10 bori जोड़ दी।")
	if got := r.stock("Aata"); got != before+500 || len(r.awaited()) != 0 {
		t.Fatalf("stock %v (was %v), awaited %v", got, before, r.awaited())
	}
	r.expect("galat hai, hata do", "हटा दिया")
	if got := r.stock("Aata"); got != before || len(r.awaited()) != 1 {
		t.Fatalf("after undo: stock %v, awaited %v", got, r.awaited())
	}
	r.expect("saara pending maal aa gaya", "Aata की 10 bori जोड़ दी।")
	r.expect("saara pending maal aa gaya", "किसी ऑर्डर का माल बाकी नहीं है।")
	if got := r.stock("Aata"); got != before+500 {
		t.Fatalf("stock %v, want %v once", got, before+500)
	}
}

func TestGoodsThatCameShortConfirmTheOrderWithWhatCame(t *testing.T) {
	r := newRig(t)
	before := r.stock("Aata")
	r.expect("aata ka order bhej do", "ऑर्डर भेजूँ?")
	r.expect("haan, bhej do", "📦")
	r.expect("baad mein", "pending रखा")
	rep := r.expect("aata ki 8 bori aa gayi", "Aata की 8 bori जोड़ दी।")
	contains(t, "the reply", rep.Text, "Gupta Traders वाला ऑर्डर आ गया।", "ऑर्डर 10 bori का था।")
	if got := r.stock("Aata"); got != before+400 || len(r.awaited()) != 0 {
		t.Fatalf("stock %v (was %v), awaited %v", got, before, r.awaited())
	}
}

func TestTheStockTabConfirmsOrDropsAwaitedGoods(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	before := r.stock("Aata")
	r.expect("aata ka order bhej do", "ऑर्डर भेजूँ?")
	r.expect("haan, bhej do", "📦")
	r.expect("cheeni ka order bhej do", "ऑर्डर भेजूँ?")
	r.expect("haan, bhej do", "📦")
	aw := r.awaited()
	if len(aw) != 2 {
		t.Fatalf("awaited %+v", aw)
	}
	h := r.helper("919800000314")
	rep, err := r.a.Goods(ctx, r.shop, aw[0].ID, h, false)
	if err != nil || !rep.Saved || !strings.Contains(rep.Text, "Aata की 10 bori जोड़ दी") {
		t.Fatalf("a helper's came: %+v %v", rep, err)
	}
	if _, err := r.a.Goods(ctx, r.shop, aw[0].ID, nil, false); err == nil {
		t.Fatal("the same goods came twice")
	}
	if got := r.stock("Aata"); got != before+500 {
		t.Fatalf("stock %v", got)
	}
	cheeni := r.stock("Cheeni")
	if rep, err := r.a.Goods(ctx, r.shop, aw[1].ID, nil, true); err != nil || !strings.Contains(rep.Text, "स्टॉक नहीं बदला") {
		t.Fatalf("drop: %+v %v", rep, err)
	}
	if r.stock("Cheeni") != cheeni || len(r.awaited()) != 0 {
		t.Fatalf("dropping changed stock or kept waiting: %v %v", r.stock("Cheeni"), r.awaited())
	}
	other, _ := r.shopWithRamesh("919800000315", 100)
	if _, err := r.a.Goods(ctx, other.shop, aw[1].ID, nil, false); err == nil {
		t.Fatal("another shop confirmed these goods")
	}
	if msgs, _ := r.st.Messages(ctx, r.shop, 1); len(msgs) == 0 || !strings.Contains(msgs[0].Text, "स्टॉक नहीं बदला") {
		t.Fatalf("the chat does not show the drop: %+v", msgs)
	}
}

func TestNewGoodsThatCameAreAddedAndUnknownSoldGoodsAreNot(t *testing.T) {
	r := newRig(t)
	r.newShop()
	rep := r.expect("10 kilo besan aaya", "🆕 Besan नया सामान है, स्टॉक में जोड़ दिया।")
	contains(t, "the reply", rep.Text, "Besan की 10 kilo जोड़ दी। अब 10 kilo है।")
	if r.stock("Besan") != 10 {
		t.Fatalf("stock %v", r.stock("Besan"))
	}
	r.expect("galat hai, hata do", "हटा दिया")
	if p := r.product("Besan"); p == nil || p.Stock != 0 {
		t.Fatalf("after undo: %+v", p)
	}
	r.expect("2 packet maggi bik gaye", "🤔 Maggi आपके स्टॉक में नहीं है, इसलिए कुछ नहीं घटाया।")
	if r.product("Maggi") != nil {
		t.Fatal("goods sold that the shop never had were added")
	}
}

func TestOnlyNamelessOrdersAskWhichItem(t *testing.T) {
	r := newRig(t)
	r.newShop()
	rep := r.expect("order bhej do", "कौन सा सामान मंगवाना है?")
	contains(t, "the reply", rep.Text, "💬 ऐसे बोलिए")
	r.expect("10 kilo besan aaya", "🆕 Besan")
	r.expect("galat hai, hata do", "हटा दिया")
	rep = r.expect("order bhej do", "Besan का स्टॉक कम है, पर डिस्ट्रीब्यूटर सेव नहीं है।")
	if strings.Contains(rep.Text, "कौन सा सामान") {
		t.Fatalf("asked which item with Besan running low: %q", rep.Text)
	}
}

func TestOrderRepliesSpeakWithoutSymbols(t *testing.T) {
	for i, l := range []rich{rNewItem, rNewSupplier, rSupplierSet, rOtherSupplier, rAskSupplier, rAskPhone, rBadPhone, rAskOrderQty,
		rOrderHow, rLowNoSupplier, rNotKept, rNameItem, rGoodsAsk, rGoodsKept, rGoodsOf, rGoodsDiff, rNoAwaited, rAwaitedList, rGoodsWaiting, rGoodsDropped} {
		if text, _ := l.show.in("hi"); !hasDevanagari(text) {
			t.Errorf("line %d has no Devanagari for Hindi: %q", i, text)
		}
		for _, s := range []string{l.voice.hiSpeak, l.voice.en} {
			checkSpeakable(t, &Reply{Speak: s})
		}
	}
}

func TestPendingKindsForOrdersKeepTheirNames(t *testing.T) {
	for k, want := range map[pendingKind]string{pendAskSupplier: "ask_supplier", pendSupplierPhone: "supplier_phone", pendGoods: "goods_came"} {
		if q, known := k.asking(); string(k) != want || !known || q == "" {
			t.Errorf("%q: stored as %q, asks %q (known %v)", want, k, q, known)
		}
	}
}

func TestADistributorsNumberIsNeverTheShopsOwn(t *testing.T) {
	r := newRig(t)
	r.ownedBy("Sharma ji", "919800000317")
	r.sender.setConnected(true)
	r.expect("Dhananjay ko 2 bori cheeni ka order bhej do", "📱 Dhananjay का नंबर भेजिए या उनका कॉन्टैक्ट शेयर कीजिए।")
	r.expect("+91 98000 00317", "ये आपका या किसी हेल्पर का अपना नंबर है")
	if d := r.distributor("Dhananjay"); d.Phone != "" || r.pending() != string(pendSupplierPhone) {
		t.Fatalf("saved %q, pending %q", d.Phone, r.pending())
	}
	r.expect("+91-98000-00318", "Dhananjay को 2 bori Cheeni का ऑर्डर भेजूँ?")
	if d := r.distributor("Dhananjay"); d.Phone != "919800000318" {
		t.Fatalf("saved %q", d.Phone)
	}
}

// A new order sent while Kaya waits for a distributor's number is read as an order, not as a wrong
// number, and a number saved some other way meanwhile ends the question.
func TestANewOrderIsNotTakenForTheDistributorsNumber(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	r.expect("aata ka order bhej do", "📱 Gupta Traders का नंबर भेजिए")
	rep := r.expect("gupta traders ko 10 kilo aata ka order bhej do", "Gupta Traders")
	if strings.Contains(rep.Text, "सही नहीं") {
		t.Fatalf("a new order was read as a wrong number: %q", rep.Text)
	}
	r.expect("98000003", "ये नंबर सही नहीं लगा")
	r.expect("9800000314", "Gupta Traders को")

	r = newRig(t)
	r.sender.setConnected(true)
	r.expect("aata ka order bhej do", "📱 Gupta Traders का नंबर भेजिए")
	d := r.distributor("Gupta Traders")
	if err := r.st.SetPhone(context.Background(), r.shop, d.ID, "919800000315"); err != nil {
		t.Fatal(err)
	}
	rep = r.expect("gupta ji ko 10 kilo aata ka order bhejo", "ऑर्डर भेजूँ?")
	if strings.Contains(rep.Text, "नंबर") {
		t.Fatalf("asked for a number already saved: %q", rep.Text)
	}
	r.expect("haan, bhej do", "Gupta Traders को व्हाट्सऐप पर मिल गया")
	if len(r.sentTo("919800000315")) != 1 {
		t.Fatalf("sent %v", r.sender.messages())
	}
}

// A short "haa" heard unclearly while Kaya waits for a yes keeps the question and offers the buttons,
// in Hindi even in an English shop; it never sends the order on its own.
func TestAnUnclearShortYesKeepsTheQuestionAndOffersButtons(t *testing.T) {
	r := newRig(t)
	r.sender.setConnected(true)
	if err := r.st.SetPhone(context.Background(), r.shop, r.distributor("Gupta Traders").ID, "919800000316"); err != nil {
		t.Fatal(err)
	}
	r.expect("aata ka order bhej do", "Gupta Traders को 10 bori Aata का ऑर्डर भेजूँ?")
	rep, err := r.a.Handle(context.Background(), r.shop, Input{Text: "Haa", Lang: "en", STTConfidence: 0.2, Source: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "\"Haa\" सुना") || len(rep.Options) != 2 || len(r.orders()) != 0 {
		t.Fatalf("reply %q options %v orders %v", rep.Text, rep.Options, r.orders())
	}
	r.expect("haan, bhej do", "Gupta Traders को")
	if len(r.orders()) != 1 {
		t.Fatalf("orders %v", r.orders())
	}

	// With no question waiting it is the usual "say it again".
	rep, err = r.a.Handle(context.Background(), r.shop, Input{Text: "Haa", STTConfidence: 0.2, Source: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rep.Text, "सुना") || len(rep.Options) != 0 {
		t.Fatalf("no question: %q %v", rep.Text, rep.Options)
	}
}
