package dbtest

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dhananjay6561/kaya-dukaan/internal/db"
)

// New gives the test its own migrated database on the server at KD_TEST_DB, dropped afterwards.
// Without KD_TEST_DB the test is skipped.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := Empty(t)
	if err := db.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

// Empty is New without the migration.
func Empty(t *testing.T) *pgxpool.Pool {
	t.Helper()
	admin := os.Getenv("KD_TEST_DB")
	if admin == "" {
		t.Skip("set KD_TEST_DB to run tests against Postgres")
	}
	ctx := context.Background()
	adminPool, err := pgxpool.New(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("kd_test_%d", rand.Int63())
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, strings.Replace(admin, "/postgres?", "/"+name+"?", 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = adminPool.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		app, system := db.Roles(name)
		_, _ = adminPool.Exec(context.Background(), "DROP ROLE IF EXISTS "+app+", "+system)
		adminPool.Close()
	})
	return pool
}
