package main

import "testing"

func TestClockHHMM(t *testing.T) {
	for in, want := range map[string]struct {
		at string
		ok bool
	}{
		"21:00": {"21:00", true},
		"9:00":  {"09:00", true},
		" 8:30": {"08:30", true},
		"9pm":   {"21:00", false},
		"":      {"21:00", false},
	} {
		if at, ok := clockHHMM(in); at != want.at || ok != want.ok {
			t.Errorf("%q: got %q %v, want %q %v", in, at, ok, want.at, want.ok)
		}
	}
}
