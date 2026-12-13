package agent

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

const (
	otpFor        = 10 * time.Minute
	otpEvery      = time.Minute
	otpPerDay     = 5
	otpDay        = 24 * time.Hour
	otpTries      = 5
	otpPerHour    = 300
	signupMax     = 10000
	strangerEvery = 24 * time.Hour
)

var (
	ErrBadPhone  = errors.New("phone must be an Indian mobile number, like 9812345678")
	ErrBadCode   = errors.New("the code is 6 digits")
	ErrOTPWait   = errors.New("a code was just sent to this number, wait a minute before asking again")
	ErrOTPDaily  = errors.New("too many codes for this number today, try again later")
	ErrBusy      = errors.New("kaya is sending too many codes right now, try again later")
	ErrOTPNone   = errors.New("this code has expired or was never sent, get a new one")
	ErrOTPWrong  = errors.New("wrong code")
	ErrOTPLocked = errors.New("too many wrong codes, get a new one")
)

// LimitError is a code refused for now; After is how long until one may be sent.
type LimitError struct {
	Err   error
	After time.Duration
}

func (e *LimitError) Error() string { return e.Err.Error() }
func (e *LimitError) Unwrap() error { return e.Err }

// WrongCodeError is a wrong code that still leaves Left tries for the same code.
type WrongCodeError struct{ Left int }

func (e *WrongCodeError) Error() string { return ErrOTPWrong.Error() }
func (e *WrongCodeError) Unwrap() error { return ErrOTPWrong }

// OTP is a sign-in code made for Phone, and the WhatsApp message that carries it.
type OTP struct {
	Phone    string
	Code     string
	Text     string
	Expires  time.Time
	ResendAt time.Time
}

// SignIn is who a verified code signs in as, and whether their shop was just made.
type SignIn struct {
	ShopID   int64
	MemberID int64
	Role     string
	New      bool
	Phone    string // the number that signed in, which may be the owner's linked WhatsApp
}

// otpCode is a number's live code. Only its keyed hash is kept. A claim holds it while its shop is
// made and the session saved; a claim that fails is let go, keeping in made the shop it got as far
// as making, so the same code finishes that shop as a new one.
type otpCode struct {
	hash    []byte
	lang    string
	expires time.Time
	tries   int
	claimed bool
	made    int64
}

type otpNumber struct {
	sent []time.Time
	code *otpCode
}

// signups is kept in memory: a code lives ten minutes, so a restart costs at most one more code,
// and a number that never signs in leaves nothing in the database.
type signups struct {
	mu        sync.Mutex
	key       []byte
	numbers   map[string]*otpNumber
	hourly    []time.Time
	strangers map[string]time.Time
}

// SignupPhone turns what was typed into the number WhatsApp reports, 91 and ten digits. Only Indian
// mobiles sign up, which also leaves little room for made-up numbers.
func SignupPhone(s string) (string, bool) {
	var b strings.Builder
	for _, r := range nlu.Translit(s) {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	p := strings.TrimLeft(b.String(), "0")
	if len(p) == 10 {
		p = "91" + p
	}
	if len(p) != 12 || !strings.HasPrefix(p, "91") || p[2] < '6' {
		return "", false
	}
	return p, true
}

func (s *signups) init() {
	if s.numbers == nil {
		s.numbers, s.strangers = map[string]*otpNumber{}, map[string]time.Time{}
		s.key = make([]byte, 32)
		_, _ = rand.Read(s.key)
	}
}

func (s *signups) hash(phone, code string) []byte {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(phone + ":" + code))
	return m.Sum(nil)
}

func recent(ts []time.Time, now time.Time, window time.Duration) []time.Time {
	kept := ts[:0]
	for _, t := range ts {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	return kept
}

func (s *signups) sweep(now time.Time) {
	for p, n := range s.numbers {
		n.sent = recent(n.sent, now, otpDay)
		if n.code != nil && !n.code.claimed && !now.Before(n.code.expires) {
			n.code = nil
		}
		if len(n.sent) == 0 && n.code == nil {
			delete(s.numbers, p)
		}
	}
	s.hourly = recent(s.hourly, now, time.Hour)
	for p, t := range s.strangers {
		if now.Sub(t) >= strangerEvery {
			delete(s.strangers, p)
		}
	}
}

// signupLangs are the languages the app and the website offer. Kaya's own lines are written in
// Hindi and English; Kannada and Tamil replies are translated, and are Hindi without a translator.
var signupLangs = map[string]bool{"hi": true, "en": true, "kn": true, "ta": true}

// StartOTP makes a 6-digit sign-in code for phone and the message that sends it, in lang. A new code
// replaces the number's last one. Kaya writes first to a number that may never have written to her,
// so each number gets one code a minute and otpPerDay a day, and all numbers otpPerHour an hour.
// Nothing here depends on whether the number has a shop, so the answer never tells.
func (a *Agent) StartOTP(phone, lang string, now time.Time) (*OTP, error) {
	if !signupLangs[lang] {
		lang = ""
	}
	p, ok := SignupPhone(phone)
	if !ok {
		return nil, ErrBadPhone
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return nil, err
	}
	code := fmt.Sprintf("%06d", n.Int64())

	s := &a.su
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init()
	s.sweep(now)
	num := s.numbers[p]
	if num != nil && len(num.sent) > 0 {
		if since := now.Sub(num.sent[len(num.sent)-1]); since < otpEvery {
			return nil, &LimitError{ErrOTPWait, otpEvery - since}
		}
		if len(num.sent) >= otpPerDay {
			return nil, &LimitError{ErrOTPDaily, otpDay - now.Sub(num.sent[0])}
		}
	}
	if num != nil && num.code != nil && num.code.claimed {
		return nil, &LimitError{ErrOTPWait, otpEvery}
	}
	if len(s.hourly) >= otpPerHour {
		return nil, &LimitError{ErrBusy, time.Hour - now.Sub(s.hourly[0])}
	}
	if num == nil {
		if len(s.numbers) >= signupMax {
			return nil, &LimitError{ErrBusy, otpEvery}
		}
		num = &otpNumber{}
		s.numbers[p] = num
	}
	num.sent = append(num.sent, now)
	s.hourly = append(s.hourly, now)
	num.code = &otpCode{hash: s.hash(p, code), lang: lang, expires: now.Add(otpFor)}
	return &OTP{Phone: p, Code: code, Text: otpMessage(code, lang), Expires: num.code.expires, ResendAt: now.Add(otpEvery)}, nil
}

// DropOTP forgets the live code of phone, as when WhatsApp could not deliver it. What it counted
// against the limits stays counted.
func (a *Agent) DropOTP(phone string) {
	s := &a.su
	s.mu.Lock()
	defer s.mu.Unlock()
	if num := s.numbers[phone]; num != nil && num.code != nil && !num.code.claimed {
		num.code = nil
	}
}

// otpDigits is the code as typed, in any digits, with spaces or dashes; "" when it is not 6 digits.
func otpDigits(code string) string {
	var b strings.Builder
	for _, r := range nlu.Translit(code) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-':
		default:
			return ""
		}
	}
	if b.Len() != 6 {
		return ""
	}
	return b.String()
}

