package db

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func hash8(s string) string {
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", sum[:4])
}

func TestRoles(t *testing.T) {
	long := strings.Repeat("a", 60)
	for _, tc := range []struct {
		database, app, system string
	}{
		{"dukaan", "dukaan_app", "dukaan_system"},
		{"kd_test_42", "kd_test_42_app", "kd_test_42_system"},
		{"Dukaan", "dukaan_" + hash8("Dukaan") + "_app", "dukaan_" + hash8("Dukaan") + "_system"},
		{"my-shop db", "my_shop_db_" + hash8("my-shop db") + "_app", "my_shop_db_" + hash8("my-shop db") + "_system"},
		{`Kd-Weird"Name'ü; x`, "kd_weird_name____x_" + hash8(`Kd-Weird"Name'ü; x`) + "_app", "kd_weird_name____x_" + hash8(`Kd-Weird"Name'ü; x`) + "_system"},
		{long, long[:40] + "_" + hash8(long) + "_app", long[:40] + "_" + hash8(long) + "_system"},
	} {
		app, system := Roles(tc.database)
		if app != tc.app || system != tc.system {
			t.Errorf("Roles(%q) = %q, %q, want %q, %q", tc.database, app, system, tc.app, tc.system)
		}
	}

	safe := regexp.MustCompile(`^[a-z0-9_]{1,63}$`)
	seen := map[string]string{}
	for _, name := range []string{"a-b", "a_b", "A_b", "a b", "a;b", "ä_b", long, long + "b", "postgres", `x"; DROP ROLE postgres; --`} {
		app, system := Roles(name)
		for _, role := range []string{app, system} {
			if !safe.MatchString(role) {
				t.Errorf("Roles(%q) gave %q, not a plain identifier of at most 63 bytes", name, role)
			}
			if other, ok := seen[role]; ok {
				t.Errorf("%q and %q share the role %q", other, name, role)
			}
			seen[role] = name
		}
	}
}
