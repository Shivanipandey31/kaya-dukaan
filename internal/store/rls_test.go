package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dhananjay6561/kaya-dukaan/internal/dbtest"
)

var shopTables = []string{"actions", "audio", "customers", "distributors", "entries", "messages", "orders", "pending", "products", "reminders", "stock_moves"}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// fill makes a shop with a row in every shop table.
func fill(t *testing.T, st *Store, pool *pgxpool.Pool, phone string) int64 {
	t.Helper()
	ctx := context.Background()
	shop := must(st.CreateShop(ctx, phone)).ID
	cust := must(st.CreateCustomer(ctx, shop, "Ramesh", []string{"ramesh"}))
	audio := must(st.SaveAudio(ctx, shop, "audio/webm", []byte("x")))
	must(st.AddEntry(ctx, shop, cust, "credit", 100, "", "", &audio, "web"))
	var dist, prod int64
	if err := pool.QueryRow(ctx, `INSERT INTO distributors (shop_id, name) VALUES ($1, 'Gupta') RETURNING id`, shop).Scan(&dist); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO products (shop_id, name, distributor_id) VALUES ($1, 'Aata', $2) RETURNING id`, shop, dist).Scan(&prod); err != nil {
		t.Fatal(err)
	}
	must(st.CreateOrder(ctx, shop, dist, &prod, 2, "bori", "2 bori aata"))
	must(st.CreateReminder(ctx, shop, cust, 100, "please pay", "approved"))
	if err := st.RecordAction(ctx, shop, "entry", "100 credit", "entries", 1); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPending(ctx, shop, "confirm", map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	must(st.AddMessage(ctx, shop, Message{Role: "owner", Text: "hi", Source: "web"}))
	if _, _, err := st.MoveStock(ctx, shop, prod, 3, ""); err != nil {
		t.Fatal(err)
	}
	return shop
}

func twoShops(t *testing.T) (*Store, *pgxpool.Pool, int64, int64) {
	pool := dbtest.New(t)
	st := New(pool)
	return st, pool, fill(t, st, pool, "+911111111111"), fill(t, st, pool, "+912222222222")
}

func shopIDs(ctx context.Context, sc scope, table string) ([]int64, error) {
	col := "shop_id"
	if table == "shops" {
		col = "id"
	}
	return query(ctx, sc, fmt.Sprintf(`SELECT %s FROM %s`, col, table), nil, pgx.RowTo[int64])
}

func TestEveryShopTableHasAPolicy(t *testing.T) {
	_, pool, _, _ := twoShops(t)
	ctx := context.Background()
	rows, err := pool.Query(ctx, `
SELECT c.relname, c.relrowsecurity, c.relforcerowsecurity,
       EXISTS (SELECT 1 FROM pg_policies p WHERE p.tablename = c.relname AND p.policyname = 'shop_isolation' AND p.roles = '{kaya_app}')
FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = current_schema() AND c.relkind = 'r' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		var enabled, forced, policy bool
		if err := rows.Scan(&name, &enabled, &forced, &policy); err != nil {
			t.Fatal(err)
		}
		if !enabled || !forced || !policy {
			t.Errorf("%s: rls enabled %v, forced %v, policy %v", name, enabled, forced, policy)
		}
		names = append(names, name)
	}
	if want := append([]string{"shops"}, shopTables...); !slices.Equal(names, slices.Sorted(slices.Values(want))) {
		t.Fatalf("tables %v, the tests cover %v", names, want)
	}
}

func TestInShopSeesOnlyItsShop(t *testing.T) {
	st, _, a, b := twoShops(t)
	ctx := context.Background()
	for _, shop := range []int64{a, b} {
		for _, table := range append([]string{"shops"}, shopTables...) {
			ids, err := shopIDs(ctx, st.shop(shop), table)
			if err != nil {
				t.Fatal(table, err)
			}
			if len(ids) == 0 {
				t.Errorf("shop %d sees no rows in %s", shop, table)
			}
			for _, id := range ids {
				if id != shop {
					t.Errorf("shop %d sees a row of shop %d in %s", shop, id, table)
				}
			}
		}
	}
}

func TestInSystemSeesEveryShop(t *testing.T) {
	st, _, a, b := twoShops(t)
	ctx := context.Background()
	for _, table := range append([]string{"shops"}, shopTables...) {
		ids, err := shopIDs(ctx, st.system(), table)
		if err != nil {
			t.Fatal(table, err)
		}
		if !slices.Contains(ids, a) || !slices.Contains(ids, b) {
			t.Errorf("kaya_system sees %v in %s, want both %d and %d", ids, table, a, b)
		}
	}
}