// VerifyOTP checks the code typed for phone. A number with no shop gets a new one, in the language
// the code was asked in; a number that is a member of a shop, owner or helper, signs in to it.
// signIn saves the session; the code is used up only once that worked. otpTries wrong codes drop
// the code.
func (a *Agent) VerifyOTP(ctx context.Context, phone, code string, now time.Time, signIn func(SignIn) error) (*SignIn, error) {
	p, ok := SignupPhone(phone)
	if !ok {
		return nil, ErrBadPhone
	}
	code = otpDigits(code)
	if code == "" {
		return nil, ErrBadCode
	}
	s := &a.su
	s.mu.Lock()
	s.init()
	s.sweep(now)
	var c *otpCode
	if num := s.numbers[p]; num != nil {
		c = num.code
	}
	if c == nil || c.claimed || !now.Before(c.expires) {
		s.mu.Unlock()
		return nil, ErrOTPNone
	}
	if !hmac.Equal(s.hash(p, code), c.hash) {
		c.tries++
		left := otpTries - c.tries
		if left <= 0 {
			s.numbers[p].code = nil
		}
		s.mu.Unlock()
		if left <= 0 {
			return nil, ErrOTPLocked
		}
		return nil, &WrongCodeError{left}
	}
	c.claimed = true
	made, lang := c.made, c.lang
	s.mu.Unlock()

	in, err := a.signInAs(ctx, p, lang, made, c, signIn)
	s.mu.Lock()
	defer s.mu.Unlock()
	c.claimed = false
	if err != nil {
		return nil, err
	}
	if num := s.numbers[p]; num != nil && num.code == c {
		num.code = nil
	}
	return in, nil
}

func (a *Agent) signInAs(ctx context.Context, phone, lang string, made int64, c *otpCode, signIn func(SignIn) error) (*SignIn, error) {
	shop, member, err := a.Store.MemberByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	isNew := shop == nil || shop.ID == made
	if isNew {
		shop, member, err = a.signupShop(ctx, phone, lang, shop)
		if shop != nil {
			a.su.mu.Lock()
			c.made = shop.ID
			a.su.mu.Unlock()
			a.changed(shop.ID)
		}
		if err != nil {
			return nil, err
		}
	}
	in := SignIn{ShopID: shop.ID, MemberID: member.ID, Role: member.Role, New: isNew, Phone: phone}
	if err := signIn(in); err != nil {
		return nil, err
	}
	return &in, nil
}

// signupShop makes a signed-up number's shop and its owner, in lang ("" leaves it to setup), or
// finishes shop, made by an earlier try. The shop is returned once it exists, even with an error.
func (a *Agent) signupShop(ctx context.Context, phone, lang string, shop *store.Shop) (*store.Shop, *store.Member, error) {
	if shop == nil {
		var err error
		if shop, err = a.Store.CreateShop(ctx, phone); err != nil {
			return nil, nil, err
		}
	}
	owner, err := a.Store.Owner(ctx, shop.ID)
	if err != nil {
		return shop, nil, err
	}
	if owner == nil {
		return shop, nil, store.ErrNotFound
	}
	if lang != "" {
		if err := a.Store.SetLang(ctx, shop.ID, lang); err != nil {
			return shop, nil, err
		}
	}
	return shop, owner, nil
}

// Stranger answers a number that belongs to no shop: where to sign up, once a day. nil means stay
// quiet. Nothing about the number is written down.
func (a *Agent) Stranger(phone, text string, now time.Time) *Reply {
	s := &a.su
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init()
	s.sweep(now)
	if _, ok := s.strangers[phone]; ok {
		return nil
	}
	if len(s.strangers) >= signupMax {
		return nil
	}
	s.strangers[phone] = now
	// Hindi only when the message reads as Hindi; "Hi", "hello" or an unclear message gets English.
	lang := "en"
	if nlu.DetectLang(text) == "hi" {
		lang = "hi"
	}
	r := rNotSignedUp
	if a.SignupURL != "" {
		r = r.then(rSignupAt.shows(a.SignupURL))
	}
	r = r.then(rLinkHint)
	return sayRich(r, lang).with("not_signed_up", nil)
}
