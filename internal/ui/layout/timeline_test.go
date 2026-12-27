package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/domain/past"
)

// leastTap is the height of the least place a finger is asked to find here.
const leastTap = 73

// apart reports two of some boxes that lie over each other or one that leaves the page's room.
func apart(t *testing.T, what string, g Geometry, boxes ...image.Rectangle) {
	t.Helper()
	x, w := g.Across()
	for i, b := range boxes {
		if b.Empty() || b.Min.X < x || b.Max.X > x+w || b.Max.Y > g.End() {
			t.Errorf("%s: %d is at %v, past the page's room", what, i, b)
		}
		for _, o := range boxes[:i] {
			if b.Overlaps(o) {
				t.Errorf("%s: %v and %v overlap", what, b, o)
			}
		}
	}
}

// FR-040, FR-041: the lines of time and the cells of the list stand where the approved drawing has
// them in each layout, apart from each other; a line is there for every part of the world and for
// every sort of event.
func TestTheTimelineIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct {
		first image.Rectangle
		cells int
	}{
		surface.Landscape: {rect(40, 236, 2080, 78), 6}, surface.Portrait: {rect(60, 236, 1500, 78), 7},
	} {
		g := For(l)
		of := g.Timeline
		if of.Rows[0] != want.first || len(of.Cells) != want.cells {
			t.Errorf("%s: the first line is at %v with %d cells", l, of.Rows[0], len(of.Cells))
		}
		if len(of.Rows) != len(past.Regions) || len(of.Rows) != len(past.Hows) {
			t.Errorf("%s: %d lines of time", l, len(of.Rows))
		}
		apart(t, string(l), g, append(append([]image.Rectangle{}, of.Rows...), of.Cells...)...)
		if of.Rows[0].Dy() < leastTap || of.Cells[0].Dy() < leastTap {
			t.Errorf("%s: a line or a cell is too low for a finger", l)
		}
	}
}

// leading is where one row of the ways to other pages stands.
func leading(of atlas.Leads) image.Rectangle { return rect(of.X, of.Top, of.Room, atlas.LeadTall) }

// FR-042: the photograph of a moment, the line it stands on and what it leads to are apart; its
// words end over that line.
func TestAMomentIsThatOfTheDrawing(t *testing.T) {
	t.Parallel()
	for l, photo := range map[surface.Layout]image.Point{surface.Landscape: {X: 560, Y: 740}, surface.Portrait: {X: 690, Y: 1090}} {
		g := For(l)
		of := g.Timeline.Moment
		if of.Photo.Size() != photo || !of.Caption.In(of.Photo) {
			t.Errorf("%s: the photograph is at %v, its caption at %v", l, of.Photo, of.Caption)
		}
		apart(t, string(l), g, of.Photo, of.Stands.Box, leading(of.Leads))
		if of.Beside.X < of.Photo.Max.X || of.Beside.Foot > of.StandsY || of.Alone.Foot > of.StandsY {
			t.Errorf("%s: its words run into the photograph or the line", l)
		}
	}
}
