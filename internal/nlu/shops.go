package nlu

import (
	"slices"
	"strings"
)

// A shop is named by its whole name, or by its name without the words shop names end in ("Balaji"
// for "Balaji General Store"), never by a part that is only a common word ("Apna" of "Apna Kirana
// Store"). Names match word for word, not by spelling distance, so a customer's name is not read as
// a shop's.
var (
	shopWords    = set("dukaan dukan dukaane dukaanein dukaanon shop shops store stores")
	hindiPlural  = set("dukaane dukaanein dukaanon")
	shopNameEnds = set("store stores kirana kiryana dukaan shop general mart traders bhandar provision provisions supermarket center centre")
	tooCommon    = set("apna apni apne mera meri mere hamara hamari new nayi naya nai shree shri sri")
	shopAt       = set("mein me main men pe par")
	shopOf       = set("wali vali ki ka ke")
	switchVerbs  = set("chalo chalen chaliye chalte chalna jao jaiye jana switch kholo kholna open badlo badal badalna change")
	switchFill   = set("pe par mein me main men ki ka ke ko do de karo kar khata ab abhi ji please plz wali vali to on go")
	otherWords   = set("dusri dusra doosri doosra other second")
	createVerbs  = set("jodo jod joro add banao bana banani create register shuru start")
	summaryWords = set("hisab hisaab summary total kul")
	// cmdWords, with the verbs and fillers above, are all a command without a shop's name may say,
	// so a remark that only mentions a shop ("pados mein nayi dukaan khuli") is not a command.
	cmdWords = set("nayi nai naya new another ek aur a an the my all which kitni sab sabhi saari list dikhao batao show " +
		"meri mera mere apni apne hamari hamara hai hain karni karna kholni jodni jodna mujhe hume humein chahiye")
	pickWords = set("number nambar nam naam wali wala vali vala wale vale")

	newShopPhrases = []string{"nayi dukaan", "nai dukaan", "naya dukaan", "new dukaan", "new shop", "new store", "another shop", "another store",
		"ek aur dukaan", "aur ek dukaan", "dukaan jodo", "dukaan jod do", "dukaan add", "add dukaan", "add shop", "add a shop", "dukaan banao", "create shop", "register shop"}
	switchPhrases = []string{"dukaan badlo", "dukaan badal do", "dukaan change", "shop badlo", "change shop", "switch shop", "change store", "switch store", "change the shop", "switch the shop"}
	listPhrases   = []string{"kitni dukaan", "sab dukaan", "sabhi dukaan", "saari dukaan", "dukaan list", "dukaan dikhao", "my shops", "my stores", "list shops", "list my shops",
		"all shops", "all my shops", "show shops", "show my shops", "which shops"}
)

// ShopCmd is what a message says about the sender's shops.
type ShopCmd struct {
	Kind   string // NewShop, SwitchShop or ListShops; "" for anything else
	ShopID int64  // the shop named, 0 when none was or the name fits more than one
	At     bool   // the shop was named for this message ("Balaji mein Suresh ne 100 diye")
}

type shopSpan struct {
	id         int64
	start, end int // end is past the name and any words after it, up to "mein" or "pe"
	at         bool
	tie        bool
}

// ReadShopCommand reads "nayi dukaan jodo", "Balaji pe chalo", "dukaan badlo" and "meri dukaanein",
// and a message meant for one of shops ("Balaji mein Suresh ne 100 diye"). people are the open
// shop's customers: a part of a shop's name that is one of theirs ("Gupta" of "Gupta Kirana") is
// the customer, not the shop.
func ReadShopCommand(text string, shops, people []Candidate) ShopCmd {
	toks := Tokens(text)
	canon := make([]string, len(toks))
	for i, t := range toks {
		canon[i] = Canon(t)
	}
	if len(toks) == 0 {
		return ShopCmd{}
	}
	span := findShop(canon, shops, people)
	short := len(toks) <= 8 && countIn(canon, entryWords)+countIn(canon, moneyWords) == 0 &&
		!slices.ContainsFunc(Numbers(toks), func(n Number) bool { return n.Value > 1 })
	if span.id != 0 || span.tie {
		rest := slices.Concat(canon[:span.start], canon[span.end:])
		onlyFill := !slices.ContainsFunc(rest, func(w string) bool { return !switchVerbs[w] && !switchFill[w] && !shopWords[w] })
		switch {
		case onlyFill && countIn(rest, switchVerbs) > 0:
			return ShopCmd{Kind: SwitchShop, ShopID: span.id}
		case span.at && !onlyFill && span.id != 0:
			return ShopCmd{ShopID: span.id, At: true}
		}
		return ShopCmd{}
	}
	if !short || countIn(canon, shopWords) == 0 || countIn(canon, summaryWords) > 0 || !onlyCmdWords(canon) {
		return ShopCmd{}
	}
	other := countIn(canon, otherWords) > 0
	switch {
	case anyOf(canon, newShopPhrases...) || other && countIn(canon, createVerbs) > 0:
		return ShopCmd{Kind: NewShop}
	case other || anyOf(canon, switchPhrases...):
		return ShopCmd{Kind: SwitchShop}
	case countIn(canon, hindiPlural) > 0 || anyOf(canon, listPhrases...):
		return ShopCmd{Kind: ListShops}
	}
	return ShopCmd{}
}

