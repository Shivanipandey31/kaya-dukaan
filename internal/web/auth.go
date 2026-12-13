package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io/fs"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

const (
	userCookie     = "kd_session"
	userHostCookie = "__Host-kd_session"
	// sessionKeep is how long a session lasts unused; every use (checked at most every
	// sessionTouch) keeps it that much longer, so a shop that opens Kaya now and then stays signed in.
	sessionKeep  = 60 * 24 * time.Hour
	sessionTouch = 10 * time.Minute
)

type sessionKey struct{}

// newSessionToken is a random token and the hash that is kept of it.
func newSessionToken() (token, hash string) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, sessionHash(token)
}

func sessionHash(token string) string {
	sum := sha256.Sum256([]byte("kaya-session:" + token))
	return hex.EncodeToString(sum[:])
}

// sessionToken is the token a request carries: "Authorization: Bearer" from the app, the cookie
// from the website. cookie says which, because only a cookie needs the cross-site check.
func sessionToken(r *http.Request) (token string, cookie bool) {
	if h := r.Header.Get("Authorization"); len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:]), false
	}
	// Over https only the __Host- cookie counts: a plain one could have been set over http by
	// someone on the same network, to sign this browser in to their own shop.
	name := userCookie
	if secure(r) {
		name = userHostCookie
	}
	c, err := r.Cookie(name)
	if err != nil {
		return "", false
	}
	return c.Value, true
}

// session is the request's live session, nil when it has none. A cookie on a request that changes
// something must come from this site's own pages.
func (s *Server) session(w http.ResponseWriter, r *http.Request) (*store.Session, bool) {
	token, cookie := sessionToken(r)
	if token == "" || s.Store == nil {
		return nil, true
	}
	if cookie && r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
		fail(w, http.StatusForbidden, "cross_site", "changes must come from Kaya's own pages")
		return nil, false
	}
	now := time.Now()
	x, err := s.Store.SessionByToken(r.Context(), sessionHash(token), now, sessionTouch, sessionKeep)
	if err != nil {
		s.broke(w, "db", err)
		return nil, false
	}
	// A used session lives 60 more days; when it was just moved on, so is the website's cookie.
	if cookie && x != nil && x.LastSeen.Equal(now) {
		http.SetCookie(w, userCookieFor(r, token, int(sessionKeep.Seconds())))
	}
	return x, true
}

func sessionFrom(ctx context.Context) *store.Session {
	x, _ := ctx.Value(sessionKey{}).(*store.Session)
	return x
}

// signedIn wraps a handler that needs a session, in either login mode. The session opens the shop
// in ?shop= when its number is in it (403 not_your_shop otherwise), or else the shop it signed in to,
// or else the first of the number's shops.
func (s *Server) signedIn(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		x, ok := s.session(w, r)
		if !ok {
			return
		}
		if x == nil {
			fail(w, http.StatusUnauthorized, "login", "sign in first")
			return
		}
		want := int64(0)
		if q := r.URL.Query().Get("shop"); q != "" {
			id, err := strconv.ParseInt(q, 10, 64)
			if err != nil {
				fail(w, http.StatusBadRequest, "bad_shop", "shop id must be a number")
				return
			}
			want = id
		}
		in, err := s.sessionIn(r.Context(), x, want)
		if err != nil {
			s.broke(w, "db", err)
			return
		}
		if in == nil {
			notYourShop(w)
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, in)))
	}
}

// sessionIn is the session as it opens a shop: shopID, or with 0 the shop it signed in to, or the
// first other shop of its number when it is no longer in that one. nil when the number is not in
// the shop. Every request checks this, so a number taken out of a shop loses it at once.
func (s *Server) sessionIn(ctx context.Context, x *store.Session, shopID int64) (*store.Session, error) {
	if shopID == 0 {
		shopID = x.HomeShop
		if x.Role == "" {
			shops, err := s.Store.PhoneShops(ctx, x.Phone)
			if err != nil || len(shops) == 0 {
				return nil, err
			}
			shopID = shops[0].Shop.ID
		}
	}
	m, err := s.Store.NumberMember(ctx, shopID, x.Phone)
	if err != nil || m == nil {
		return nil, err
	}
	in := *x
	in.ShopID, in.MemberID, in.Role = shopID, m.ID, m.Role
	return &in, nil
}

