package db

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

//go:embed roles.sql
var roles string

//go:embed rls.sql
var rls string

func Open(ctx context.Context, url string, log *slog.Logger) (*pgxpool.Pool, error) {
	var lastErr error
	for attempt := 1; attempt <= 30; attempt++ {
		pool, err := pgxpool.New(ctx, url)
		if err == nil {
			if err = pool.Ping(ctx); err == nil {
				return pool, nil
			}
			pool.Close()
		}
		lastErr = err
		log.Info("waiting for postgres", "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, fmt.Errorf("postgres not reachable: %w", lastErr)
}

// Migrate creates the tables, the kaya_app and kaya_system roles and the row-level security
// policies. It refuses to finish when the roles cannot be set up, so the app never runs without them.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, schema); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, roles); err != nil {
		return rolesErr(err)
	}
	if _, err := pool.Exec(ctx, rls); err != nil {
		return err
	}
	return checkRoles(ctx, pool)
}

func rolesErr(err error) error {
	return fmt.Errorf("row-level security needs the roles kaya_app and kaya_system (BYPASSRLS), and the database user must be "+
		"a member of both: connect once as a superuser, or have one run "+
		"CREATE ROLE kaya_app NOLOGIN; CREATE ROLE kaya_system NOLOGIN BYPASSRLS; GRANT kaya_app, kaya_system TO <user>: %w", err)
}

func checkRoles(ctx context.Context, pool *pgxpool.Pool) error {
	var appSuper, appBypass, sysBypass bool
	err := pool.QueryRow(ctx, `
SELECT a.rolsuper, a.rolbypassrls, s.rolbypassrls
FROM pg_roles a, pg_roles s WHERE a.rolname = 'kaya_app' AND s.rolname = 'kaya_system'`).Scan(&appSuper, &appBypass, &sysBypass)
	if err != nil {
		return rolesErr(err)
	}
	if appSuper || appBypass {
		return errors.New("role kaya_app must not be a superuser or have BYPASSRLS, or row-level security does nothing")
	}
	if !sysBypass {
		return errors.New("role kaya_system needs BYPASSRLS")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE kaya_app; SET LOCAL ROLE kaya_system`); err != nil {
		return rolesErr(err)
	}
	return nil
}
