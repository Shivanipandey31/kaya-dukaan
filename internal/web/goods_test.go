package web

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/dhananjay6561/kaya-dukaan/internal/agent"
	"github.com/dhananjay6561/kaya-dukaan/internal/nlu"
)

func TestTheStockTabAddsAwaitedGoodsOnce(t *testing.T) {
	st := testStore(t)
	s, ts := newTestServer(t, nil)
	s.Store = st
	s.Agent = &agent.Agent{Store: st, Fallback: nlu.Rules{}, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), RateLimit: 1000}
	ctx := context.Background()
	sh, err := st.CreateShop(ctx, "919800000321")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.FinishOnboarding(ctx, sh.ID, "Naya Kirana", "", "hi"); err != nil {
		t.Fatal(err)
	}
	other, err := st.CreateShop(ctx, "919800000322")
	if err != nil {
		t.Fatal(err)
	}
	pid, _, _ := st.AddProduct(ctx, sh.ID, "Aata", "kilo", 10)
	d, _, _ := st.AddDistributor(ctx, sh.ID, "Dhananjay")
	first, err := st.CreateOrder(ctx, sh.ID, d.ID, &pid, 10, "kilo", "order")
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.CreateOrder(ctx, sh.ID, d.ID, &pid, 5, "kilo", "order")
	if err != nil {
		t.Fatal(err)
	}
	post := func(shop, order int64, what string) int {
		t.Helper()
		code, _ := postJSON(t, fmt.Sprintf("%s/api/shops/%d/goods/%d/%s", ts.URL, shop, order, what), "")
		return code
	}
	if code := post(other.ID, first, "came"); code != http.StatusNotFound {
		t.Fatalf("another shop's came: %d", code)
	}
	if code := post(sh.ID, first, "came"); code != http.StatusOK {
		t.Fatalf("came: %d", code)
	}
	if code := post(sh.ID, first, "came"); code != http.StatusNotFound {
		t.Fatalf("came twice: %d", code)
	}
	if code := post(sh.ID, second, "drop"); code != http.StatusOK {
		t.Fatalf("drop: %d", code)
	}
	ps, _ := st.Products(ctx, sh.ID)
	if ps[0].Stock != 10 {
		t.Fatalf("stock %v, want 10 once", ps[0].Stock)
	}
	resp, err := http.Get(fmt.Sprintf("%s/api/shops/%d/state", ts.URL, sh.ID))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"awaited":null`) && !strings.Contains(string(body), `"awaited":[]`) {
		t.Fatalf("state still lists awaited goods: %d %s", resp.StatusCode, body)
	}
}
