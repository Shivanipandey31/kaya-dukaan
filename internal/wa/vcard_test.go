package wa

import "testing"

func TestVCardPhoneReadsTheFirstNumber(t *testing.T) {
	for card, want := range map[string]string{
		"BEGIN:VCARD\nVERSION:3.0\nN:;Ramesh Milk;;;\nFN:Ramesh Milk\nitem1.TEL;waid=919800000002:+91 98000 00002\nitem1.X-ABLabel:Mobile\nEND:VCARD": "+91 98000 00002",
		"BEGIN:VCARD\r\nFN:Suresh\r\nTEL;type=CELL:098000-00003\r\nTEL:9800000004\r\nEND:VCARD":                                                       "098000-00003",
		"BEGIN:VCARD\nFN:No number\nEND:VCARD": "",
		"":                                     "",
	} {
		if got := VCardPhone(card); got != want {
			t.Errorf("%q: got %q, want %q", card, got, want)
		}
	}
}
