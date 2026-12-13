package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// customerPhone saves (PUT) or clears (DELETE) the number Kaya sends a customer's reminders to. The
// app picks it from the phone's contacts and sends only the one number the owner chose. A number
// already saved for another customer answers 409 phone_saved with that customer's name, and is
// saved once the owner confirms with "shared": true.
func (s *Server) customerPhone(w http.ResponseWriter, r *http.Request) {
	id, ok := s.shopID(w, r)
	if !ok {
		return
	}
	customerID, err := strconv.ParseInt(r.PathValue("customerId"), 10, 64)
	if err != nil {
		fail(w, http.StatusBadRequest, "bad_customer", "customer id must be a number")
		return
	}
	var phone string
	var shared bool
	if r.Method == http.MethodPut {
		var body struct {
			Phone  string `json:"phone"`
			Shared bool   `json:"shared"`
		}
		if err := decodeJSON(w, r, &body); err != nil {
			if !tooLarge(w, err) {
				fail(w, http.StatusBadRequest, "bad_json", err.Error())
			}
			return
		}
		shared = body.Shared
		if phone, ok = agent.SignupPhone(body.Phone); !ok {
			fail(w, http.StatusBadRequest, "bad_phone", "an Indian mobile number is needed, like 98123 45678")
			return
		}
	}
	ctx := r.Context()
	if s.settingsOff(ctx, w, id) {
		return
	}
	who, err := s.writer(ctx, id)
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	var by *int64
	if who != nil {
		by = &who.ID
	}
	changed, err := s.Store.SetCustomerPhone(ctx, id, customerID, phone, shared, by)
	var taken *store.SharedPhoneError
	switch {
	case errors.As(err, &taken):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "phone_saved", "message": taken.Error(), "name": taken.Name})
		return
	case errors.Is(err, store.ErrNotFound):
		fail(w, http.StatusNotFound, "no_customer", "no customer with that id in this shop")
		return
	case errors.Is(err, store.ErrMemberPhone):
		fail(w, http.StatusConflict, "member_phone", "this number is the owner's or a helper's of this shop")
		return
	case err != nil:
		s.broke(w, "db", err)
		return
	}
	if changed {
		s.Notify(id)
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": customerID, "phone": store.LastFour(phone)})
}

// proposePhone hands Kaya a number the app found in the phone's contacts for a customer or
// distributor she could not message. She asks the owner in the chat, with the contact's name and
// the last four digits, and saves it and sends only on haan.
func (s *Server) proposePhone(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.shopID(w, r)
		if !ok {
			return
		}
		target, err := strconv.ParseInt(r.PathValue("targetId"), 10, 64)
		if err != nil {
			fail(w, http.StatusBadRequest, "bad_"+kind, kind+" id must be a number")
			return
		}
		var body struct {
			Phone   string `json:"phone"`
			Contact string `json:"contact"`
			Lang    string `json:"lang"`
		}
		if err := decodeJSON(w, r, &body); err != nil {
			if !tooLarge(w, err) {
				fail(w, http.StatusBadRequest, "bad_json", err.Error())
			}
			return
		}
		phone, ok := agent.SignupPhone(body.Phone)
		if !ok {
			fail(w, http.StatusBadRequest, "bad_phone", "an Indian mobile number is needed, like 98123 45678")
			return
		}
		ctx := r.Context()
		if s.settingsOff(ctx, w, id) {
			return
		}
		who, err := s.writer(ctx, id)
		if err != nil {
			s.broke(w, "db", err)
			return
		}
		reply, err := s.Agent.ProposePhone(ctx, id, agent.Proposal{
			Kind: kind, ID: target, Phone: phone, Contact: deviceName(body.Contact), Member: who, Lang: sttLang(body.Lang),
		})
		switch {
		case errors.Is(err, store.ErrNotFound):
			fail(w, http.StatusNotFound, "no_"+kind, "no "+kind+" with that id in this shop")
		case errors.Is(err, store.ErrMemberPhone):
			fail(w, http.StatusConflict, "member_phone", "this number is the owner's or a helper's of this shop")
		case errors.Is(err, agent.ErrOwnerOnly):
			fail(w, http.StatusForbidden, "owner_only", "only the owner can do this")
		case err != nil:
			s.broke(w, "agent", err)
		default:
			s.Notify(id)
			writeJSON(w, http.StatusOK, map[string]any{"reply": reply})
		}
	}
}
