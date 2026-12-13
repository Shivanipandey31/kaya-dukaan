package web

import (
	"context"
	"net/http"
	"sort"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

func (s *Server) shopRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/auth/shops", s.signedIn(s.myShopList))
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
