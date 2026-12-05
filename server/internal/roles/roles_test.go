package roles

import "testing"

func TestAllows(t *testing.T) {
	cases := []struct {
		have, min Role
		want      bool
	}{
		{Admin, Admin, true},
		{Admin, Operator, true},
		{Admin, Viewer, true},
		{Operator, Admin, false},
		{Operator, Operator, true},
		{Operator, Viewer, true},
		{Viewer, Admin, false},
		{Viewer, Operator, false},
		{Viewer, Viewer, true},
		{Role(""), Viewer, false},
		{Role("root"), Viewer, false},
	}
	for _, c := range cases {
		if got := c.have.Allows(c.min); got != c.want {
			t.Errorf("%q.Allows(%q) = %v, want %v", c.have, c.min, got, c.want)
		}
	}
}

func TestValid(t *testing.T) {
	for _, r := range []Role{Admin, Operator, Viewer} {
		if !r.Valid() {
			t.Errorf("%q should be valid", r)
		}
	}
	for _, r := range []Role{"", "Admin", "root"} {
		if r.Valid() {
			t.Errorf("%q should not be valid", r)
		}
	}
}
