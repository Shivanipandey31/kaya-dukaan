package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

// shopAddsPerNumber is how many shops one number may add from the dashboard in a clientWindow.
// MaxShops caps what it can own; this keeps a script from hammering the database.
const shopAddsPerNumber = 10

func (s *Server) shopRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/auth/shops", s.signedIn(s.myShopList))
	mux.HandleFunc("POST /api/auth/shops", s.signedIn(s.addShop))
}

// shopEntry is one shop of the signed-in number: its role there, and whether it is the shop the
// number's WhatsApp messages go to now.
type shopEntry struct {
	*store.Shop
	Role     string `json:"role"`
	WhatsApp bool   `json:"whatsapp_active"`
}

// numberShops lists the shops the session's number is in, in the order they were made, so the
// list does not move when WhatsApp switches.
func (s *Server) numberShops(ctx context.Context, x *store.Session) ([]shopEntry, error) {
	list, err := s.Store.PhoneShops(ctx, x.Phone)
	if err != nil || len(list) == 0 {
		return []shopEntry{}, err
	}
	active, err := s.whatsAppShop(ctx, x.Phone, list)
	if err != nil {
		return nil, err
	}
	out := make([]shopEntry, 0, len(list))
	for _, m := range list {
		shop := m.Shop
		if !m.Member.IsOwner() {
			v := *shop
			v.Phone = store.MaskPhone(v.Phone)
			shop = &v
		}
		out = append(out, shopEntry{Shop: shop, Role: m.Member.Role, WhatsApp: shop.ID == active})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// whatsAppShop is the shop the person's WhatsApp messages go to: the active shop of the number
// they chat from, which is the WhatsApp an owner linked when they sign in with another number.
func (s *Server) whatsAppShop(ctx context.Context, phone string, list []store.Membership) (int64, error) {
	chat := phone
	for _, m := range list {
		if m.Member.Phone == phone && m.Member.WAPhone != "" {
			chat = m.Member.WAPhone
			break
		}
	}
	if chat != phone {
		var err error
		if list, err = s.Store.PhoneShops(ctx, chat); err != nil || len(list) == 0 {
			return 0, err
		}
	}
	return list[0].Shop.ID, nil
}

func (s *Server) myShopList(w http.ResponseWriter, r *http.Request) {
	x := sessionFrom(r.Context())
	list, err := s.numberShops(r.Context(), x)
	if err != nil {
		s.broke(w, "db", err)
		return
	}
	owned := 0
	for _, e := range list {
		if e.Role == store.RoleOwner && !e.IsDemo {
			owned++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"shops": list, "owned": owned, "max_owned": agent.MaxShops})
}

// addShop is the dashboard's "nayi dukaan jodo": a shop with only a name, owned by the signed-in
// number, made from the shop that is open (?shop=). The page switches to it; WhatsApp stays where it is.
func (s *Server) addShop(w http.ResponseWriter, r *http.Request) {
	x := sessionFrom(r.Context())
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeSmall(w, r, &body); err != nil {
		fail(w, http.StatusBadRequest, "name_empty", "send the shop's name as JSON: {\"name\": \"Balaji Kirana\"}")
		return
	}
	if after, ok := s.shopAdds.take("shop-add:"+x.Phone, shopAddsPerNumber, time.Now()); !ok {
		retryAfter(w, http.StatusTooManyRequests, "too_many", "too many shops added from this number, try again later", after)
		return
	}
	shop, err := s.Agent.AddShop(r.Context(), x.Phone, x.ShopID, body.Name)
	switch {
	case errors.Is(err, agent.ErrShopNameEmpty):
		fail(w, http.StatusBadRequest, "name_empty", err.Error())
	case errors.Is(err, agent.ErrShopNameLong):
		fail(w, http.StatusBadRequest, "name_long", err.Error())
	case errors.Is(err, agent.ErrShopNameBad):
		fail(w, http.StatusBadRequest, "name_bad", err.Error())
	case errors.Is(err, agent.ErrShopNameTaken):
		fail(w, http.StatusConflict, "name_taken", err.Error())
	case errors.Is(err, store.ErrTooManyShops):
		fail(w, http.StatusConflict, "too_many_shops", fmt.Sprintf("a number can own at most %d shops", agent.MaxShops))
	case err != nil:
		s.broke(w, "db", err)
	case shop == nil:
		s.broke(w, "db", errors.New("the added shop is gone"))
	default:
		writeJSON(w, http.StatusCreated, shopEntry{Shop: shop, Role: store.RoleOwner})
	}
}
