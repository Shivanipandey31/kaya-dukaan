package nlu

import (
	"context"
	"strings"
	"testing"
)

func setupParse(t *testing.T, text, step string) Intent {
	t.Helper()
	in, err := Rules{}.Parse(context.Background(), text, "hi", Context{Onboarding: step})
	if err != nil {
		t.Fatal(err)
	}
	return in
}

func TestSetupShopName(t *testing.T) {
	for text, want := range map[string]string{
		"Shree Ganesh Kirana":                   "Shree Ganesh Kirana",
		"meri dukaan ka naam Balaji Stores hai": "Balaji Stores",
		"My shop is called Gupta General Store": "Gupta General Store",
		"श्री गणेश किराना":                      "Shree Ganesh Kiraanaa",
		"English mein baat karo":                "",
		"namaste":                               "",
	} {
		if in := setupParse(t, text, SetupShop); in.Type != Onboard || in.ShopName != want {
			t.Errorf("%q: got %s %q, want %q", text, in.Type, in.ShopName, want)
		}
	}
}

func TestSetupOwnerName(t *testing.T) {
	for text, want := range map[string]string{
		"Sharma ji":                            "Sharma ji",
		"mujhe Raju bulaiye":                   "Raju",
		"mera naam Sunita didi":                "Sunita didi",
		"call me Ravi":                         "Ravi",
		"Seth ji":                              "Seth ji",
		"ji":                                   "",
		"English mein baat karo":               "",
		"aap mujhe Mohan Lal Gupta ji bulaiye": "",
	} {
		if in := setupParse(t, text, SetupOwner); in.Type != Onboard || in.OwnerName != want {
			t.Errorf("%q: got %s %q, want %q", text, in.Type, in.OwnerName, want)
		}
	}
}

func TestSetupOwnerCanBeSkipped(t *testing.T) {
	for _, text := range []string{"skip", "chhodo", "baad mein", "rehne do", "nahi batana", "no"} {
		if in := setupParse(t, text, SetupOwner); in.Type != No {
			t.Errorf("%q: got %s %q, want a skip", text, in.Type, in.OwnerName)
		}
	}
}

func TestSetupKeepsAnEntrySaidInstead(t *testing.T) {
	for _, step := range []string{SetupShop, SetupOwner} {
		in := setupParse(t, "Ramesh ne 200 ka udhaar liya", step)
		if in.Type != AddCredit || in.Amount != 200 || !strings.EqualFold(in.Customer, "Ramesh") {
			t.Errorf("%s: an entry during setup was read as %+v", step, in)
		}
	}
	if in := setupParse(t, "Ramesh General Store", SetupShop); in.Type != Onboard {
		t.Errorf("a shop name named after a person was read as %s", in.Type)
	}
}

func TestAskedLang(t *testing.T) {
	for text, want := range map[string]string{
		"English mein baat karo": "en",
		"angrezi mein bolo":      "en",
		"Hindi please":           "hi",
		"kannada":                "kn",
		"Shree Ganesh Kirana":    "",
	} {
		if got := AskedLang(text); got != want {
			t.Errorf("%q: got %q want %q", text, got, want)
		}
	}
}

func TestScriptLang(t *testing.T) {
	for text, want := range map[string]string{"श्री गणेश": "hi", "ರಮೇಶ್": "kn", "Sharma ji": ""} {
		if got := ScriptLang(text); got != want {
			t.Errorf("%q: got %q want %q", text, got, want)
		}
	}
}

func TestLLMPromptNamesTheSetupQuestion(t *testing.T) {
	for step, want := range map[string]string{SetupShop: "asked for the shop's name", SetupOwner: "what to call the owner"} {
		f := &fakeChat{out: `{"intent":"onboard","owner_name":"Sharma ji"}`}
		in, err := LLM{Client: f}.Parse(context.Background(), "Sharma ji", "hi", Context{Onboarding: step})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(f.user, want) || !strings.Contains(f.user, "credit or payment entry") {
			t.Errorf("%s: prompt is missing the setup question: %s", step, f.user)
		}
		if in.OwnerName != "Sharma ji" {
			t.Errorf("owner_name lost: %+v", in)
		}
	}
	if !strings.Contains(systemPrompt, `"owner_name"`) {
		t.Error("system prompt does not describe owner_name")
	}
}
