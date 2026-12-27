package mechanisms

import (
	"testing"

	"remarkablepro-common/domain/cited"
)

// FR-030, FR-032, FR-033: each does one job; a stage has its sentence or none and a mechanism
// with no construction has no drawing.
func TestTheList(t *testing.T) {
	t.Parallel()
	words := cited.Words{Sentences: []string{"The tooth drops."}}
	l := New([]Mechanism{{ID: "anchor", Job: LetsGo, Steps: []Step{{Stages: []int{2, 6}, Words: words}}}, {ID: "fusee"}}, map[string]*Drawing{"anchor": {}})
	if got := l.Doing(LetsGo); len(got) != 1 || got[0].ID != "anchor" || LetsGo.String() != "What lets go" {
		t.Errorf("%v do what %q says", got, LetsGo)
	}
	m := l.One("anchor")
	if m.Said(6) == nil || m.Said(1) != nil {
		t.Error("the wrong stage has a sentence")
	}
	if l.Drawing("anchor") == nil || l.Drawing("fusee") != nil {
		t.Error("the wrong mechanism has a drawing")
	}
}
