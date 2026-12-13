package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// customerPhone saves (PUT) or clears (DELETE) the number Kaya sends a customer's reminders to. The
// owner's app matches the khata's name in the phone's contacts and sends just that one number. A
// number already saved for another customer of the shop answers 409 phone_saved with that
// customer's name. A saved number is shown and asked about once on WhatsApp before its first
// reminder.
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
	if r.Method == http.MethodPut {
		var body struct {
			Phone string `json:"phone"`
		}
		if err := decodeJSON(w, r, &body); err != nil {
			if !tooLarge(w, err) {
				fail(w, http.StatusBadRequest, "bad_json", err.Error())
			}
			return
		}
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
	changed, err := s.Store.SetCustomerPhone(ctx, id, customerID, phone, true, by)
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

// customersWithoutPhone lists the shop's khatas with no number, for the owner's app to look up in
// the phone's contacts. Only names and ids: the app never sends the contacts here.
func (s *Server) customersWithoutPhone(w http.ResponseWriter, r *http.Request) {
	id, ok := s.shopID(w, r)
	if !ok {
		return
	}
	list, err := s.Store.CustomersWithoutPhone(r.Context(), id)
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	if list == nil {
		list = []store.NoPhone{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"customers": list})
}