func notYourShop(w http.ResponseWriter) {
	fail(w, http.StatusForbidden, "not_your_shop", "this number is not in this shop any more: pick one of your shops")
}

// shopGate wraps the /api/shops/{id}/... routes. With WEB_LOGIN=required the request needs a
// session whose number is in that very shop, checked on every request; open, anyone may use any
// shop as before, and a session only says who is writing, in a shop its number is in.
func (s *Server) shopGate(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		x, ok := s.session(w, r)
		if !ok {
			return
		}
		if x == nil && s.LoginRequired {
			fail(w, http.StatusUnauthorized, "login", "sign in first")
			return
		}
		if x != nil {
			in, err := s.sessionIn(r.Context(), x, pathShop(r))
			if err != nil {
				s.broke(w, "db", err)
				return
			}
			if in == nil && s.LoginRequired {
				notYourShop(w)
				return
			}
			x = in
		}
		h(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, x)))
	}
}

// ownerGate is shopGate for what only the owner may do or see, as on WhatsApp: a session whose
// number is a helper in this shop gets 403 owner_only, even when it owns another shop. Without a
// session (WEB_LOGIN=open) it changes nothing.
func (s *Server) ownerGate(h http.HandlerFunc) http.HandlerFunc {
	return s.shopGate(func(w http.ResponseWriter, r *http.Request) {
		if x := sessionFrom(r.Context()); x != nil && x.Role != store.RoleOwner {
			fail(w, http.StatusForbidden, "owner_only", "only the owner can do this")
			return
		}
		h(w, r)
	})
}

func pathShop(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// adminOnly keeps Kaya's own WhatsApp link (its QR code, re-pairing, pairing codes) to whoever
// canLink, and a change to Kaya's own pages.
func (s *Server) adminOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !s.canLink(r) {
			fail(w, http.StatusForbidden, "admin_only", "only the Kaya admin can change Kaya's WhatsApp link: sign in at /admin, or open this page on the machine Kaya runs on")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
			fail(w, http.StatusForbidden, "cross_site", "link Kaya's WhatsApp from Kaya's own page")
			return
		}
		h(w, r)
	}
}

// canLink says who may link Kaya's number to a phone: the admin, signed in at /admin. Without
// ADMIN_PASSWORD and with WEB_LOGIN=open, also a page on the machine Kaya runs on, for a quick start
// on a laptop; a shop that signs in never can. Behind a proxy (TRUST_PROXY) every visitor can
// arrive from this machine, so then only the admin can.
func (s *Server) canLink(r *http.Request) bool {
	switch {
	case s.AdminPassword != "":
		return s.adminAuthed(r)
	case s.LoginRequired, len(s.TrustProxy) > 0:
		return false
	}
	return s.local(r)
}

// local reports whether r comes straight from this machine and is addressed to it by a loopback
// name. A tunnel here forwards other people's requests and says so in its headers, and a site that
// points its own name at 127.0.0.1 still sends that name as the host.
func (s *Server) local(r *http.Request) bool {
	if !s.clientAddr(r).IsLoopback() {
		return false
	}
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "Forwarded", "X-Real-Ip", "Cf-Connecting-Ip"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	a, err := netip.ParseAddr(host)
	return err == nil && a.IsLoopback()
}

// dashboard serves the dashboard page. With WEB_LOGIN=required a visitor with no session is sent to
// the sign-in page before any of it loads.
func (s *Server) dashboard(page fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if s.LoginRequired {
			x, ok := s.session(w, r)
			if !ok {
				return
			}
			if x == nil {
				http.Redirect(w, r, "/login.html", http.StatusFound)
				return
			}
		}
		http.ServeFileFS(w, r, page, "app.html")
	}
}

// loginGate is for routes that cost money or show every shop: with WEB_LOGIN=required they need a session.
func (s *Server) loginGate(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.LoginRequired {
			h(w, r)
			return
		}
		s.signedIn(h)(w, r)
	}
}

