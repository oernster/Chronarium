package people

import "testing"

// FR-050, FR-051: people and institutions are found; a mechanism finds its people.
func TestTheyAreFound(t *testing.T) {
	t.Parallel()
	a := New([]Person{{ID: "mudge", Mechanisms: []string{"lever"}}, {ID: "su-song"}}, []Institution{{ID: "bipm"}})
	if a.People.One("su-song") == nil || a.Institutions.One("bipm") == nil {
		t.Error("somebody is not found")
	}
	if got := a.With("lever"); len(got) != 1 || got[0].ID != "mudge" {
		t.Errorf("the lever is joined to %v", got)
	}
}
