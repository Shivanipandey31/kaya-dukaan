package main

import (
	"context"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/wa"
)

const (
	signupAt  = "https://kaya.example/app"
	closedMsg = "Ye Kaya ka automatic number hai, yahan baat nahi hoti. Dukaan se seedhe baat kijiye."
	joinMsg   = "📲 Apni dukaan ke liye Kaya chahiye? App download karke sign up kijiye: " + signupAt
)

// sinceDay lets the once-a-day lines go out again, as on the next day.
func (h *hub) sinceDay() {
	h.t.Helper()
	if _, err := h.pool.Exec(context.Background(), `UPDATE contact_state SET expires_at = now() WHERE key IN ('closed', 'join', 'ack')`); err != nil {
		h.t.Fatal(err)
	}
}

func (h *hub) sentAgo(shop int64, ago string) {
	h.t.Helper()
	for _, sql := range []string{
		`UPDATE reminders SET sent_at = now() - $2::interval WHERE shop_id = $1 AND sent_at IS NOT NULL`,
		`UPDATE orders SET sent_at = now() - $2::interval WHERE shop_id = $1 AND sent_at IS NOT NULL`,
	} {
		if _, err := h.pool.Exec(context.Background(), sql, shop, ago); err != nil {
			h.t.Fatal(err)
		}
	}
}

func TestThreeRepliesInTheWindowArePassedOnAndTheFourthGetsTheNotice(t *testing.T) {
	h := newHub(t)
	h.ag.SignupURL = signupAt
	shop := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.saved(shop, "distributor", "Gupta Traders", gupta, 0)

	h.expect(gupta, "Okay", "Ye message *Shree Ganesh Kirana* ki taraf se tha")
	for _, text := range []string{"Hi", "Hello"} {
		if got := h.send(gupta, text); got != "" {
			t.Fatalf("%q got %q, want no reply", text, got)
		}
	}
	if n := len(h.wa.to(ownerA)); n != 3 {
		t.Fatalf("the owner got %d of the first 3 replies", n)
	}
	if got := h.send(gupta, "Hallo"); got != closedMsg+"\n\n"+joinMsg {
		t.Fatalf("the 4th reply got %q", got)
	}
	if got := h.send(gupta, "Mera account 0 kr do"); got != "" {
		t.Fatalf("the notice is once a day, got %q", got)
	}
	if n := len(h.wa.to(ownerA)); n != 3 {
		t.Fatalf("the owner got %d messages, want only the first 3", n)
	}
	if n := len(h.fromContacts(shop)); n != 3 {
		t.Fatalf("the chat kept %d messages, want 3", n)
	}

	h.sinceDay()
	if got := h.send(gupta, "Hello"); got != closedMsg+"\n\n"+joinMsg {
		t.Fatalf("the next day the notice goes once more, got %q", got)
	}
	if n := len(h.wa.to(ownerA)); n != 3 {
		t.Fatalf("the owner got %d messages after the cap", n)
	}
}

func TestTheNoticeHasNoLinkWithoutASignUpURL(t *testing.T) {
	h := newHub(t)
	shop := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.savedLongAgo(shop, "customer", "Ramesh Yadav", ramesh, 880)
	if got := h.send(ramesh, "kal tak de dunga"); got != closedMsg {
		t.Fatalf("got %q, want only the notice", got)
	}
	if len(h.wa.to(ownerA)) != 0 || len(h.fromContacts(shop)) != 0 {
		t.Fatal("a reply past the window reached the shop")
	}
}

func TestTheWindowClosesAfter24Hours(t *testing.T) {
	h := newHub(t)
	h.ag.SignupURL = signupAt
	shop := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.saved(shop, "customer", "Ramesh Yadav", ramesh, 880)
	h.sentAgo(shop, "23 hours")
	h.expect(ramesh, "kal tak de dunga", "jawab unhe bhej diya")
	h.sentAgo(shop, "25 hours")
	if got := h.send(ramesh, "suniye"); got != closedMsg+"\n\n"+joinMsg {
		t.Fatalf("past 24 hours got %q", got)
	}
	if told := h.wa.to(ownerA); len(told) != 1 {
		t.Fatalf("the owner got %q, want only the reply within 24 hours", told)
	}
}

