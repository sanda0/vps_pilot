package mcpserver

import "testing"

func TestTail(t *testing.T) {
	for _, c := range []struct {
		in   string
		max  int
		want untrustedOutput
	}{
		{"abc", 3, untrustedOutput{"abc", false}},
		{"abcd", 3, untrustedOutput{"bcd", true}},
		{"éab", 3, untrustedOutput{"ab", true}}, // not half a character
		{"", 3, untrustedOutput{}},
	} {
		if got := tail(c.in, c.max); got != c.want {
			t.Errorf("tail(%q, %d) = %+v, want %+v", c.in, c.max, got, c.want)
		}
	}
}

func TestHistoryLimit(t *testing.T) {
	for in, want := range map[int64]int64{0: 20, -1: 20, 7: 7, 100: 100, 101: 100} {
		if got := historyLimit(in, defaultHistory, maxHistory); got != want {
			t.Errorf("historyLimit(%d) = %d, want %d", in, got, want)
		}
	}
}
