package fit

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
)

// ways are how many parts the work of a layout is cut into.
const ways = 4

// FR-030: the page of all of them holds its words.
func TestMechanismsFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Mechanisms)
		of := r.TheMechanisms()
		r.Letters("the page", of.Note+r.Head().Credit)
		r.Fits("mechanisms", r.p.Mechanisms(r.Head(), of))
	})
}

// FR-031, FR-032, FR-033, FR-034: the page of every mechanism at every one of its stages holds its
// words, whatever came of asking for its article.
func TestEveryMechanismFits(t *testing.T) {
	parted(t, ways, func(r rig, part int) {
		for i, m := range r.Mechanisms.All() {
			if i%ways != part {
				continue
			}
			r.SeeMechanism(m.ID)
			for n := range max(1, r.TheMechanism().Stages) {
				of := r.TheMechanism()
				words := of.Title + of.Said + of.Follows + of.Wheel + strings.Join(of.Told, "") + r.Head().Credit
				for _, k := range of.Marks {
					words += k.Name
				}
				r.Letters(m.ID, words)
				r.Fits(fmt.Sprintf("%s, stage %d", m.ID, n+1), r.p.Mechanism(r.Head(), of, atlaskit.Coming[n%len(atlaskit.Coming)]))
				r.Move(1)
			}
		}
	})
}

// FR-031: the names of the parts stand in their frame; none lies over
// another, over a number or over the words for the way the wheel goes, at any stage.
func TestTheNamesOfPartsStandApart(t *testing.T) {
	const px, round, beside = 36, 29, 37
	over(t, func(r rig) {
		on := canvas.New(r.Fonts, 1, 1)
		wide := func(words string) int { return on.StyledWidth(words, px, canvas.SansBold) }
		g := layout.Landscape
		if r.p.Shell().Height > r.p.Shell().Width {
			g = layout.Portrait
		}
		for _, m := range r.Mechanisms.All() {
			r.SeeMechanism(m.ID)
			of := r.TheMechanism()
			at := g.MechanismDrawing(m.ID, of.Stages > 0)
			if of.How == application.NotDrawn {
				continue // with no drawing no part is named
			}
			var boxes []image.Rectangle
			for i, tag := range at.Tags {
				box := image.Rect(tag.At.X-round, tag.At.Y-round, tag.At.X+beside+wide(of.Marks[i].Name), tag.At.Y+round)
				if tag.End {
					box = image.Rect(tag.At.X-beside-wide(of.Marks[i].Name), tag.At.Y-round, tag.At.X+round, tag.At.Y+round)
				}
				boxes = append(boxes, box)
			}
			if of.Wheel != "" {
				long := wide("turns forward")
				box := image.Rect(at.Way.At.X, at.Way.At.Y-round, at.Way.At.X+long, at.Way.At.Y+round)
				if at.Way.End {
					box = box.Sub(image.Pt(long, 0))
				}
				boxes = append(boxes, box)
			}
			for i, b := range boxes {
				if !b.In(at.Frame) {
					r.Errorf("%s: name %d at %v leaves the frame %v", m.ID, i+1, b, at.Frame)
				}
				for j, o := range boxes[:i] {
					if b.Overlaps(o) {
						r.Errorf("%s: names %d and %d lie over each other", m.ID, i+1, j+1)
					}
				}
			}
		}
	})
}