func TestANewOrderOrReminderOpensANewWindow(t *testing.T) {
	h := newHub(t)
	shop := h.openShop(ownerA, "Shree Ganesh Kirana")
	dist := h.saved(shop, "distributor", "Gupta Traders", gupta, 0)
	for _, text := range []string{"ok", "theek", "haan ji", "aur?"} {
		h.send(gupta, text)
	}
	if n := len(h.wa.to(ownerA)); n != 3 {
		t.Fatalf("the owner got %d, want 3", n)
	}
	h.wrote(shop, "distributor", dist, "0 seconds")
	h.send(gupta, "naya order mil gaya")
	if told := h.wa.to(ownerA); len(told) != 4 || !strings.Contains(told[3], "naya order mil gaya") {
		t.Fatalf("a new order should open a new window: %q", told)
	}

	h.saved(shop, "customer", "Ramesh Yadav", ramesh, 880)
	h.sentAgo(shop, "2 days")
	if got := h.send(ramesh, "paise kal"); got != closedMsg {
		t.Fatalf("past the window got %q", got)
	}
	h.expect(ownerA, "Ramesh ko yaad dilao", "याद दिलाऊँ")
	h.expect(ownerA, "haan", "याद दिला दिया")
	h.send(ramesh, "kal tak de dunga")
	if told := h.wa.to(ownerA); len(told) != 5 || !strings.Contains(told[4], "kal tak de dunga") {
		t.Fatalf("a new reminder should open a new window: %q", told)
	}
}

func TestStopStartAndWrongNumberAlwaysWork(t *testing.T) {
	for _, past := range []string{"cap", "window"} {
		t.Run(past, func(t *testing.T) {
			h := newHub(t)
			ctx := context.Background()
			shop := h.openShop(ownerA, "Shree Ganesh Kirana")
			if past == "cap" {
				h.saved(shop, "customer", "Ramesh Yadav", ramesh, 880)
				for _, text := range []string{"1", "2", "3", "4"} {
					h.send(ramesh, "message "+text)
				}
			} else {
				h.savedLongAgo(shop, "customer", "Ramesh Yadav", ramesh, 880)
				h.send(ramesh, "message")
			}
			before := len(h.wa.to(ownerA))

			h.expect(ramesh, "STOP", "ab *Shree Ganesh Kirana* ki taraf se aapko reminder nahi aayenge")
			if cs, err := h.st.Customers(ctx, shop); err != nil || !cs[0].RemindersOff {
				t.Fatalf("STOP did not turn reminders off: %+v (%v)", cs, err)
			}
			h.expect(ramesh, "START", "reminder phir se chalu ho gaye")
			if cs, err := h.st.Customers(ctx, shop); err != nil || cs[0].RemindersOff {
				t.Fatalf("START did not turn reminders on: %+v (%v)", cs, err)
			}
			h.send(ramesh, "wrong number")
			told := h.wa.to(ownerA)
			if len(told) != before+3 || !strings.Contains(told[before], "> STOP") || !strings.Contains(told[before+1], "> START") ||
				!strings.Contains(told[before+2], "गलत नंबर") {
				t.Fatalf("the owner should get the STOP, START and wrong number: %q", told[before:])
			}
		})
	}
}

func TestAJoinAskGetsTheLinkAndIsNotPassedOn(t *testing.T) {
	h := newHub(t)
	h.ag.SignupURL = signupAt
	shop := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.saved(shop, "customer", "Ramesh Yadav", ramesh, 880)

	if got := h.send(ramesh, "mujhe bhi kaya chahiye"); got != joinMsg {
		t.Fatalf("a join ask got %q", got)
	}
	if got := h.send(ramesh, "sign up kaise karu?"); got != "" {
		t.Fatalf("the link goes once a day, got %q", got)
	}
	if len(h.wa.to(ownerA)) != 0 || len(h.fromContacts(shop)) != 0 {
		t.Fatal("a join ask was passed on to the owner")
	}
	h.expect(ramesh, "okay kal bhejunga", "jawab unhe bhej diya")
	if told := h.wa.to(ownerA); len(told) != 1 || !strings.Contains(told[0], "okay kal bhejunga") {
		t.Fatalf("an ordinary reply should be passed on: %q", told)
	}

	h2 := newHub(t)
	shop2 := h2.openShop(ownerA, "Shree Ganesh Kirana")
	h2.saved(shop2, "customer", "Ramesh Yadav", ramesh, 880)
	h2.expect(ramesh, "मुझे भी काया चाहिए", "jawab unhe bhej diya")
	if len(h2.wa.to(ownerA)) != 1 {
		t.Fatal("with no sign-up link a join ask is passed on as before")
	}
}

