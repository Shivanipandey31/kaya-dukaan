package web

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

const (
	codesPerClient   = 20
	verifysPerClient = 30
	linksPerClient   = 20
	clientWindow     = time.Hour
	limitClients     = 10000
	sendTimeout      = 20 * time.Second
)

// sendKey groups the clients that ask Kaya to send codes: an IPv6 network by its /48, which one
// home or company usually gets whole, so a single network cannot use up Kaya's hourly codes from
// thousands of its /64s; an IPv4 address on its own, since a mobile carrier puts many people behind one.
func sendKey(addr netip.Addr) string {
	if addr = addr.Unmap(); addr.Is6() && !addr.IsLoopback() {
		p, _ := addr.Prefix(48)
		return p.String()
	}
	return loginKey(addr)
}

// clientLimiter allows a number of calls per client in every window, so one person cannot send
// codes to many numbers or guess codes for many numbers. Past limitClients clients, new ones wait.
type clientLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

// take records a call from key, or says how long until it may make one.
func (l *clientLimiter) take(key string, limit int, now time.Time) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hits == nil {
		l.hits = map[string][]time.Time{}
	}
	for k, ts := range l.hits {
		kept := ts[:0]
		for _, t := range ts {
			if now.Sub(t) < clientWindow {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			delete(l.hits, k)
		} else {
			l.hits[k] = kept
		}
	}
	ts := l.hits[key]
	if len(ts) >= limit {
		return clientWindow - now.Sub(ts[0]), false
	}
	if len(ts) == 0 && len(l.hits) >= limitClients {
		return time.Minute, false
	}
	l.hits[key] = append(ts, now)
	return 0, true
}

func (s *Server) signupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/otp/start", s.otpStart)
	mux.HandleFunc("POST /api/auth/otp/verify", s.otpVerify)
	mux.HandleFunc("POST /api/auth/whatsapp/link-code", s.signedIn(s.linkCode))
	mux.HandleFunc("DELETE /api/auth/whatsapp/link", s.signedIn(s.unlinkWhatsApp))
}

// kayaNumber is Kaya's own WhatsApp number while it is linked and connected, "" otherwise.
func (s *Server) kayaNumber() string {
	if s.WA == nil || !s.WA.Connected() {
		return ""
	}
	return s.WA.Status().Phone
}

func retryAfter(w http.ResponseWriter, status int, code, msg string, after time.Duration) {
	secs := int(math.Ceil(after.Seconds()))
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	writeJSON(w, status, map[string]any{"error": code, "message": msg, "retry_after": secs})
}

// otpStart has Kaya send a 6-digit code on WhatsApp to the number typed. The answer is the same
// whether the number has a shop or not.
func (s *Server) otpStart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.kayaNumber() == "" {
		fail(w, http.StatusServiceUnavailable, "whatsapp_off", "Kaya's WhatsApp is not connected right now, so no code can be sent")
		return
	}
	var body struct {
		Phone string `json:"phone"`
		Lang  string `json:"lang"`
	}
	if err := decodeSmall(w, r, &body); err != nil {
		fail(w, http.StatusBadRequest, "bad_phone", "send the phone number as JSON: {\"phone\": \"9812345678\"}")
		return
	}
	if _, ok := agent.SignupPhone(body.Phone); !ok {
		fail(w, http.StatusBadRequest, "bad_phone", agent.ErrBadPhone.Error())
		return
	}
	now := time.Now()
	if after, ok := s.codeSends.take(sendKey(s.clientAddr(r)), codesPerClient, now); !ok {
		retryAfter(w, http.StatusTooManyRequests, "too_many", "too many codes asked for from here, try again later", after)
		return
	}
	otp, err := s.Agent.StartOTP(body.Phone, body.Lang, now)
	var limit *agent.LimitError
	switch {
	case errors.As(err, &limit) && errors.Is(err, agent.ErrOTPWait):
		retryAfter(w, http.StatusTooManyRequests, "wait", err.Error(), limit.After)
		return
	case errors.As(err, &limit) && errors.Is(err, agent.ErrOTPDaily):
		retryAfter(w, http.StatusTooManyRequests, "too_many", err.Error(), limit.After)
		return
	case errors.As(err, &limit):
		retryAfter(w, http.StatusServiceUnavailable, "busy", err.Error(), limit.After)
		return
	case errors.Is(err, agent.ErrBadPhone):
		fail(w, http.StatusBadRequest, "bad_phone", err.Error())
		return
	case err != nil:
		s.broke(w, "signup", err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), sendTimeout)
	defer cancel()
	if err := s.WA.SendText(ctx, otp.Phone, otp.Text); err != nil {
		s.Agent.DropOTP(otp.Phone)
		s.Log.Warn("sign-in code not sent", "phone", store.MaskPhone(otp.Phone), "err", err)
		fail(w, http.StatusServiceUnavailable, "send_failed", "Kaya could not send the code on WhatsApp, try again in a minute")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sent":         true,
		"phone":        otp.Phone,
		"expires_at":   otp.Expires,
		"resend_after": int(otp.ResendAt.Sub(now).Seconds()),
	})
}

