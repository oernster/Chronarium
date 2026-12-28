package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"chronarium/internal/domain/past"
)

// Timeline is where the parts of the page of every moment sit, then those of the page of one.
type Timeline struct {
	atlas.Times
	Moment
}

// Moment is where the parts of the page of one sit. Beside is where its words go with a
// photograph in Photo, over whose foot is Caption; Alone where they go without one.
type Moment struct {
	Photo, Caption image.Rectangle
	Beside, Alone  atlas.Passage
	StandsY        int
	Stands         atlas.Dated
	Leads          atlas.Leads // the line of time leaves room for one row
	Cell           int         // how tall a cell of the moments about it is
}

// air is left free at the end of a line of time, so that its last mark is whole.
const air = 8

func (g *Geometry) timeline() {
	const high, wideFirst, wideDown, tallFirst, tallDown = 78, 300, 3, 380, 7
	first, down := wideFirst, wideDown
	if !g.Wide() {
		first, down = tallFirst, tallDown
	}
	of := g.Times(len(past.Regions), high, down, first)
	g.Timeline = Timeline{Times: of, Moment: g.moment(of.Cells[0].Dy())}
}

// overNext is from the baseline of a heading up to what is over it.
const overNext = 60

func (g *Geometry) moment(cell int) Moment {
	const (
		caption, beside, inside = 62, 40, 14
		titleY, px              = 226, 40
		names, step, line, tall = 200, 46, 102, 64
	)
	x, w := g.Across()
	photo, standsY := rect(x, atlas.PageTop, 560, 740), 960
	if !g.Wide() {
		photo, standsY = rect(x, atlas.PageTop, 690, 1090), 1410
	}
	foot := standsY - overNext
	at := photo.Max.X + beside
	m := Moment{
		Photo: photo, Caption: image.Rect(photo.Min.X, photo.Max.Y-caption, photo.Max.X, photo.Max.Y),
		Beside:  atlas.Passage{Column: atlas.Column{X: at, Room: x + w - at, TitleY: titleY}, Foot: foot, Px: px},
		Alone:   atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: titleY}, Foot: foot, Px: px},
		StandsY: standsY, Stands: atlas.Dated{StepY: standsY + step, Box: image.Rect(x+names, standsY+line, x+w-air, standsY+line+tall)},
		Leads: g.Leads(x, w), Cell: cell,
	}
	m.Leads.OneRow = true
	return m
}
