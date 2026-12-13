package agent

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

const (
	linkFor     = 15 * time.Minute
	linksPerHr  = 10
	linkLetters = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	linkLen     = 6
)

// ErrLinkBusy is a shop that asked for too many link codes in the last hour.
var ErrLinkBusy = errors.New("too many link codes asked for, try again later")

// linkCode is a shop's live code for linking a WhatsApp to its owner. Only its keyed hash is kept.
type linkCode struct {
	hash    []byte
	shopID  int64
	ownerID int64
	lang    string
	expires time.Time
	claimed bool
}

// links holds one live code per shop, in memory: a code lives 15 minutes, so a restart costs a tap.
type links struct {
	mu     sync.Mutex
	key    []byte
	byShop map[int64]*linkCode
	made   map[int64][]time.Time
}

func (l *links) init() {
	if l.byShop == nil {
		l.byShop, l.made = map[int64]*linkCode{}, map[int64][]time.Time{}
		l.key = make([]byte, 32)
		_, _ = rand.Read(l.key)
	}
}

func (l *links) hash(code string) []byte {
	m := hmac.New(sha256.New, l.key)
	m.Write([]byte(strings.ToUpper(code)))
	return m.Sum(nil)
}

func (l *links) sweep(now time.Time) {
	for id, c := range l.byShop {
		if !c.claimed && !now.Before(c.expires) {
			delete(l.byShop, id)
		}
	}
	for id, ts := range l.made {
		if ts = recent(ts, now, time.Hour); len(ts) == 0 {
			delete(l.made, id)
		} else {
			l.made[id] = ts
		}
	}
}

// LinkCode is what the website or the app shows to link a WhatsApp: the code and the line that
// carries it, which wa.me fills in.
type LinkCode struct {
	Code    string
	Text    string
	Expires time.Time
}

// NewLinkCode makes the owner's code for linking the WhatsApp they will chat with Kaya from. It
// replaces the shop's last code.
func (a *Agent) NewLinkCode(shopID, ownerID int64, lang string, now time.Time) (*LinkCode, error) {
	var part string
	for !mixed(part) {
		b := make([]byte, linkLen)
		for i := range b {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(linkLetters))))
			if err != nil {
				return nil, err
			}
			b[i] = linkLetters[n.Int64()]
		}
		part = string(b)
	}
	code := "KAYA-" + part
	l := &a.links
	l.mu.Lock()
	defer l.mu.Unlock()
	l.init()
	l.sweep(now)
	if ts := l.made[shopID]; len(ts) >= linksPerHr {
		return nil, &LimitError{ErrLinkBusy, time.Hour - now.Sub(ts[0])}
	}
	if c := l.byShop[shopID]; c != nil && c.claimed {
		return nil, &LimitError{ErrLinkBusy, time.Second}
	}
	if len(l.byShop) >= signupMax && l.byShop[shopID] == nil {
		return nil, &LimitError{ErrBusy, time.Minute}
	}
	l.made[shopID] = append(l.made[shopID], now)
	l.byShop[shopID] = &linkCode{hash: l.hash(code), shopID: shopID, ownerID: ownerID, lang: lang, expires: now.Add(linkFor)}
	return &LinkCode{Code: code, Text: linkMessage(code, lang), Expires: now.Add(linkFor)}, nil
}

// linkCodeRe finds a link code in any message around it, as "KAYA-7Q4M2X" or edited to "kaya 7q4m2x".
var linkCodeRe = regexp.MustCompile(`(?i)\bKAYA\s*([-–—_:.]?)\s*([A-Z0-9]{6})\b`)

// mixed reports whether s has both a letter and a digit.
func mixed(s string) bool {
	return strings.ContainsAny(s, "0123456789") && strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) >= 0
}

// findLinkCode is the 6 letters and digits of a link code in text, upper-cased, or "". The six must
// look like a code (only letters and digits codes use, both kinds), so "Kaya 1000rs" or "Kaya:
// bataao" is never read as one.
func findLinkCode(text string) string {
	for _, m := range linkCodeRe.FindAllStringSubmatch(text, -1) {
		c := strings.ToUpper(m[2])
		if mixed(c) && strings.Trim(c, linkLetters) == "" {
			return c
		}
	}
	return ""
}

// claimLink finds and claims the live code in text; nil when it matches none.
func (l *links) claimLink(code string, now time.Time) *linkCode {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.init()
	l.sweep(now)
	h := l.hash("KAYA-" + code)
	for _, c := range l.byShop {
		if !c.claimed && now.Before(c.expires) && hmac.Equal(h, c.hash) {
			c.claimed = true
			return c
		}
	}
	return nil
}