// otpVerify checks the code typed and signs in: the app gets a session token, the website a cookie.
func (s *Server) otpVerify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var body struct {
		Phone  string `json:"phone"`
		Code   string `json:"code"`
		Client string `json:"client"`
		Device string `json:"device"`
	}
	if err := decodeSmall(w, r, &body); err != nil {
		fail(w, http.StatusBadRequest, "bad_code", "send the phone number and the code as JSON")
		return
	}
	if body.Client != "app" && body.Client != "web" {
		fail(w, http.StatusBadRequest, "bad_client", "client is app or web")
		return
	}
	// The website's cookie may only be set for Kaya's own sign-in page.
	if body.Client == "web" && !sameOrigin(r) {
		fail(w, http.StatusForbidden, "cross_site", "sign in from Kaya's own page")
		return
	}
	now := time.Now()
	if after, ok := s.codeChecks.take(loginKey(s.clientAddr(r)), verifysPerClient, now); !ok {
		retryAfter(w, http.StatusTooManyRequests, "too_many", "too many codes tried from here, try again later", after)
		return
	}
	var token string
	in, err := s.Agent.VerifyOTP(r.Context(), body.Phone, body.Code, now, func(in agent.SignIn) error {
		var err error
		token, err = s.startSession(w, r, in.ShopID, in.MemberID, in.Phone, body.Client, deviceName(body.Device))
		return err
	})
	var wrong *agent.WrongCodeError
	switch {
	case errors.Is(err, agent.ErrBadPhone):
		fail(w, http.StatusBadRequest, "bad_phone", err.Error())
		return
	case errors.Is(err, agent.ErrBadCode):
		fail(w, http.StatusBadRequest, "bad_code", err.Error())
		return
	case errors.As(err, &wrong):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "wrong_code", "message": err.Error(), "tries_left": wrong.Left})
		return
	case errors.Is(err, agent.ErrOTPLocked):
		fail(w, http.StatusTooManyRequests, "too_many_tries", err.Error())
		return
	case errors.Is(err, agent.ErrOTPNone):
		fail(w, http.StatusGone, "code_expired", err.Error())
		return
	case err != nil:
		s.broke(w, "signup", err)
		return
	}
	link, err := s.needsWhatsAppLink(r.Context(), in.ShopID, in.MemberID, in.Role)
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	out := map[string]any{
		"signed_in": true, "shop_id": in.ShopID, "member_id": in.MemberID, "role": in.Role, "new": in.New,
		"link_whatsapp": link,
	}
	if token != "" {
		out["session"] = token
	}
	writeJSON(w, http.StatusOK, out)
}

// needsWhatsAppLink says if signing in goes on to the step that links the owner's WhatsApp: only
// for an owner whose shop has no WhatsApp yet, neither chatted from the sign-in number nor linked.
// Anyone else goes straight to the khata; the owner can still link from Settings.
func (s *Server) needsWhatsAppLink(ctx context.Context, shopID, memberID int64, role string) (bool, error) {
	if role != store.RoleOwner {
		return false, nil
	}
	chatted, err := s.Store.ChattedOnWhatsApp(ctx, shopID)
	if err != nil || chatted {
		return false, err
	}
	m, err := s.Store.Member(ctx, shopID, memberID)
	if err != nil {
		return false, err
	}
	return m == nil || m.WAPhone == "", nil
}

// linkCode is the step after signing in: a code the owner sends to Kaya from the WhatsApp they
// will chat from, with a wa.me link that fills it in. That number then becomes the owner's.
func (s *Server) linkCode(w http.ResponseWriter, r *http.Request) {
	x := sessionFrom(r.Context())
	if x.Role != store.RoleOwner {
		fail(w, http.StatusForbidden, "owner_only", "only the owner can link a WhatsApp")
		return
	}
	shop, err := s.Store.Shop(r.Context(), x.ShopID)
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	if shop == nil {
		fail(w, http.StatusUnauthorized, "login", "sign in first")
		return
	}
	kaya := s.kayaNumber()
	if kaya == "" {
		fail(w, http.StatusServiceUnavailable, "whatsapp_off", "Kaya's WhatsApp is not connected right now")
		return
	}
	now := time.Now()
	if after, ok := s.linkCodes.take(loginKey(s.clientAddr(r)), linksPerClient, now); !ok {
		retryAfter(w, http.StatusTooManyRequests, "too_many", "too many link codes asked for from here, try again later", after)
		return
	}
	c, err := s.Agent.NewLinkCode(shop.ID, x.MemberID, shop.Lang, now)
	var limit *agent.LimitError
	if errors.As(err, &limit) {
		retryAfter(w, http.StatusTooManyRequests, "too_many", err.Error(), limit.After)
		return
	}
	if err != nil {
		s.broke(w, "link", err)
		return
	}
	link := "https://wa.me/" + kaya + "?text=" + strings.ReplaceAll(url.QueryEscape(c.Text), "+", "%20")
	out := map[string]any{"code": c.Code, "message": c.Text, "wa_link": link, "kaya_number": kaya, "expires_at": c.Expires}
	// On a laptop the owner scans this with their phone to open the chat there.
	if png, err := qrcode.Encode(link, qrcode.Medium, 320); err == nil {
		out["wa_qr"] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	}
	writeJSON(w, http.StatusOK, out)
}

// unlinkWhatsApp takes back the owner's linked WhatsApp; Kaya then chats with the sign-in number.
func (s *Server) unlinkWhatsApp(w http.ResponseWriter, r *http.Request) {
	x := sessionFrom(r.Context())
	if x.Role != store.RoleOwner {
		fail(w, http.StatusForbidden, "owner_only", "only the owner can unlink a WhatsApp")
		return
	}
	shop, err := s.Store.Shop(r.Context(), x.ShopID)
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	lang := ""
	if shop != nil {
		lang = shop.Lang
	}
	err = s.Agent.UnlinkWhatsApp(r.Context(), x.ShopID, x.MemberID, lang)
	if errors.Is(err, store.ErrNotFound) {
		fail(w, http.StatusNotFound, "not_linked", "no other WhatsApp is linked")
		return
	}
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// decodeSmall reads a sign-in body, which is never more than a phone number and a code.
func decodeSmall(w http.ResponseWriter, r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(v)
}