func TestNoShopSeesNothing(t *testing.T) {
	st, pool, _, _ := twoShops(t)
	ctx := context.Background()
	for _, table := range append([]string{"shops"}, shopTables...) {
		for _, shop := range []int64{0, -1} {
			ids, err := shopIDs(ctx, st.shop(shop), table)
			if err != nil || len(ids) > 0 {
				t.Errorf("shop %d sees %v in %s (err %v)", shop, ids, table, err)
			}
		}
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `BEGIN; SELECT set_config('app.shop_id', '1', true); COMMIT`); err != nil {
		t.Fatal(err)
	}
	for _, table := range append([]string{"shops"}, shopTables...) {
		var n int
		err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SET LOCAL ROLE kaya_app`); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&n)
		})
		if err != nil || n != 0 {
			t.Errorf("kaya_app with no shop set sees %d rows in %s (err %v)", n, table, err)
		}
	}
}

func rlsDenied(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42501"
}

func TestWritesIntoAnotherShopAreRefused(t *testing.T) {
	st, _, a, b := twoShops(t)
	ctx := context.Background()
	for _, table := range shopTables {
		var row []byte
		if err := st.system().row(ctx, fmt.Sprintf(`SELECT to_jsonb(t) FROM %s t WHERE shop_id = $1 LIMIT 1`, table), b).Scan(&row); err != nil {
			t.Fatal(table, err)
		}
		_, err := st.shop(a).exec(ctx, fmt.Sprintf(`INSERT INTO %[1]s SELECT * FROM jsonb_populate_record(NULL::%[1]s, $1)`, table), row)
		if !rlsDenied(err) {
			t.Errorf("insert into %s with shop %d's id while in shop %d: %v", table, b, a, err)
		}
		_, err = st.shop(a).exec(ctx, fmt.Sprintf(`UPDATE %s SET shop_id = $1`, table), b)
		if !rlsDenied(err) {
			t.Errorf("moving shop %d's %s rows to shop %d: %v", a, table, b, err)
		}
		tag, err := st.shop(a).exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE shop_id = $1`, table), b)
		if err != nil || tag.RowsAffected() != 0 {
			t.Errorf("shop %d deleted %d of shop %d's %s rows (err %v)", a, tag.RowsAffected(), b, table, err)
		}
	}
	tag, err := st.shop(a).exec(ctx, `UPDATE shops SET name = 'taken' WHERE id = $1`, b)
	if err != nil || tag.RowsAffected() != 0 {
		t.Errorf("shop %d renamed shop %d: %d rows, err %v", a, b, tag.RowsAffected(), err)
	}
	if _, err := st.shop(a).exec(ctx, `INSERT INTO shops (phone) VALUES ('+913333333333')`); !rlsDenied(err) {
		t.Errorf("kaya_app created a shop: %v", err)
	}
	if _, err := st.shop(a).exec(ctx, `DELETE FROM shops WHERE id = $1`, a); !rlsDenied(err) {
		t.Errorf("kaya_app deleted its shop: %v", err)
	}
	if err := st.SetLang(ctx, b, "en"); err != nil {
		t.Fatal(err)
	}
	if sh := must(st.Shop(ctx, b)); sh.Name != "" || sh.Lang != "en" {
		t.Errorf("shop %d after shop %d's writes: %+v", b, a, sh)
	}
}

func TestRoles(t *testing.T) {
	st, pool, a, _ := twoShops(t)
	ctx := context.Background()
	var appSuper, appBypass, appLogin, sysBypass, sysLogin bool
	if err := pool.QueryRow(ctx, `
SELECT a.rolsuper, a.rolbypassrls, a.rolcanlogin, s.rolbypassrls, s.rolcanlogin
FROM pg_roles a, pg_roles s WHERE a.rolname = 'kaya_app' AND s.rolname = 'kaya_system'`).
		Scan(&appSuper, &appBypass, &appLogin, &sysBypass, &sysLogin); err != nil {
		t.Fatal(err)
	}
	if appSuper || appBypass || appLogin || !sysBypass || sysLogin {
		t.Fatalf("kaya_app super %v bypassrls %v login %v, kaya_system bypassrls %v login %v", appSuper, appBypass, appLogin, sysBypass, sysLogin)
	}
	var user, super, shop string
	if err := st.shop(a).row(ctx, `SELECT current_user, current_setting('is_superuser'), current_setting('app.shop_id')`).Scan(&user, &super, &shop); err != nil {
		t.Fatal(err)
	}
	if user != "kaya_app" || super != "off" || shop != fmt.Sprint(a) {
		t.Errorf("inShop runs as %s (superuser %s) in shop %s", user, super, shop)
	}
	if err := st.system().row(ctx, `SELECT current_user`).Scan(&user); err != nil || user != "kaya_system" {
		t.Errorf("inSystem runs as %s (err %v)", user, err)
	}
}
