package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"

	"chronarium/testkit"
)

// FR-060: every group has as many places as it has principles, apart from each other.
func TestThePrinciplesAreThoseOfTheDrawing(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l)
		all := 0
		for _, page := range g.Principles.Lists {
			var boxes []image.Rectangle
			for _, of := range page {
				all += len(of.Of)
				boxes = append(append(boxes, of.Bar), of.Of...)
			}
			apart(t, string(l), g, boxes...)
		}
		if n := len(testkit.Sources().Principles.All()); all != n {
			t.Errorf("%s: %d places for %d principles", l, all, n)
		}
	}
}

// FR-061: the pendulum's drawing, its figures and what it leads to are apart in each layout.
func TestAPrincipleIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, swing := range map[surface.Layout]image.Point{surface.Landscape: {X: 900, Y: 640}, surface.Portrait: {X: 690, Y: 700}} {
		g := For(l)
		of := g.Principles.Principle
		if of.Swing.Size() != swing {
			t.Errorf("%s: the drawing is at %v", l, of.Swing)
		}
		apart(t, string(l), g, append(append([]image.Rectangle{}, of.Worked...), of.Swing, leading(of.Leads))...)
		apart(t, string(l), g, of.Drawing, leading(of.Leads))
		if of.Letters.X < of.Swing.Max.X || of.Told.TitleY < of.Swing.Max.Y || of.Foot > of.Leads.TitleY {
			t.Errorf("%s: its words run into something", l)
		}
	}
}

// FR-063: every clock has a row, over the clock told of and what is said of them all.
func TestTheChartIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, tall := range map[surface.Layout]int{surface.Landscape: 44, surface.Portrait: 73} {
		g := For(l)
		of := g.Principles.Accuracy
		if len(of.Rows) != len(testkit.Sources().Principles.Clocks) || of.Rows[0].Dy() != tall {
			t.Errorf("%s: %d rows of %d", l, len(of.Rows), of.Rows[0].Dy())
		}
		apart(t, string(l), g, of.Rows...)
		if of.Told.TitleY < of.Rows[len(of.Rows)-1].Max.Y || of.Notes.TitleY < of.Told.TitleY || of.Names.X+of.Names.Room > of.Bar.X {
			t.Errorf("%s: the words run into the chart", l)
		}
	}
}