// findShop finds the longest name of one of shops in canon. Two shops whose names match equally
// well are a tie, with no shop picked. A shortened name inside one of people's names is skipped,
// unless a word shop names end in follows it ("Gupta Kirana", "Gupta wali dukaan").
func findShop(canon []string, shops, people []Candidate) shopSpan {
	var best shopSpan
	bestLen := 0
	for _, c := range shops {
		names := shopNames(c.Name)
		for _, name := range names {
			for i := 0; i+len(name) <= len(canon); i++ {
				if !slices.Equal(canon[i:i+len(name)], name) {
					continue
				}
				if len(name) < len(names[0]) && !shopWordAfter(canon, i+len(name)) && inName(canon, i, i+len(name), people) {
					continue
				}
				switch {
				case len(name) > bestLen:
					best, bestLen = shopSpan{id: c.ID, start: i, end: i + len(name)}, len(name)
				case len(name) == bestLen && best.id != c.ID:
					best.tie, best.id = true, 0
				}
			}
		}
	}
	if bestLen == 0 {
		return shopSpan{}
	}
	end := best.end
	for shopWordAfter(canon, end) {
		end++
	}
	if end < len(canon) && shopAt[canon[end]] {
		best.at, end = true, end+1
	}
	best.end = end
	return best
}

// shopWordAfter is whether canon[i] is a word shop names end in, or "wali dukaan".
func shopWordAfter(canon []string, i int) bool {
	return i < len(canon) && (shopNameEnds[canon[i]] || shopOf[canon[i]] && i+1 < len(canon) && shopWords[canon[i+1]])
}

// inName is whether canon[start:end] is inside one of people's names or aliases, said in full.
func inName(canon []string, start, end int, people []Candidate) bool {
	for _, p := range people {
		for _, n := range append([]string{p.Name}, p.Aliases...) {
			var words []string
			for _, t := range Tokens(n) {
				words = append(words, Canon(t))
			}
			for i := max(0, end-len(words)); i <= start && i+len(words) <= len(canon); i++ {
				if len(words) > 0 && slices.Equal(canon[i:i+len(words)], words) {
					return true
				}
			}
		}
	}
	return false
}

// onlyCmdWords is whether every word is one a shop command without a shop's name may say.
func onlyCmdWords(canon []string) bool {
	return !slices.ContainsFunc(canon, func(w string) bool {
		return !cmdWords[w] && !switchVerbs[w] && !switchFill[w] && !createVerbs[w] && !otherWords[w] && !shopWords[w]
	})
}

// PickShop reads an answer to "which shop?" asked with shops numbered in this order: a shop's
// name, or its number ("2", "doosri wali"). It is 0 for anything else.
func PickShop(text string, shops []Candidate) int64 {
	toks := Tokens(text)
	canon := make([]string, len(toks))
	for i, t := range toks {
		canon[i] = Canon(t)
	}
	filler := func(w string) bool { return switchVerbs[w] || switchFill[w] || shopWords[w] || pickWords[w] }
	if span := findShop(canon, shops, nil); span.id != 0 {
		if !slices.ContainsFunc(slices.Concat(canon[:span.start], canon[span.end:]), func(w string) bool { return !filler(w) }) {
			return span.id
		}
		return 0
	}
	nums := Numbers(toks)
	if len(nums) != 1 || nums[0].Value != float64(int(nums[0].Value)) || nums[0].Value < 1 || int(nums[0].Value) > len(shops) {
		return 0
	}
	if slices.ContainsFunc(slices.Concat(canon[:nums[0].Start], canon[nums[0].End:]), func(w string) bool { return !filler(w) }) {
		return 0
	}
	return shops[int(nums[0].Value)-1].ID
}

// YesNo reads a short yes or no ("haan", "haan jodo", "nahi rehne do"). Adding a shop sends
// nothing outside the shop, so a bare "ok" counts as yes, as it does for a new khata.
func YesNo(text string) (yes, no bool) {
	toks := Tokens(text)
	canon := make([]string, len(toks))
	for i, t := range toks {
		canon[i] = Canon(t)
	}
	if len(toks) == 0 || len(toks) > 4 || len(Numbers(toks)) > 0 {
		return false, false
	}
	if countIn(canon, noWords) > 0 {
		return false, true
	}
	return countIn(canon, yesWords)+countIn(canon, ackWords) > 0, false
}

// shopNames is a shop's name as words, then shorter by the words names end in, longest first.
func shopNames(name string) [][]string {
	var words []string
	for _, t := range Tokens(name) {
		words = append(words, Canon(t))
	}
	var out [][]string
	for n := len(words); n > 0; n-- {
		w := words[:n]
		if n < len(words) && !shopNameEnds[words[n]] {
			break
		}
		if !slices.ContainsFunc(w, func(s string) bool { return !shopNameEnds[s] }) || n == 1 && tooCommon[w[0]] {
			continue
		}
		out = append(out, w)
	}
	if len(out) == 0 && len(words) > 1 {
		out = append(out, words)
	}
	return out
}

// knownShop is name when it is one of shops, as that shop is spelled there, else "".
func knownShop(name string, shops []Candidate) string {
	for _, s := range shops {
		if name != "" && strings.EqualFold(strings.TrimSpace(name), s.Name) {
			return s.Name
		}
	}
	return ""
}

// dropShopName takes the shop named for this message ("Balaji mein") out of the words, so the
// shop's name is never read as a customer's, and says which shop it was.
func dropShopName(toks, canon []string, shops, people []Candidate) ([]string, []string, string) {
	span := findShop(canon, shops, people)
	if !span.at {
		return toks, canon, ""
	}
	name := ""
	for _, s := range shops {
		if s.ID == span.id {
			name = s.Name
		}
	}
	return slices.Concat(toks[:span.start], toks[span.end:]), slices.Concat(canon[:span.start], canon[span.end:]), name
}
