package store

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// inShop runs fn in a transaction as kaya_app with app.shop_id set, so Postgres row-level security
// only lets it read and write this shop's rows. Both settings end with the transaction, so a pooled
// connection never carries a shop into the next request.
func (s *Store) inShop(ctx context.Context, shopID int64, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('role', 'kaya_app', true), set_config('app.shop_id', $1, true)`,
			strconv.FormatInt(shopID, 10)); err != nil {
			return err
		}
		return fn(tx)
	})
}

// inSystem runs fn as kaya_system, which bypasses row-level security. Only the few calls that must
// work across shops use it: finding a shop by phone, listing shops, creating shops, the demo shop,
// the reminder queue and billing trials.
func (s *Store) inSystem(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL ROLE kaya_system`); err != nil {
			return err
		}
		return fn(tx)
	})
}

type scope func(ctx context.Context, fn func(pgx.Tx) error) error

func (s *Store) shop(shopID int64) scope {
	return func(ctx context.Context, fn func(pgx.Tx) error) error { return s.inShop(ctx, shopID, fn) }
}

func (s *Store) system() scope { return s.inSystem }

func (sc scope) exec(ctx context.Context, sql string, args ...any) (tag pgconn.CommandTag, err error) {
	err = sc(ctx, func(tx pgx.Tx) error {
		tag, err = tx.Exec(ctx, sql, args...)
		return err
	})
	return tag, err
}

type scopedRow struct {
	ctx  context.Context
	sc   scope
	sql  string
	args []any
}

func (r scopedRow) Scan(dest ...any) error {
	return r.sc(r.ctx, func(tx pgx.Tx) error { return tx.QueryRow(r.ctx, r.sql, r.args...).Scan(dest...) })
}

func (sc scope) row(ctx context.Context, sql string, args ...any) pgx.Row {
	return scopedRow{ctx, sc, sql, args}
}

func query[T any](ctx context.Context, sc scope, sql string, args []any, scan pgx.RowToFunc[T]) (list []T, err error) {
	err = sc(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		list, err = pgx.CollectRows(rows, scan)
		return err
	})
	return list, err
}
