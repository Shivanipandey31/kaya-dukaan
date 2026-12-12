package agent

import (
	"strings"
	"testing"
	"unicode"
)

// The sign-up and sign-in replies are laid out like the welcome: emojis and one thought per line
// on screen, plain sentences for the voice.
func TestSignInRepliesAreLaidOutForChatAndPlainForVoice(t *testing.T) {
	replies := map[string]rich{
		"signed in":     rSignedIn,
		"stale code":    rSignupStale,
		"not signed up": rNotSignedUp.then(rSignupAt.shows("https://kaya.example/app")),
	}
	for name, r := range replies {
		for _, lang := range []string{"hi", "en"} {
			rep := sayRich(r, lang)
			if !strings.Contains(rep.Text, "\n") || !hasEmoji(rep.Text) {
				t.Errorf("%s (%s): shown text should have lines and an emoji, got %q", name, lang, rep.Text)
			}
			if strings.Contains(rep.Speak, "\n") || hasEmoji(rep.Speak) || strings.ContainsAny(rep.Speak, "⋯→") {
				t.Errorf("%s (%s): the voice should be plain sentences, got %q", name, lang, rep.Speak)
			}
			if strings.Contains(rep.Speak, "https://") {
				t.Errorf("%s (%s): the voice should not read a link aloud, got %q", name, lang, rep.Speak)
			}
		}
	}
}

func hasEmoji(s string) bool {
	for _, r := range s {
		if r > 0x2000 && (unicode.Is(unicode.So, r) || r == '✅' || r == '❌' || r == '⚠') {
			return true
		}
	}
	return false
}
