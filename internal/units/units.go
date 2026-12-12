// Package units turns a quantity said in one unit into a product's own unit, and says a quantity
// back the way a shopkeeper would: "1 bori 48 kilo", "डेढ़ kilo".
package units

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Packs is a product's own sizes: how many of its stock unit one of each unit holds. {"bori": 50}
// on a product counted in kilo is "1 bori = 50 kilo"; {"kg": 0.02} on one counted in bori is the same.
type Packs map[string]float64

var names = map[string]string{}

func init() {
	for canon, words := range map[string]string{
		"kg":      "kg kgs kilo kilos kilogram kilograms kila",
		"g":       "g gm gms gram grams gramme",
		"quintal": "quintal quintals kuintal qtl",
		"paav":    "paav pav paaw pao",
		"l":       "l ltr litre litres liter liters",
		"ml":      "ml millilitre milliliter",
		"dozen":   "dozen dozens darjan darjen dozan",
		"piece":   "piece pieces pc pcs nag",
		"bori":    "bori bora boriyan bag bags katta kattha kattah",
		"peti":    "peti petiyan carton cartons case",
		"dibba":   "dibba dibbe dabba dabbe box boxes",
		"packet":  "packet packets pack packs paket",
		"bottle":  "bottle bottles botal",
		"thaili":  "thaili thaila pouch",
	} {
		for _, w := range strings.Fields(words) {
			names[w] = canon
		}
	}
}

// Canon is the one name for a unit word ("kilo", "KG" -> "kg", "katta" -> "bori"), the word itself
// lower-cased when it is not a known unit, and "" for nothing said.
func Canon(word string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(word) {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	w := b.String()
	if c, ok := names[w]; ok {
		return c
	}
	return w
}

// fixed are the sizes that hold for every product: the unit they are measured in, and how many of it.
var fixed = map[string]struct {
	base string
	of   float64
}{
	"g": {"kg", 0.001}, "kg": {"kg", 1}, "paav": {"kg", 0.25}, "quintal": {"kg", 100},
	"ml": {"l", 0.001}, "l": {"l", 1},
	"piece": {"piece", 1}, "dozen": {"piece", 12},
}

func fixedRatio(from, to string) (float64, bool) {
	f, ok1 := fixed[from]
	t, ok2 := fixed[to]
	if !ok1 || !ok2 || f.base != t.base {
		return 0, false
	}
	return f.of / t.of, true
}

// Ratio is how many of unit to one of unit from is, for a product with these packs.
func Ratio(from, to string, packs Packs) (float64, bool) {
	f, t := Canon(from), Canon(to)
	if f == t {
		return 1, true
	}
	if r, ok := fixedRatio(f, t); ok {
		return r, true
	}
	if v, ok := packs[f]; ok && v > 0 {
		return v, true
	}
	keys := make([]string, 0, len(packs))
	for k := range packs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if r, ok := fixedRatio(f, k); ok && packs[k] > 0 {
			return r * packs[k], true
		}
	}
	return 0, false
}

// Learn adds "1 big holds n small" to a product's packs, where stock is the unit its stock is
// counted in: 1 bori = 50 kilo on a kilo product saves bori 50; on a bori product it saves kg 0.02.
// It returns a new map, and false when neither unit relates to the stock unit.
func Learn(big, small string, n float64, stock string, packs Packs) (Packs, bool) {
	big, small = Canon(big), Canon(small)
	if n <= 0 || big == "" || small == "" || big == small {
		return packs, false
	}
	out := Packs{}
	for k, v := range packs {
		out[k] = v
	}
	if r, ok := Ratio(small, stock, packs); ok {
		if big != Canon(stock) {
			out[big] = tidy(n * r)
		}
		return out, true
	}
	if r, ok := Ratio(big, stock, packs); ok {
		out[small] = tidy(r / n)
		return out, true
	}
	return packs, false
}

// tidy drops float noise, 50.00000000000001 to 50, without rounding a small pack size to zero.
func tidy(x float64) float64 {
	if r := Round(x); r != 0 && math.Abs(r-x) < 1e-9 {
		return r
	}
	return x
}

// Convert turns qty of unit from into the product's stock unit to. A quantity said with no unit is
// already in the stock unit. ok is false when nothing relates the two units.
func Convert(qty float64, from, to string, packs Packs) (float64, bool) {
	if strings.TrimSpace(from) == "" {
		return Round(qty), true
	}
	r, ok := Ratio(from, to, packs)
	if !ok {
		return 0, false
	}
	return Round(qty * r), true
}

