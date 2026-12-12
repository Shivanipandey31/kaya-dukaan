package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
)

func (s *Server) signupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/whatsapp/start", s.signupStart)
	mux.HandleFunc("POST /api/auth/whatsapp/status", s.signupStatus)
}

// signupStart gives the app or website a code to send to Kaya on WhatsApp from the number typed,
// and a wa.me link that opens the chat with the message filled in.
func (s *Server) signupStart(w http.ResponseWriter, r *http.Request) {
	if s.WA == nil || !s.WA.Connected() || s.WA.Status().Phone == "" {
		fail(w, http.StatusServiceUnavailable, "whatsapp_off", "Kaya's WhatsApp is not connected right now")
		return
	}
	var body struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, "bad_phone", "send the phone number as JSON: {\"phone\": \"9812345678\"}")
		return
	}
	st, err := s.Agent.StartSignup(body.Phone, time.Now())
	switch {
	case errors.Is(err, agent.ErrBadPhone):
		fail(w, http.StatusBadRequest, "bad_phone", err.Error())
		return
	case errors.Is(err, agent.ErrTooManyCodes), errors.Is(err, agent.ErrBusy):
		fail(w, http.StatusTooManyRequests, "too_many", err.Error())
		return
	case err != nil:
		fail(w, http.StatusInternalServerError, "signup", err.Error())
		return
	}
	kaya := s.WA.Status().Phone
	text := "KAYA " + st.Code
	writeJSON(w, http.StatusOK, map[string]any{
		"token":       st.Token,
		"code":        st.Code,
		"phone":       st.Phone,
		"expires_at":  st.Expires,
		"kaya_number": kaya,
		"message":     text,
		"wa_link":     "https://wa.me/" + kaya + "?text=" + strings.ReplaceAll(url.QueryEscape(text), "+", "%20"),
	})
}

// signupStatus tells the page that started a sign-up whether the code has arrived on WhatsApp.
func (s *Server) signupStatus(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil || body.Token == "" {
		fail(w, http.StatusBadRequest, "bad_token", "send the token from start as JSON")
		return
	}
	writeJSON(w, http.StatusOK, s.Agent.SignupStatus(body.Token, time.Now()))
}
