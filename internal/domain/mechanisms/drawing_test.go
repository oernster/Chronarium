package mechanisms

import (
	"testing"

	"remarkablepro-common/domain/outlines"
)

// FR-032: a part that swings between two stops moves at the stages between them and stands
// still at both.
func TestAPartThatSwings(t *testing.T) {
	t.Parallel()
	leaning := func(x float64) outlines.Stage {
		return outlines.Stage{Parts: []outlines.Part{{Name: "lever", Shapes: []outlines.Shape{{Outline: []outlines.Point{{x - 1, 10}, {x + 1, 10}, {x, 12}}}}}}}
	}
	d := &Drawing{Stages: []Stage{{Stage: leaning(-3)}, {Stage: leaning(0)}, {Stage: leaning(3)}}}
	for i, want := range []bool{false, true, false} {
		if got := d.Swinging("lever", outlines.Point{}, i); got != want {
			t.Errorf("at stage %d it moves: %v", i+1, got)
		}
	}
	if d.Swinging("pin", outlines.Point{}, 1) {
		t.Error("a part that is not there moves")
	}
}

// FR-032: a view shows the parts of its planes from back to front; one with none shows all.
func TestAViewSetsItsPlanes(t *testing.T) {
	t.Parallel()
	s := outlines.Stage{Parts: []outlines.Part{{Name: "hand", Plane: "front"}, {Name: "pin", Plane: "hidden"}, {Name: "wheel", Plane: "back"}}}
	if got := (View{Planes: []string{"back", "front"}}).Set(s).Parts; len(got) != 2 || got[0].Name != "wheel" || got[1].Name != "hand" {
		t.Errorf("%v", got)
	}
	if got := (View{}).Set(s).Parts; len(got) != len(s.Parts) {
		t.Errorf("%v", got)
	}
}