// Round keeps three decimals, as the database does.
func Round(x float64) float64 {
	return math.Round(x*1000) / 1000
}

// Num writes a quantity with no trailing zeros: 2, 1.5, 0.25.
func Num(x float64) string {
	return strconv.FormatFloat(Round(x), 'f', -1, 64)
}

// rank orders units from loose to big, to know which way round to ask a pack size.
var rank = map[string]int{"g": 0, "ml": 0, "piece": 1, "kg": 2, "l": 2, "packet": 2, "bottle": 2, "dozen": 2, "paav": 1,
	"thaili": 3, "dibba": 3, "peti": 4, "bori": 5, "quintal": 5}

// Bigger says which of two units holds the other, for asking "1 bori mein kitne kilo?". Unknown units
// count as packs.
func Bigger(a, b string) bool {
	ra, ok := rank[Canon(a)]
	if !ok {
		ra = 3
	}
	rb, ok := rank[Canon(b)]
	if !ok {
		rb = 3
	}
	return ra >= rb
}

// Text is a quantity said the three ways a reply line is: Hinglish, Devanagari (also what is spoken)
// and English.
type Text struct{ Hi, HiSpeak, En string }

// Format says qty of unit back, using the product's biggest pack for the whole part: 98 kilo with a
// 50 kilo bori is "1 bori 48 kilo". With no packs it is just the amount: "1.5 kilo".
func Format(qty float64, unit string, packs Packs) Text {
	qty = Round(qty)
	if pack, size := biggest(packs); size > 1 && qty >= size {
		whole := math.Floor(qty/size + 1e-9)
		rest := Round(qty - whole*size)
		out := amount(whole, pack)
		if rest > 0 {
			r := amount(rest, unit)
			out = Text{out.Hi + " " + r.Hi, out.HiSpeak + " " + r.HiSpeak, out.En + " " + r.En}
		}
		return out
	}
	return amount(qty, unit)
}

// Bulk is qty of unit written in the biggest pack it fills exactly, for an order: 500 kilo with a
// 50 kilo bori is 10 bori. Anything else stays as it is.
func Bulk(qty float64, unit string, packs Packs) (float64, string) {
	type pk struct {
		name string
		size float64
	}
	var list []pk
	for k, v := range packs {
		if v > 1 {
			list = append(list, pk{k, v})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].size > list[j].size || list[i].size == list[j].size && list[i].name < list[j].name
	})
	for _, p := range list {
		n := qty / p.size
		if n >= 1 && math.Abs(n-math.Round(n)) < 1e-6 {
			return math.Round(n), p.name
		}
	}
	return Round(qty), unit
}

func biggest(packs Packs) (string, float64) {
	name, size := "", 0.0
	for k, v := range packs {
		if v > size || v == size && k < name {
			name, size = k, v
		}
	}
	return name, size
}

func amount(qty float64, unit string) Text {
	n := Num(qty)
	return Text{n + " " + unit, hindiNum(qty) + " " + unit, n + " " + unit}
}

var hindiOnes = []string{"", "एक", "दो", "तीन", "चार", "पाँच", "छह", "सात", "आठ", "नौ", "दस"}

// hindiNum says the halves and quarters people say aloud: आधा, डेढ़, ढाई, साढ़े तीन, सवा दो, पौने दो.
func hindiNum(x float64) string {
	x = Round(x)
	whole, frac := math.Floor(x), Round(x-math.Floor(x))
	w := int(whole)
	switch {
	case frac == 0:
		return Num(x)
	case frac == 0.5 && w == 0:
		return "आधा"
	case frac == 0.5 && w == 1:
		return "डेढ़"
	case frac == 0.5 && w == 2:
		return "ढाई"
	case frac == 0.25 && w == 0:
		return "पाव"
	case frac == 0.75 && w == 0:
		return "पौन"
	case w > 10 || w+1 > 10 && frac == 0.75:
		return Num(x)
	case frac == 0.5:
		return "साढ़े " + hindiOnes[w]
	case frac == 0.25:
		return "सवा " + hindiOnes[w]
	case frac == 0.75:
		return "पौने " + hindiOnes[w+1]
	}
	return Num(x)
}
