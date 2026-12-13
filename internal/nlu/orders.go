package nlu

import (
	"slices"
	"strings"
)

var (
	orderVerbs  = set("order ordar odar mangva mangwa manga mangao mangvao mangwao mangwana mangvana reorder bhej bhejo bhejdo bhijo bhij bhejiye send")
	goodsWords  = set("mal maal saman saaman samaan goods stock order orders pending")
	allWords    = set("sara saara sare saare sari saari sab sabhi all every")
	whoseWords  = set("vala wala vali wali vale wale ka ki ke se")
	notSupplier = set("mujhe hume humein hamein mera meri mere i me my we our please plz aap you can could kya")
)

func (c Context) distributorCands() []Candidate {
	cands := make([]Candidate, len(c.Distributors))
	for i, d := range c.Distributors {
		cands[i] = Candidate{ID: int64(i + 1), Name: d}
	}
	return cands
}

// orderSupplier is the distributor an order names: "Dhananjay" in "Dhananjay ko 10 kilo aata ka
// order bhej do", "DJ se aata mangwa do" or "order 1 kg sugar from Dhananjay". A distributor the
// shop has is matched by name; another is taken from the words before "ko" or "se", or after
// "from" or "to". Goods said just before the name ("10 kilo aata Dhananjay se") stay goods.
func orderSupplier(toks, canon []string, c Context, products []Match) (string, Match) {
	cands := c.distributorCands()
	if m := FindNames(toks, cands); len(m) > 0 {
		return m[0].Name, m[0]
	}
	if m := FindNames(withoutJi(toks), cands); len(m) > 0 {
		return m[0].Name, m[0]
	}
	inProduct := func(i int) bool {
		for _, p := range products {
			if i >= p.Start && i < p.End {
				return true
			}
		}
		return false
	}
	nameWord := func(i int) bool {
		t, cw := toks[i], canon[i]
		if honorifics[cw] {
			return true
		}
		return !isNumStr(t) && numberWords[cw] == 0 && !isUnit(t) && !notProduct[cw] && !fillerWords[cw] &&
			!orderVerbs[cw] && !orderOnly[cw] && !notSupplier[cw] && !goodsWords[cw] && !inProduct(i)
	}
	for i, cw := range canon {
		switch cw {
		case "ko", "se":
			start := i
			for start > 0 && i-start < 3 && nameWord(start-1) {
				start--
			}
			if start > 0 && isUnit(toks[start-1]) && start < i-1 {
				start++
			}
			if start < i && !honorifics[canon[start]] {
				return supplierName(toks, start, i)
			}
		case "from", "to":
			end := i + 1
			for end < len(toks) && end-i <= 3 && nameWord(end) {
				end++
			}
			if end > i+1 {
				return supplierName(toks, i+1, end)
			}
		}
	}
	return "", Match{}
}

// withoutJi drops a "ji" written joined to a name, "guptaji" for "gupta ji", so the name is found.
func withoutJi(toks []string) []string {
	out := make([]string, len(toks))
	for i, t := range toks {
		out[i] = t
		if b, ok := strings.CutSuffix(Canon(t), "ji"); ok && len([]rune(b)) >= 3 {
			out[i] = b
		}
	}
	return out
}

func supplierName(toks []string, start, end int) (string, Match) {
	words := strings.Fields(titleCase(strings.Join(toks[start:end], " ")))
	for i, w := range words {
		if i > 0 && honorifics[Canon(w)] {
			words[i] = strings.ToLower(w)
		}
	}
	return cleanField(strings.Join(words, " "), 40), Match{Start: start, End: end}
}