func TestAVoiceNotePastTheCapIsNotHeard(t *testing.T) {
	h := newHub(t)
	shop := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.saved(shop, "customer", "Ramesh Yadav", ramesh, 880)
	f := &fakeGroq{heard: "paise kal", said: `{"want":"none"}`}
	h.withGroq(f)
	voice := func() string {
		out, err := handleWhatsApp(context.Background(), h.srv, h.ag, h.st, "", wa.Incoming{Phone: ramesh, Audio: []byte("OggS fake"), AudioMime: "audio/ogg"})
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			return ""
		}
		return out.Text
	}
	for range 3 {
		voice()
	}
	f.mu.Lock()
	heard := f.stt
	f.mu.Unlock()
	if heard != 3 {
		t.Fatalf("%d of the first 3 voice notes were heard", heard)
	}
	if got := voice(); got != closedMsg {
		t.Fatalf("the 4th voice note got %q", got)
	}
	voice()
	f.mu.Lock()
	heard = f.stt
	f.mu.Unlock()
	if heard != 3 {
		t.Fatalf("voice notes past the cap went to speech to text: %d heard", heard)
	}
	if n := len(h.wa.to(ownerA)); n != 3 {
		t.Fatalf("the owner got %d voice notes, want 3", n)
	}
	var audio int
	if err := h.pool.QueryRow(context.Background(), `SELECT count(*) FROM audio`).Scan(&audio); err != nil || audio != 3 {
		t.Fatalf("%d voice notes kept, want 3 (%v)", audio, err)
	}
}

func TestTheWhichShopAnswerWorksPastTheWindow(t *testing.T) {
	h := newHub(t)
	a := h.openShop(ownerA, "Shree Ganesh Kirana")
	b := h.openShop(ownerB, "Balaji Stores")
	h.saved(a, "customer", "Ramesh Yadav", ramesh, 880)
	h.saved(b, "customer", "Ramesh", ramesh, 150)
	h.sentAgo(a, "30 hours")
	h.sentAgo(b, "40 hours")

	h.expect(ramesh, "mera hisaab bhejo", "1. Shree Ganesh Kirana\n2. Balaji Stores", "kis dukaan ke liye")
	if got := h.send(ramesh, "1"); got != closedMsg {
		t.Fatalf("the pick past the window got %q", got)
	}
	h.expect(ramesh, "STOP", "ab *Shree Ganesh Kirana* ki taraf se aapko reminder nahi aayenge")
	if len(h.wa.to(ownerB)) != 0 {
		t.Fatal("shop B got a message")
	}
	if told := h.wa.to(ownerA); len(told) != 1 || !strings.Contains(told[0], "> STOP") {
		t.Fatalf("shop A should only get the STOP: %q", told)
	}
}

func TestAContactWhoSignsUpGetsTheirOwnShop(t *testing.T) {
	h := newHub(t)
	a := h.openShop(ownerA, "Shree Ganesh Kirana")
	h.saved(a, "customer", "Ramesh Yadav", ramesh, 880)
	h.expect(ramesh, "kal tak de dunga", "jawab unhe bhej diya")

	in := h.signUpOnWeb(ramesh, "hi")
	if !in.New {
		t.Fatalf("the contact's sign-up made no shop: %+v", in)
	}
	got := h.send(ramesh, "namaste")
	if strings.Contains(got, "Shree Ganesh Kirana") || strings.Contains(got, closedMsg) {
		t.Fatalf("the new owner was answered as shop A's contact: %q", got)
	}
	if shop, m := h.whoIs(ramesh); shop == nil || shop.ID != in.ShopID || shop.ID == a || !m.IsOwner() {
		t.Fatalf("the number is %+v as %+v, want the owner of shop %d", shop, m, in.ShopID)
	}
	if n := len(h.fromContacts(a)); n != 1 {
		t.Fatalf("shop A kept %d of the contact's messages, want only the one before sign-up", n)
	}
	if told := h.wa.to(ownerA); len(told) != 1 {
		t.Fatalf("shop A's owner got %q after the contact signed up", told)
	}
	if kept := h.chat(in.ShopID); len(kept) == 0 || kept[0].Role != "owner" || kept[0].Text != "namaste" {
		t.Fatalf("the new shop's chat: %+v", kept)
	}
}
