package db_test

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dhananjay6561/kaya-dukaan/internal/db"
	"github.com/dhananjay6561/kaya-dukaan/internal/dbtest"
	"github.com/dhananjay6561/kaya-dukaan/internal/store"
)

func policies(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `
SELECT count(*) FROM pg_policies p JOIN pg_class c ON c.relname = p.tablename
WHERE p.schemaname = current_schema() AND p.policyname = 'shop_isolation' AND c.relrowsecurity AND c.relforcerowsecurity`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrateTwice(t *testing.T) {
	pool := dbtest.New(t)
	if err := db.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	if n := policies(t, pool); n != 12 {
		t.Fatalf("%d tables have the shop policy, want 12", n)
	}
}

func TestMigrateDatabaseFromBeforeRLS(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.Empty(t)
	if _, err := pool.Exec(ctx, db.Schema); err != nil {
		t.Fatal(err)
	}
	var a, b int64
	if err := pool.QueryRow(ctx, `
WITH s AS (INSERT INTO shops (name, phone) VALUES ('A', '+911'), ('B', '+912') RETURNING id),
     c AS (INSERT INTO customers (shop_id, name) SELECT id, 'Ramesh' FROM s RETURNING shop_id)
SELECT min(shop_id), max(shop_id) FROM c`).Scan(&a, &b); err != nil {
		t.Fatal(err)
	}
	if n := policies(t, pool); n != 0 {
		t.Fatalf("the old database already has %d policies", n)
	}
	for range 2 {
		if err := db.Migrate(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}
	if n := policies(t, pool); n != 12 {
		t.Fatalf("%d tables have the shop policy, want 12", n)
	}
	st := store.New(pool)
	for _, shop := range []int64{a, b} {
		list, err := st.Customers(ctx, shop)
		if err != nil || len(list) != 1 {
			t.Fatalf("shop %d: %d customers, err %v", shop, len(list), err)
		}
	}
}

// TestMigrateAsOwnerNotSuperuser runs the app as a plain database owner, as a managed Postgres would.
// Without membership in the two roles Migrate must stop with a clear error; with it, the shop
// tables work through the store and the owner's own unscoped queries see nothing.
func TestMigrateAsOwnerNotSuperuser(t *testing.T) {
	admin := os.Getenv("KD_TEST_DB")
	if admin == "" {
		t.Skip("set KD_TEST_DB to run tests against Postgres")
	}
	dbtest.New(t)
	ctx := context.Background()
	adminPool, err := pgxpool.New(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(adminPool.Close)
	var super bool
	if err := adminPool.QueryRow(ctx, `SELECT rolsuper FROM pg_roles WHERE rolname = current_user`).Scan(&super); err != nil || !super {
		t.Skip("KD_TEST_DB is not a superuser")
	}
	owner := fmt.Sprintf("kd_owner_%d", rand.Int63())
	app, system := db.Roles(owner)
	for _, q := range []string{
		`CREATE ROLE ` + owner + ` LOGIN CREATEROLE PASSWORD 'owner'`,
		`CREATE DATABASE ` + owner + ` OWNER ` + owner,
	} {
		if _, err := adminPool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	u, err := url.Parse(admin)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(owner, "owner")
	u.Path = "/" + owner
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		for _, q := range []string{
			`DROP DATABASE IF EXISTS ` + owner + ` WITH (FORCE)`,
			`DROP OWNED BY ` + owner,
			`DROP ROLE IF EXISTS ` + owner,
			`DROP ROLE IF EXISTS ` + app + `, ` + system,
		} {
			if _, err := adminPool.Exec(context.Background(), q); err != nil {
				t.Log(q, err)
			}
		}
	})

	if _, err := adminPool.Exec(ctx, `CREATE ROLE `+app+` NOLOGIN; CREATE ROLE `+system+` NOLOGIN`); err != nil {
		t.Fatal(err)
	}
	err = db.Migrate(ctx, pool)
	if err == nil || !strings.Contains(err.Error(), app+" and "+system) {
		t.Fatalf("migrate as a non-member owner: %v", err)
	}
	t.Log(err)
	if _, err := adminPool.Exec(ctx, `GRANT `+app+`, `+system+` TO `+owner+` WITH INHERIT FALSE`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := db.Migrate(ctx, pool); err != nil {
			t.Fatal(err)
		}
	}

	st := store.New(pool)
	shop, err := st.CreateShop(ctx, "+913")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateCustomer(ctx, shop.ID, "Ramesh", []string{"ramesh"}); err != nil {
		t.Fatal(err)
	}
	if list, err := st.Customers(ctx, shop.ID); err != nil || len(list) != 1 {
		t.Fatalf("%d customers, err %v", len(list), err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM customers`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the owner's unscoped query saw %d customers (err %v)", n, err)
	}
}
