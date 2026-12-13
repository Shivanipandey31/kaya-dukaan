package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dhananjay6561/kaya-dukaan/internal/dbtest"
)

func TestANewProductOrDistributorIsAddedOncePerShop(t *testing.T) {
	ctx := context.Background()
	st := New(dbtest.New(t))
	a, err := st.CreateShop(ctx, "919800000211")
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.CreateShop(ctx, "919800000212")
	if err != nil {
		t.Fatal(err)
	}
	id, created, err := st.AddProduct(ctx, a.ID, "Aata", "kilo", 10)
	if err != nil || !created {
		t.Fatalf("first add: %d %v %v", id, created, err)
	}
	for _, name := range []string{"aata", "AATA"} {
		if again, created, err := st.AddProduct(ctx, a.ID, name, "bori", 1); err != nil || created || again != id {
			t.Fatalf("%q added again: %d %v %v", name, again, created, err)
		}
	}
	var seeded int64
	if err := st.shop(a.ID).row(ctx, `INSERT INTO products (shop_id, name, aliases, unit) VALUES ($1, 'Cheeni', '{sugar}', 'kilo') RETURNING id`, a.ID).Scan(&seeded); err != nil {
		t.Fatal(err)
	}
	if got, created, err := st.AddProduct(ctx, a.ID, "Sugar", "kilo", 1); err != nil || created || got != seeded {
		t.Fatalf("an alias was added as a new product: %d %v %v", got, created, err)
	}
	if other, created, err := st.AddProduct(ctx, b.ID, "Aata", "kilo", 0); err != nil || !created || other == id {
		t.Fatalf("another shop's Aata was reused: %d %v %v", other, created, err)
	}
	ps, err := st.Products(ctx, a.ID)
	if err != nil || len(ps) != 2 {
		t.Fatalf("shop a has %+v (err %v)", ps, err)
	}

	d, created, err := st.AddDistributor(ctx, a.ID, "Dhananjay")
	if err != nil || !created {
		t.Fatalf("first distributor: %+v %v %v", d, created, err)
	}
	if again, created, err := st.AddDistributor(ctx, a.ID, "dhananjay"); err != nil || created || again.ID != d.ID {
		t.Fatalf("added again: %+v %v %v", again, created, err)
	}
	if ok, err := st.LinkDistributor(ctx, a.ID, id, d.ID); err != nil || !ok {
		t.Fatalf("link: %v %v", ok, err)
	}
	other, _, err := st.AddDistributor(ctx, a.ID, "Gupta Traders")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := st.LinkDistributor(ctx, a.ID, id, other.ID); err != nil || ok {
		t.Fatalf("a product's distributor was replaced: %v %v", ok, err)
	}
	bd, _, err := st.AddDistributor(ctx, b.ID, "Dhananjay")
	if err != nil || bd.ID == d.ID {
		t.Fatalf("shop b reused shop a's distributor: %+v %v", bd, err)
	}
	bp, _, _ := st.AddProduct(ctx, b.ID, "Maida", "kilo", 0)
	if ok, err := st.LinkDistributor(ctx, b.ID, bp, d.ID); err != nil || ok {
		t.Fatalf("shop b linked shop a's distributor: %v %v", ok, err)
	}
	if err := st.SetPhone(ctx, b.ID, d.ID, "919800000299"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("shop b set shop a's distributor's number: %v", err)
	}
	if err := st.SetPhone(ctx, a.ID, d.ID, "919800000299"); err != nil {
		t.Fatal(err)
	}
	ds, _ := st.Distributors(ctx, a.ID)
	if len(ds) != 2 || ds[0].Phone != "919800000299" {
		t.Fatalf("distributors: %+v", ds)
	}
}

func TestAwaitedGoodsComeOnceAndUndoMakesThemAwaitedAgain(t *testing.T) {
	ctx := context.Background()
	st := New(dbtest.New(t))
	sh, err := st.CreateShop(ctx, "919800000213")
	if err != nil {
		t.Fatal(err)
	}
	pid, _, _ := st.AddProduct(ctx, sh.ID, "Aata", "kilo", 0)
	did := mustDistributor(t, st, sh.ID)
	first, err := st.CreateOrder(ctx, sh.ID, did, &pid, 10, "kilo", "order")
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.CreateOrder(ctx, sh.ID, did, &pid, 5, "kilo", "order")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := st.AwaitedGoods(ctx, sh.ID); err != nil || len(got) != 2 || got[0].ID != first || got[0].Product != "Aata" || got[0].Distributor != "Gupta Traders" {
		t.Fatalf("awaited: %+v (err %v)", got, err)
	}
	move, _, _, err := st.MoveStock(ctx, sh.ID, pid, 10, "aata aa gaya")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.RecordAction(ctx, sh.ID, "stock", "Stock: +10 kilo Aata (aaya)", "stock_moves", move, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.GoodsCame(ctx, sh.ID, first, move); err != nil {
		t.Fatal(err)
	}
	if err := st.GoodsCame(ctx, sh.ID, first, move); !errors.Is(err, ErrNotFound) {
		t.Fatalf("goods came twice: %v", err)
	}
	if err := st.GoodsCame(ctx, sh.ID+1, second, move); err == nil {
		t.Fatal("another shop marked the goods as come")
	}
	if s, err := st.Summary(ctx, sh.ID, time.Now().Add(-time.Hour)); err != nil || s.GoodsAwaited != 1 {
		t.Fatalf("summary counts %d awaited (err %v), want 1", s.GoodsAwaited, err)
	}
	if _, err := st.UndoLast(ctx, sh.ID, time.Minute, UndoScope{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.AwaitedGoods(ctx, sh.ID); len(got) != 2 {
		t.Fatalf("after undoing the stock, %d orders are awaited, want 2", len(got))
	}
	if err := st.DropGoods(ctx, sh.ID, second); err != nil {
		t.Fatal(err)
	}
	if err := st.DropGoods(ctx, sh.ID, second); !errors.Is(err, ErrNotFound) {
		t.Fatalf("dropped twice: %v", err)
	}
	orders, _ := st.Orders(ctx, sh.ID, 5)
	goods := map[int64]string{}
	for _, o := range orders {
		goods[o.ID] = o.Goods
	}
	if goods[first] != GoodsAwaited || goods[second] != GoodsDropped {
		t.Fatalf("goods: %v", goods)
	}
	if ps, _ := st.Products(ctx, sh.ID); ps[0].Stock != 0 {
		t.Fatalf("stock %v after the undo, want 0", ps[0].Stock)
	}
}