func (l *links) release(c *linkCode, used bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	c.claimed = false
	if used && l.byShop[c.shopID] == c {
		delete(l.byShop, c.shopID)
	}
}

func linkTries(phone string) string { return "link:" + phone }

// LinkWhatsApp answers a message that carries a link code ("KAYA-7Q4M2X"). The number it comes
// from becomes the shop owner's WhatsApp for chatting with Kaya. handled is false when the message
// has no link code. On success greet is the hello to answer as the owner's first message, so setup
// goes on; otherwise r is all there is to say, and nothing changed.
func (a *Agent) LinkWhatsApp(ctx context.Context, phone, text string) (r *Reply, greet string, handled bool, err error) {
	code := findLinkCode(text)
	if code == "" {
		return nil, "", false, nil
	}
	now := time.Now()
	lang := linkLang(text)
	if !a.codeTriesLeft(linkTries(phone), 0, now) {
		return linkReply(linkWait, lang), "", true, nil
	}
	c := a.links.claimLink(code, now)
	if c == nil {
		a.codeTried(linkTries(phone), 0, now)
		return linkReply(linkBad, lang), "", true, nil
	}
	if signupLangs[c.lang] {
		lang = c.lang
	}
	owner, err := a.Store.Member(ctx, c.shopID, c.ownerID)
	if err != nil {
		a.links.release(c, false)
		return nil, "", false, err
	}
	if owner == nil || !owner.IsOwner() {
		a.links.release(c, true)
		return linkReply(linkBad, lang), "", true, nil
	}
	linked, err := a.Store.LinkWhatsApp(ctx, c.shopID, owner.ID, phone)
	if errors.Is(err, store.ErrAlreadyMember) {
		a.links.release(c, false)
		return linkReply(linkTaken, lang), "", true, nil
	}
	if err != nil {
		a.links.release(c, false)
		return nil, "", false, err
	}
	a.links.release(c, true)
	if linked.Old != "" {
		a.notify(ctx, c.shopID, linked.Old, linkLine(linkGone, lang))
	}
	if phone != owner.Phone && phone != owner.WAPhone {
		a.notify(ctx, c.shopID, owner.Phone, fmt.Sprintf(linkLine(linkNotice, lang), lastDigits(phone)))
	}
	a.changed(c.shopID)
	if linked.Others {
		// A number already in other shops stays where it was, and is told which shop it joined.
		shop, err := a.Store.Shop(ctx, c.shopID)
		if err != nil {
			return nil, "", false, err
		}
		name, cmd := shop.Name, shop.Name+" pe chalo"
		if shop.Name == "" {
			name, _ = lUnnamedShop.in(lang)
			cmd = "dukaan badlo"
		}
		r := linkReply(linkOther, lang)
		r.Text = fmt.Sprintf(r.Text, name, cmd)
		return r, "", true, nil
	}
	return linkReply(linkDone, lang), Greeting(lang), true, nil
}

// UnlinkWhatsApp clears the owner's linked WhatsApp and tells that number so. It is
// store.ErrNotFound when none is linked.
func (a *Agent) UnlinkWhatsApp(ctx context.Context, shopID, ownerID int64, lang string) error {
	old, err := a.Store.UnlinkWhatsApp(ctx, shopID, ownerID)
	if err != nil {
		return err
	}
	a.notify(ctx, shopID, old, linkLine(linkGone, lang))
	a.changed(shopID)
	return nil
}

// notify sends a short notice on WhatsApp; the change it is about has happened, so a failure is logged.
func (a *Agent) notify(ctx context.Context, shopID int64, phone, text string) {
	if a.Sender == nil || !a.Sender.Connected() || phone == "" || store.IsWebPhone(phone) {
		return
	}
	if err := a.Sender.SendText(ctx, phone, text); err != nil && a.Log != nil {
		a.Log.Warn("whatsapp link notice", "shop", shopID, "phone", store.MaskPhone(phone), "err", err)
	}
}

// lastDigits is the last four digits of a number, the most a notice shows of it.
func lastDigits(phone string) string {
	if len(phone) < 4 {
		return phone
	}
	return phone[len(phone)-4:]
}

// linkLang is the language of a message with a link code, read from its script.
func linkLang(text string) string {
	switch l := nlu.ScriptLang(text); l {
	case "hi", "kn", "ta":
		return l
	}
	if strings.Contains(strings.ToLower(text), "namaste") {
		return "hi"
	}
	return "en"
}
