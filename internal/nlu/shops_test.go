package nlu

import (
	"context"
	"strings"
	"testing"
)

var twoShops = []Candidate{
	{ID: 1, Name: "Apna Kirana Store"},
	{ID: 2, Name: "Balaji General Store"},
	{ID: 3, Name: "Shree Ganesh Kirana"},
}

func TestReadShopCommand(t *testing.T) {
	for _, c := range []struct {
		text string
		want ShopCmd
	}{
		{"Nayi dukaan jodo", ShopCmd{Kind: NewShop}},
		{"ek aur dukaan kholni hai", ShopCmd{Kind: NewShop}},
		{"dusri dukaan add karo", ShopCmd{Kind: NewShop}},
		{"add a new shop", ShopCmd{Kind: NewShop}},
		{"नई दुकान जोड़ो", ShopCmd{Kind: NewShop}},
		{"Balaji pe chalo", ShopCmd{Kind: SwitchShop, ShopID: 2}},
		{"Balaji Store par chaliye", ShopCmd{Kind: SwitchShop, ShopID: 2}},
		{"balaji general store kholo", ShopCmd{Kind: SwitchShop, ShopID: 2}},
		{"Apna Kirana pe chalo", ShopCmd{Kind: SwitchShop, ShopID: 1}},
		{"switch to Shree Ganesh", ShopCmd{Kind: SwitchShop, ShopID: 3}},
		{"बालाजी पे चलो", ShopCmd{Kind: SwitchShop, ShopID: 2}},
		{"dukaan badlo", ShopCmd{Kind: SwitchShop}},
		{"dusri dukaan pe chalo", ShopCmd{Kind: SwitchShop}},
		{"switch shop", ShopCmd{Kind: SwitchShop}},
		{"meri dukaanein", ShopCmd{Kind: ListShops}},
		{"kitni dukaan hai meri", ShopCmd{Kind: ListShops}},
		{"my shops", ShopCmd{Kind: ListShops}},
		{"Balaji mein Suresh ne 100 diye", ShopCmd{ShopID: 2, At: true}},
		{"Balaji wali dukaan mein Ramesh ka 200 udhaar", ShopCmd{ShopID: 2, At: true}},
		{"Shree Ganesh Kirana pe aata 2 bori bik gaya", ShopCmd{ShopID: 3, At: true}},

		{"Balaji ke khaate mein 200 likho", ShopCmd{}},
		{"apna hisaab batao", ShopCmd{}},
		{"apna khata dikhao", ShopCmd{}},
		{"Apna mein Ramesh ka 200", ShopCmd{}},
		{"Ramesh ne 200 udhaar liya", ShopCmd{}},
		{"dukaan mein 2 bori aata aaya", ShopCmd{}},
		{"chalo dukaan band karte hain", ShopCmd{}},
		{"dukaan kholo", ShopCmd{}},
		{"sab dukaan ka hisaab", ShopCmd{}},
		{"Balaji", ShopCmd{}},
		{"aaj ka hisaab", ShopCmd{}},
		{"Gupta Stores ko order bhejo", ShopCmd{}},
		{"new order bhejo Gupta Stores ko", ShopCmd{}},
		{"order change karo Gupta Stores", ShopCmd{}},
		{"Verma Stores", ShopCmd{}},
		{"store mein aata khatam", ShopCmd{}},
		{"All in One Store ko order bhejo", ShopCmd{}},
		{"All in One Store", ShopCmd{}},
		{"My Store", ShopCmd{}},
		{"Sab Ki Dukaan", ShopCmd{}},
		{"meri sab dukaan dikhao", ShopCmd{Kind: ListShops}},

		// Remarks that mention a shop are not commands.
		{"pados mein nayi dukaan khuli", ShopCmd{}},
		{"ek aur dukaan khul gayi", ShopCmd{}},
		{"Ramesh ki nayi dukaan hai", ShopCmd{}},
		{"nayi dukaan wala Raju aaya", ShopCmd{}},
		{"new shop wale ka number", ShopCmd{}},
		{"dusri dukaan se maal aaya", ShopCmd{}},
		{"doosri dukaan band hai", ShopCmd{}},
		{"other shop se lena", ShopCmd{}},
		{"sab dukaanon mein cheeni mehngi hai", ShopCmd{}},
		{"mujhe nayi dukaan jodni hai", ShopCmd{Kind: NewShop}},
	} {
		if got := ReadShopCommand(c.text, twoShops, nil); got != c.want {
			t.Errorf("%q: got %+v, want %+v", c.text, got, c.want)
		}
	}
}

func TestShopNamesThatFitTwoShopsPickNone(t *testing.T) {
	shops := []Candidate{{ID: 1, Name: "Balaji Store"}, {ID: 2, Name: "Balaji Mart"}}
	if got := ReadShopCommand("Balaji pe chalo", shops, nil); got != (ShopCmd{Kind: SwitchShop}) {
		t.Fatalf("a name two shops share: %+v", got)
	}
	if got := ReadShopCommand("Balaji Mart pe chalo", shops, nil); got != (ShopCmd{Kind: SwitchShop, ShopID: 2}) {
		t.Fatalf("the full name: %+v", got)
	}
	if got := ReadShopCommand("Balaji mein Suresh ne 100 diye", shops, nil); got != (ShopCmd{}) {
		t.Fatalf("a message for a name two shops share: %+v", got)
	}
}

