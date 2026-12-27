package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"

	"chronarium/internal/application"
)

// FR-026, FR-029, FR-050, FR-051: the parts of these pages stand where the approved drawings have
// them in each layout and none lies over the buttons under them.
func TestTheObjectAndThePeopleAreThoseOfTheDrawings(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct {
		box, portrait, bar image.Rectangle
		record, words      image.Point
		column             int
	}{
		surface.Landscape: {rect(40, 150, 560, 1112), rect(40, 150, 400, 500), rect(40, 150, 2080, 52), image.Pt(640, 196), image.Pt(640, 0), 260},
		surface.Portrait:  {rect(60, 150, 560, 1160), rect(60, 150, 440, 540), rect(60, 150, 1500, 52), image.Pt(660, 196), image.Pt(60, 1392), 280},
	} {
		g := For(l)
		o, p := g.Object, g.People
		for what, of := range map[string][2]image.Rectangle{"the photograph": {o.Box, want.box}, "the portrait": {p.Person.Box, want.portrait}, "the heading": {p.Bar, want.bar}} {
			if of[0] != of[1] {
				t.Errorf("%s: %s is at %v, not %v", l, what, of[0], of[1])
			}
		}
		if at := image.Pt(o.Record.X, o.Record.TitleY); at != want.record {
			t.Errorf("%s: the record starts at %v", l, at)
		}
		if at := image.Pt(o.Words.X, o.Words.TitleY); at != want.words {
			t.Errorf("%s: the words start at %v", l, at)
		}
		if len(o.Compare.Heads) != application.MostBeside || o.Compare.Heads[0].Min.X != want.column {
			t.Errorf("%s: the columns are %v", l, o.Compare.Heads)
		}
		for i, c := range append(o.Compare.Pick.Families, o.Compare.Pick.Cards...) {
			if c.Max.Y > g.End() {
				t.Errorf("%s: place %d to tap reaches %d", l, i, c.Max.Y)
			}
		}
	}
}
