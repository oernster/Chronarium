package principles

import "testing"

// FR-060, FR-061: a principle is found by its group and by a mechanism that shows it.
func TestTheyAreFound(t *testing.T) {
	t.Parallel()
	l := New([]Principle{{ID: "pendulum", Mechanisms: []string{"anchor"}}, {ID: "utc", Group: TheSecond}}, []Clock{{ID: "nist-f2"}})
	if got := l.Of(TheSecond); len(got) != 1 || got[0].ID != "utc" || TheSecond.String() != "What a second is" {
		t.Errorf("%q holds %v", TheSecond, got)
	}
	if got := l.With("anchor"); len(got) != 1 || got[0].ID != "pendulum" {
		t.Errorf("the anchor shows %v", got)
	}
	if l.One("utc") == nil || len(l.Clocks) != 1 {
		t.Error("something is not held")
	}
}
