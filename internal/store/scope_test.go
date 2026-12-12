package store

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/dhananjay6561/kaya-dukaan/internal/dbtest"
)

// TestOnlyScopeUsesThePool keeps every query behind inShop or inSystem: anything else that touched
// the pool would run as the login user and skip row-level security.
func TestOnlyScopeUsesThePool(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "pool" && name != "scope.go" {
				t.Errorf("%s uses the pool directly; go through inShop or inSystem", fset.Position(sel.Pos()))
			}
			return true
		})
	}
	if checked < 4 {
		t.Fatalf("checked only %d files", checked)
	}
}

func TestFailedBeginLeavesNoTransaction(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	st := New(pool)
	st.appRole, st.systemRole = "no_such_app", "no_such_system"
	for range 5 {
		if err := st.inShop(ctx, 1, func(pgx.Tx) error { return nil }); err == nil {
			t.Fatal("inShop switched to a role that does not exist")
		}
	}
	for range 5 {
		var user string
		var status byte
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		status = conn.Conn().PgConn().TxStatus()
		err = conn.QueryRow(ctx, `SELECT current_user`).Scan(&user)
		conn.Release()
		if err != nil || status != 'I' || user != pool.Config().ConnConfig.User {
			t.Fatalf("a pooled connection after a failed begin: status %c, user %s, err %v", status, user, err)
		}
	}
}
