package db

import "testing"

func TestCheckVersion(t *testing.T) {
	for _, tc := range []struct {
		num int
		ok  bool
	}{{150008, false}, {159999, false}, {160000, true}, {160016, true}, {170002, true}} {
		if err := checkVersion(tc.num, "x"); (err == nil) != tc.ok {
			t.Errorf("checkVersion(%d) = %v", tc.num, err)
		}
	}
}
