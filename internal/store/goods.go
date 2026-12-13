package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/dhananjay6561/kaya-dukaan/internal/limits"
	"github.com/dhananjay6561/kaya-dukaan/internal/units"
)

// What an order's goods are, as stored. GoodsNone is an order from before goods were tracked.
const (
	GoodsNone     = "none"
	GoodsAwaited  = "awaited"
	GoodsReceived = "received"
	GoodsDropped  = "dropped"
)

// AddProduct gives the shop a product it did not have, counted in unit, with no stock and no
// distributor yet. A product of the same name, or with it as an alias, is returned as it is, any
// case, with created false.
func (s *Store) AddProduct(ctx context.Context, shopID int64, name, unit string, reorderQty float64) (id int64, created bool, err error) {
	reorderQty = units.Round(reorderQty)
	if !limits.QtyOK(reorderQty) {
		reorderQty = 0
	}
	err = s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
SELECT id FROM products WHERE shop_id = $1
  AND (lower(name) = lower($2) OR EXISTS (SELECT 1 FROM unnest(aliases) a WHERE lower(a) = lower($2)))
ORDER BY id LIMIT 1`, shopID, name).Scan(&id)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		created = true
		return tx.QueryRow(ctx, `
INSERT INTO products (shop_id, name, aliases, unit, reorder_qty) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			shopID, name, []string{strings.ToLower(name)}, unit, reorderQty).Scan(&id)
	})
	return id, created, err
}

// AddDistributor gives the shop a distributor it did not have. One of the same name, any case, is
// returned as it is, with created false.
func (s *Store) AddDistributor(ctx context.Context, shopID int64, name string) (d Distributor, created bool, err error) {
	err = s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `SELECT id, name, COALESCE(phone, '') FROM distributors WHERE shop_id = $1 AND lower(name) = lower($2) ORDER BY id LIMIT 1`,
			shopID, name).Scan(&d.ID, &d.Name, &d.Phone)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		created = true
		d = Distributor{Name: name}
		return tx.QueryRow(ctx, `INSERT INTO distributors (shop_id, name) VALUES ($1, $2) RETURNING id`, shopID, name).Scan(&d.ID)
	})
	return d, created, err
}

// LinkDistributor makes a distributor the one a product is ordered from, only when it has none.
func (s *Store) LinkDistributor(ctx context.Context, shopID, productID, distributorID int64) (bool, error) {
	tag, err := s.shop(shopID).exec(ctx, `
UPDATE products p SET distributor_id = d.id FROM distributors d
WHERE p.id = $2 AND p.shop_id = $1 AND p.distributor_id IS NULL AND d.id = $3 AND d.shop_id = $1`, shopID, productID, distributorID)
	return tag.RowsAffected() == 1, err
}

// SetPhone saves the WhatsApp number of one of the shop's distributors.
// A number of the shop's own owner or helper is refused with ErrMemberPhone, as for a customer.
func (s *Store) SetPhone(ctx context.Context, shopID, distributorID int64, phone string) error {
	return s.inShop(ctx, shopID, func(tx pgx.Tx) error {
		if err := checkPhone(ctx, tx, shopID, phone); err != nil {
			return err
		}
		return changed(tx.Exec(ctx, `UPDATE distributors SET phone = $3 WHERE id = $2 AND shop_id = $1`, shopID, distributorID, phone))
	})
}

// Awaited is an order whose goods have not come yet.
type Awaited struct {
	ID            int64     `json:"id"`
	ProductID     int64     `json:"product_id"`
	Product       string    `json:"product"`
	DistributorID int64     `json:"distributor_id"`
	Distributor   string    `json:"distributor"`
	Qty           float64   `json:"qty"`
	Unit          string    `json:"unit"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// AwaitedGoods lists the shop's orders whose goods are still to come, oldest first. An order for a
// product that was deleted is left out, since there is no stock to add to.
func (s *Store) AwaitedGoods(ctx context.Context, shopID int64) ([]Awaited, error) {
	return query(ctx, s.shop(shopID), `
SELECT o.id, p.id, p.name, d.id, d.name, o.qty, o.unit, o.status, o.created_at
FROM orders o JOIN products p ON p.id = o.product_id AND p.shop_id = o.shop_id
JOIN distributors d ON d.id = o.distributor_id AND d.shop_id = o.shop_id
WHERE o.shop_id = $1 AND o.goods = 'awaited' AND o.undone_at IS NULL
ORDER BY o.created_at, o.id`, []any{shopID}, func(r pgx.CollectableRow) (Awaited, error) {
		var a Awaited
		err := r.Scan(&a.ID, &a.ProductID, &a.Product, &a.DistributorID, &a.Distributor, &a.Qty, &a.Unit, &a.Status, &a.CreatedAt)
		return a, err
	})
}

// GoodsCame marks an awaited order's goods as come, with the stock move that added them, so undoing
// that move makes the order awaited again. ErrNotFound means it was no longer awaited.
func (s *Store) GoodsCame(ctx context.Context, shopID, orderID, moveID int64) error {
	return changed(s.shop(shopID).exec(ctx, `
UPDATE orders SET goods = 'received', goods_move_id = m.id, goods_at = now()
FROM stock_moves m
WHERE orders.id = $2 AND orders.shop_id = $1 AND orders.goods = 'awaited' AND orders.undone_at IS NULL
  AND m.id = $3 AND m.shop_id = $1`, shopID, orderID, moveID))
}

// DropGoods stops waiting for an order's goods, leaving stock as it is. The order itself stays.
func (s *Store) DropGoods(ctx context.Context, shopID, orderID int64) error {
	return changed(s.shop(shopID).exec(ctx, `
UPDATE orders SET goods = 'dropped', goods_at = now() WHERE id = $2 AND shop_id = $1 AND goods = 'awaited' AND undone_at IS NULL`, shopID, orderID))
}
