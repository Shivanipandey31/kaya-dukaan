package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// goods confirms from the stock tab that an order's goods came, which adds them to stock, or stops
// waiting for them. Helpers may, as they write stock on WhatsApp too.
func (s *Server) goods(drop bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.shopID(w, r)
		if !ok {
			return
		}
		orderID, err := strconv.ParseInt(r.PathValue("orderId"), 10, 64)
		if err != nil {
			fail(w, http.StatusBadRequest, "bad_order", "order id must be a number")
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
		reply, err := s.Agent.Goods(ctx, id, orderID, who, drop)
		if errors.Is(err, store.ErrNotFound) {
			fail(w, http.StatusNotFound, "no_order", "no goods awaited for that order in this shop")
			return
		}
		if err != nil {
			s.broke(w, "agent", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"reply": reply})
	}
}
