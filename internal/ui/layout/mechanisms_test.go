package layout

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

// jobs are how many mechanisms do each job.
var jobs = []int{3, 6, 7, 3, 5}

// FR-030: the cards stand where the approved drawing has them in each layout, each drawing and
// name in its card, no card over another and all above the line under them.
func TestTheCardsOfTheMechanisms(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct{ bar, first, last image.Rectangle }{
		surface.Landscape: {image.Rect(40, 150, 2120, 202), image.Rect(40, 202, 733, 378), image.Rect(1862, 1086, 2120, 1335)},
		surface.Portrait:  {image.Rect(60, 150, 1560, 202), image.Rect(60, 202, 560, 378), image.Rect(810, 1714, 1560, 1890)},
	} {
		g := For(l)
		places := g.MechanismJobs(jobs)
		var boxes []image.Rectangle
		for i, j := range places {
			if len(j.Cards) != jobs[i] {
				t.Fatalf("%s: %d cards in group %d", l, len(j.Cards), i)
			}
			boxes = append(boxes, j.Bar)
			for _, c := range j.Cards {
				if !c.Art.In(c.Box) || c.Name.X < c.Box.Min.X || !c.Box.In(g.Mechanisms.List) {
					t.Errorf("%s: a part of the card at %v leaves it", l, c.Box)
				}
				boxes = append(boxes, c.Box)
			}
		}
		for i, b := range boxes {
			for _, o := range boxes[:i] {
				if b.Overlaps(o) {
					t.Errorf("%s: %v and %v overlap", l, b, o)
				}
			}
		}
		if got := places[0].Bar; got != want.bar {
			t.Errorf("%s: the first heading is at %v, not %v", l, got, want.bar)
		}
		for what, of := range map[string][2]image.Rectangle{"first": {places[0].Cards[0].Box, want.first}, "last": {boxes[len(boxes)-1], want.last}} {
			if !near(of[0], of[1]) {
				t.Errorf("%s: the %s card is at %v, not %v", l, what, of[0], of[1])
			}
		}
	}
}

// near is whether two places are the same but for a point of rounding.
func near(a, b image.Rectangle) bool {
	return a.Inset(-1).Union(b) == a.Inset(-1) && b.Inset(-1).Union(a) == b.Inset(-1)
}

// FR-031, FR-033: the drawing of a mechanism and the names of its parts stand in its frame, as
// the approved drawing has those of the anchor; one that does not move has no stages under it.
func TestThePlacesOnAMechanismsPage(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]struct{ frame, later image.Rectangle }{
		surface.Landscape: {image.Rect(40, 150, 1080, 1262), image.Rect(970, 1284, 1080, 1380)},
		surface.Portrait:  {image.Rect(60, 150, 1560, 1010), image.Rect(850, 1842, 960, 1938)},
	} {
		g := For(l)
		if m := g.Mechanisms; m.Frame != want.frame || m.Later != want.later {
			t.Errorf("%s: the frame is at %v and the arrow at %v", l, m.Frame, m.Later)
		}
		for id := range tagged {
			for _, moves := range []bool{true, false} {
				at := g.MechanismDrawing(id, moves)
				if !at.Art.In(at.Frame) || len(at.Tags) == 0 {
					t.Errorf("%s: %s leaves its frame or names nothing", l, id)
				}
				for _, tag := range at.Tags {
					if !tag.At.In(at.Frame) {
						t.Errorf("%s: a name of %s leaves its frame", l, id)
					}
				}
			}
		}
	}
}