func TestLLMKnowsTheOwnersShops(t *testing.T) {
	c := Context{Customers: testCtx.Customers, Shops: twoShops, ShopID: 1}
	f := &fakeChat{out: `{"intent":"switch_shop","shop":"balaji general store","confidence":0.9}`}
	in, err := LLM{Client: f}.Parse(context.Background(), "Balaji wali dukaan kholo", "hi", c)
	if err != nil || in.Type != SwitchShop || in.Shop != "Balaji General Store" {
		t.Fatalf("got %+v (err %v)", in, err)
	}
	for _, want := range []string{"new_shop", "switch_shop", "list_shops", "A shop's name is never a customer"} {
		if !strings.Contains(f.system, want) {
			t.Errorf("system prompt is missing %q", want)
		}
	}
	if want := "The owner's shops: Apna Kirana Store (open now), Balaji General Store, Shree Ganesh Kirana\n"; !strings.Contains(f.user, want) {
		t.Errorf("the message does not list the shops:\n%s", f.user)
	}

	f.out = `{"intent":"payment","customer":"Sharma ji","amount":100,"shop":"Verma Stores"}`
	if in, _ := (LLM{Client: f}).Parse(context.Background(), "Sharma ji ne 100 diye", "hi", c); in.Shop != "" {
		t.Fatalf("a shop the owner does not have was kept: %q", in.Shop)
	}
	if _, err := (LLM{Client: f}).Parse(context.Background(), "Sharma ji ne 100 diye", "hi", testCtx); err != nil || strings.Contains(f.user, "shops:") {
		t.Fatalf("a single shop was listed (err %v):\n%s", err, f.user)
	}
}

func TestShopNamesAreNotCustomers(t *testing.T) {
	c := Context{Customers: testCtx.Customers, Shops: twoShops}
	in, _ := Rules{}.Parse(context.Background(), "Balaji mein Sharma ji ne 100 diye", "", c)
	if in.Type != Payment || in.Amount != 100 || in.Customer != "sharma ji" {
		t.Fatalf("a payment said with a shop's name: %+v", in)
	}
	in, _ = Rules{}.Parse(context.Background(), "Balaji pe chalo", "", c)
	if in.Type != SwitchShop || in.Shop != "Balaji General Store" {
		t.Fatalf("a switch: %+v", in)
	}
	in, _ = Rules{}.Parse(context.Background(), "nayi dukaan jodo", "", Context{})
	if in.Type != NewShop {
		t.Fatalf("a new shop with no shops in the context: %+v", in)
	}
}

func TestACustomerIsNotTakenForAShop(t *testing.T) {
	shops := []Candidate{{ID: 1, Name: "Balaji Stores"}, {ID: 2, Name: "Gupta Kirana"}}
	people := []Candidate{{ID: 9, Name: "Gupta"}, {ID: 8, Name: "Ramesh Balaji"}}
	for text, want := range map[string]ShopCmd{
		"Gupta pe 500 udhaar":               {},
		"Ramesh Balaji pe 200 udhaar":       {},
		"Gupta Kirana pe 500 udhaar":        {ShopID: 2, At: true},
		"Gupta wali dukaan mein 500 udhaar": {ShopID: 2, At: true},
		"Balaji mein Suresh ne 100 diye":    {ShopID: 1, At: true},
	} {
		if got := ReadShopCommand(text, shops, people); got != want {
			t.Errorf("%q: %+v, want %+v", text, got, want)
		}
	}
	if got := ReadShopCommand("Gupta pe 500 udhaar", shops, nil); got != (ShopCmd{ShopID: 2, At: true}) {
		t.Errorf("with no customer called Gupta: %+v", got)
	}
	in, _ := Rules{}.Parse(context.Background(), "Gupta pe 500 udhaar", "", Context{Customers: people, Shops: shops, ShopID: 1})
	if in.Shop != "" || in.Amount != 500 || in.Customer == "" {
		t.Fatalf("parsed %+v, want Gupta's ₹500 in this shop", in)
	}
}

func TestPickShop(t *testing.T) {
	shops := []Candidate{{ID: 7, Name: "Gupta Kirana"}, {ID: 5, Name: "Balaji General Store"}, {ID: 3, Name: "Shree Ganesh Kirana"}}
	for text, want := range map[string]int64{
		"2": 5, "3 number wali": 3, "Balaji General Store": 5, "Balaji": 5, "Shree Ganesh pe chalo": 3,
		"4": 0, "0": 0, "1.5": 0, "Ramesh ne 2 diye": 0, "Balaji mein 200 likho": 0, "haan": 0, "": 0,
	} {
		if got := PickShop(text, shops); got != want {
			t.Errorf("%q: %d, want %d", text, got, want)
		}
	}
}

func TestYesNo(t *testing.T) {
	for text, want := range map[string][2]bool{
		"haan": {true, false}, "haan jodo": {true, false}, "ok": {true, false},
		"nahi": {false, true}, "nahi galti se": {false, true}, "rehne do": {false, true},
		"Ramesh ne 200 diye": {false, false}, "haan 200 likho": {false, false}, "": {false, false},
	} {
		if yes, no := YesNo(text); yes != want[0] || no != want[1] {
			t.Errorf("%q: yes %v no %v", text, yes, no)
		}
	}
}
