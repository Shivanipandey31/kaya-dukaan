package db

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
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

// Roles names the two roles row-level security uses in one database: the app role, which only
// sees the shop set for the transaction, and the system role for the few calls across shops. They
// are named after the database, so two databases on one server never share them.
func Roles(database string) (app, system string) {
	base := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' {
			return r
		}
		return '_'
	}, strings.ToLower(database))
	if base != database || len(base) > 40 {
		sum := sha256.Sum256([]byte(database))
		base = fmt.Sprintf("%.40s_%x", base, sum[:4])
	}
	return base + "_app", base + "_system"
}

// Migrate creates the tables, the two roles and the row-level security policies. It refuses to
// finish when the roles cannot be set up, so the app never runs without them.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, schema); err != nil {
		return err
	}
	var database, user string
	if err := pool.QueryRow(ctx, `SELECT current_database(), current_user`).Scan(&database, &user); err != nil {
		return err
	}
	app, system := Roles(database)
	names := strings.NewReplacer("__APP__", app, "__SYSTEM__", system)
	if _, err := pool.Exec(ctx, names.Replace(roles)); err != nil {
		return rolesErr(app, system, user, err)
	}
	if _, err := pool.Exec(ctx, names.Replace(rls)); err != nil {
		return err
	}
	return checkRoles(ctx, pool, app, system, user)
}

func rolesErr(app, system, user string, err error) error {
	return fmt.Errorf("row-level security needs the roles %[1]s and %[2]s (BYPASSRLS), and %[3]s must be "+
		"a member of both: connect once as a superuser, or have one run "+
		"CREATE ROLE %[1]s NOLOGIN; CREATE ROLE %[2]s NOLOGIN BYPASSRLS; GRANT %[1]s, %[2]s TO %[3]s: %[4]w", app, system, user, err)
}

func checkRoles(ctx context.Context, pool *pgxpool.Pool, app, system, user string) error {
	var appSuper, appBypass, sysBypass bool
	err := pool.QueryRow(ctx, `
SELECT a.rolsuper, a.rolbypassrls, s.rolbypassrls
FROM pg_roles a, pg_roles s WHERE a.rolname = $1 AND s.rolname = $2`, app, system).Scan(&appSuper, &appBypass, &sysBypass)
	if err != nil {
		return rolesErr(app, system, user, err)
	}
	if appSuper || appBypass {
		return fmt.Errorf("role %s must not be a superuser or have BYPASSRLS, or row-level security does nothing", app)
	}
	if !sysBypass {
		return fmt.Errorf("role %s needs BYPASSRLS", system)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE "+pgx.Identifier{app}.Sanitize()+"; SET LOCAL ROLE "+pgx.Identifier{system}.Sanitize()); err != nil {
		return rolesErr(app, system, user, err)
	}
	return nil
}