// orderedGoods is what an order names when it is not in the shop's list, with its quantity: "Aata",
// 10, "kilo" in "Dhananjay ko 10 kilo aate ka order bhej do", "Sugar", 1, "kg" in "can you order 1 kg
// of sugar for me?". It skips the distributor's name.
func orderedGoods(toks, canon []string, skip Match, devanagari bool) (name string, qty float64, unit string) {
	inSkip := func(i int) bool { return skip.End > 0 && i >= skip.Start && i < skip.End }
	goods := func(i int) bool {
		t, cw := toks[i], canon[i]
		return !inSkip(i) && !isNumStr(t) && numberWords[cw] == 0 && !isUnit(t) && !notProduct[cw] && !fillerWords[cw] &&
			!orderVerbs[cw] && !orderOnly[cw] && !notSupplier[cw] && !goodsWords[cw] && !honorifics[cw] && cw != "from" && cw != "to" && cw != "some"
	}
	run := func(from int) string {
		for from < len(toks) && (canon[from] == "of" || canon[from] == "ka" || canon[from] == "ki" || canon[from] == "ke") {
			from++
		}
		end := from
		for end < len(toks) && end-from < 3 && goods(end) {
			end++
		}
		if end == from {
			return ""
		}
		words := append([]string(nil), toks[from:end]...)
		// "आटे का" is the oblique of aata: heard before ka, ke or ki, the plain form is the name.
		if last := words[len(words)-1]; devanagari && end < len(toks) && (canon[end] == "ka" || canon[end] == "ke" || canon[end] == "ki") &&
			strings.HasSuffix(last, "e") && !strings.HasSuffix(last, "ee") && len(last) > 2 {
			words[len(words)-1] = strings.TrimSuffix(last, "e") + "a"
		}
		n, _ := productName(words, 0, len(words))
		return n
	}
	for _, n := range Numbers(toks) {
		if n.Unclear || n.Value <= 0 || inSkip(n.Start) {
			continue
		}
		qty = n.Value
		next := n.End
		if next < len(toks) && isUnit(toks[next]) {
			unit = toks[next]
			next++
		}
		if name = run(next); name != "" {
			return name, qty, unit
		}
		// "aate ki 10 bori": the goods come before the number.
		end := n.Start
		for end > 0 && (canon[end-1] == "ka" || canon[end-1] == "ki" || canon[end-1] == "ke") {
			end--
		}
		start := end
		for start > 0 && end-start < 3 && goods(start-1) {
			start--
		}
		if start < end {
			name, _ = productName(toks, start, end)
			return name, qty, unit
		}
		return "", qty, unit
	}
	for i := range toks {
		if goods(i) {
			return run(i), 0, ""
		}
	}
	return "", 0, ""
}

// GoodsNamed is the goods an order names: one of the shop's products by its name, or else the goods
// as said ("Mosambik" in "guptaji ko do kilo mosambik ka order de do"). It is "" when the message
// names no goods, only a quantity: "sirf 2 bori", "5 kar do".
func GoodsNamed(text string, c Context) string {
	toks := Tokens(text)
	canon := make([]string, len(toks))
	for i, t := range toks {
		canon[i] = Canon(t)
	}
	if len(toks) == 0 || qtyOnly(toks, canon, Match{}) {
		return ""
	}
	items, _ := FindItems(toks, c.Products, c.people(toks)...)
	if items = notKeywords(items, canon); len(items) > 0 {
		return items[0].Name
	}
	_, supplier := orderSupplier(toks, canon, c, nil)
	name, _, _ := orderedGoods(toks, canon, supplier, HasDevanagari(text))
	return name
}

// people are the distributors and customers the words name.
func (c Context) people(toks []string) []Match {
	return append(FindNames(withoutJi(toks), c.distributorCands()), FindNames(toks, c.Customers)...)
}

// spokenGoods keeps the model's product to what the message says. Goods the model put as one of the
// shop's products that the message only names with another word before it ("moong dal" read as
// Toor dal) become the goods as said, and an order with a quantity but no goods gets the goods it
// names.
func spokenGoods(in *Intent, text string, c Context) {
	switch in.Type {
	case Reorder, Stock, StockIn, StockOut, Receive, SetPack:
	default:
		return
	}
	if in.Product == "" {
		if in.Type == Reorder && in.Qty > 0 {
			in.Product = GoodsNamed(text, c)
		}
		return
	}
	toks := Tokens(text)
	items, others := FindItems(toks, c.Products, c.people(toks)...)
	for _, o := range others {
		if strings.EqualFold(o.Name, in.Product) && !slices.ContainsFunc(items, func(m Match) bool { return m.ID == o.ID }) {
			in.Product, _ = productName(toks, o.Start, o.End)
			return
		}
	}
}

// receiveSaid reads "Dhananjay wala maal aa gaya", "aata wala order aa gaya" or "saara pending maal aa
// gaya": goods that were ordered have come, without a quantity of their own.
func receiveSaid(toks, canon []string, c Context, products []Match) (Intent, bool) {
	in2, out := stockMoved(canon)
	if !in2 || out || unitQty(toks) || countIn(canon, goodsWords) == 0 {
		return Intent{}, false
	}
	in := Intent{Type: Receive, Confidence: 0.85}
	if len(products) > 0 {
		in.Product = products[0].Name
	}
	if m := FindNames(toks, c.distributorCands()); len(m) > 0 {
		in.Distributor = m[0].Name
	} else if in.Product == "" {
		for i, cw := range canon {
			if !whoseWords[cw] || i == 0 {
				continue
			}
			start := i
			for start > 0 && i-start < 3 && !goodsWords[canon[start-1]] && !allWords[canon[start-1]] && !notProduct[canon[start-1]] && !fillerWords[canon[start-1]] {
				start--
			}
			if start < i {
				in.Distributor, _ = supplierName(toks, start, i)
			}
			break
		}
	}
	in.All = in.Product == "" && in.Distributor == "" && countIn(canon, allWords) > 0
	return in, true
}
