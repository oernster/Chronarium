package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"chronarium/internal/domain/past"
)

// Dated is where a line of time runs: from X over Room, the pace written on the baseline StepY,
// its years over Box, which its steps cross.
type Dated struct {
	StepY int
	Box   image.Rectangle
}

// Timeline is where the parts of the page of every moment sit: a line of time in each of Rows,
// the names of them all in Names, then the Cells of the list. First is how wide the date of a
// cell is.
type Timeline struct {
	Names atlas.Column
	Line  Dated
	Rows  []image.Rectangle
	Cells []image.Rectangle
	First int
	Down  int // how many cells are in a column of the list
	Moment
}

// Moment is where the parts of the page of one sit. Beside is where its words go with a
// photograph in Photo, over whose foot is Caption; Alone where they go without one.
type Moment struct {
	Photo, Caption image.Rectangle
	Beside, Alone  atlas.Passage
	StandsY        int
	Stands         Dated
	Leads          atlas.Leads // the line of time leaves room for one row
	Cell           int         // how tall a cell of the moments about it is
}

// air is left free at the end of a line of time, so that its last mark is whole.
const air = 8

func (g *Geometry) timeline() {
	const (
		stepY, top, high    = 180, 236, 78
		wideNames, tallName = 430, 372
		wideFirst, tallOne  = 300, 380
		toList, apart       = 14, 40
	)
	x, w := g.Across()
	names, first, across, down := wideNames, wideFirst, 2, 3
	if !g.Wide() {
		names, first, across, down = tallName, tallOne, 1, 7
	}
	t := Timeline{Names: atlas.Column{X: x, Room: names, TitleY: stepY}, First: first, Down: down}
	for i := range past.Regions {
		t.Rows = append(t.Rows, rect(x, top+high*i, w, high))
	}
	foot := top + high*len(past.Regions)
	t.Line = Dated{StepY: stepY, Box: image.Rect(x+names, top, x+w-air, foot)}
	list := image.Rect(x, foot+toList, x+w, g.End())
	for _, column := range atlas.Grid(list, across, 1, apart) {
		t.Cells = append(t.Cells, atlas.Grid(column, 1, down, 0)...)
	}
	t.Moment = g.moment(t.Cells[0].Dy())
	g.Timeline = t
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
		StandsY: standsY, Stands: Dated{StepY: standsY + step, Box: image.Rect(x+names, standsY+line, x+w-air, standsY+line+tall)},
		Leads: g.Leads(x, w), Cell: cell,
	}
	m.Leads.OneRow = true
	return m
}