func userCookieFor(r *http.Request, value string, maxAge int) *http.Cookie {
	name := userCookie
	if secure(r) {
		name = userHostCookie
	}
	return &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true, Secure: secure(r), SameSite: http.SameSiteLaxMode}
}

// startSession signs a verified member in: the app gets the token to keep, the website a cookie.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, shopID, memberID int64, phone, client, device string) (string, error) {
	token, hash := newSessionToken()
	if _, err := s.Store.CreateSession(r.Context(), shopID, memberID, hash, phone, client, device, time.Now().Add(sessionKeep)); err != nil {
		return "", err
	}
	if client == "web" {
		http.SetCookie(w, userCookieFor(r, token, int(sessionKeep.Seconds())))
		return "", nil
	}
	return token, nil
}

// deviceName keeps what the app says it runs on short and printable.
func deviceName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == utf8.RuneError {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if r := []rune(s); len(r) > 60 {
		s = string(r[:60])
	}
	return s
}

func (s *Server) authRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/me", s.signedIn(s.me))
	mux.HandleFunc("GET /api/auth/sessions", s.signedIn(s.sessionList))
	mux.HandleFunc("DELETE /api/auth/sessions/{sid}", s.signedIn(s.endSession))
	mux.HandleFunc("POST /api/auth/logout", s.signedIn(s.logout))
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	x := sessionFrom(r.Context())
	shop, err := s.Store.Shop(r.Context(), x.ShopID)
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	if shop == nil {
		fail(w, http.StatusUnauthorized, "login", "sign in first")
		return
	}
	chatted, err := s.Store.ChattedOnWhatsApp(r.Context(), shop.ID)
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	linked := ""
	if x.Role == store.RoleOwner {
		m, err := s.Store.Member(r.Context(), shop.ID, x.MemberID)
		if err != nil {
			s.broke(w, "db", err)
			return
		}
		if m != nil && m.WAPhone != "" && len(m.WAPhone) >= 4 {
			linked = m.WAPhone[len(m.WAPhone)-4:]
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"shop_id": shop.ID, "member_id": x.MemberID, "role": x.Role, "session_id": x.ID,
		"shop_name": shop.Name, "owner_name": shop.OwnerName, "lang": shop.Lang, "onboarded": shop.Onboarded,
		"whatsapp_chatted": chatted, "whatsapp_linked": linked,
	})
}

type sessionView struct {
	store.Session
	Current bool `json:"current"`
}

// sessionList lists the devices signed in to the open shop. A session belongs to a number and opens
// all its shops, so the owner sees every device whose number is in this shop, wherever it signed
// in, and a helper sees their own number's.
func (s *Server) sessionList(w http.ResponseWriter, r *http.Request) {
	x := sessionFrom(r.Context())
	list, err := s.Store.ShopSessions(r.Context(), x.ShopID, ownPhone(x), time.Now())
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	out := make([]sessionView, 0, len(list))
	for _, v := range list {
		out = append(out, sessionView{v, v.ID == x.ID})
	}
	writeJSON(w, http.StatusOK, out)
}

// ownPhone is "" for an owner, who may see and sign out every device of the shop, or the number
// of a helper, who may only see and sign out their own.
func ownPhone(x *store.Session) string {
	if x.Role == store.RoleOwner {
		return ""
	}
	return x.Phone
}

// endSession signs a device out of every shop, since its session is one for all of them.
func (s *Server) endSession(w http.ResponseWriter, r *http.Request) {
	x := sessionFrom(r.Context())
	id, err := strconv.ParseInt(r.PathValue("sid"), 10, 64)
	if err != nil {
		fail(w, http.StatusBadRequest, "bad_session", "session id must be a number")
		return
	}
	if err := s.Store.EndShopSession(r.Context(), x.ShopID, ownPhone(x), id); err != nil {
		fail(w, http.StatusNotFound, "no_session", "no such session")
		return
	}
	if id == x.ID {
		http.SetCookie(w, userCookieFor(r, "", -1))
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	x := sessionFrom(r.Context())
	if err := s.Store.EndSession(r.Context(), x.HomeShop, x.ID); err != nil {
		s.broke(w, "db", err)
		return
	}
	http.SetCookie(w, userCookieFor(r, "", -1))
	w.WriteHeader(http.StatusNoContent)
}
