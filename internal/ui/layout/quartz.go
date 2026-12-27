package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// QuartzPlaces is the page of the divider: a cell for each step, the signals after four of them
// and what is told of the one chosen. Shape and Power are where its two sentences go: Power has
// no room where it follows the other. NotAll is under them, where they end.
type QuartzPlaces struct {
	Cells        []image.Rectangle
	Signals      image.Rectangle
	Halved       image.Rectangle
	Rows         LabRows
	Shape, Power atlas.Passage
	NotAll       int // from the last line of the words to it
	Grounds      LabGrounds
	Under        int // from that to the formulas, where they stand under it
}

func (g *Geometry) quartz() {
	const cells, gap, tall, below, foot = 16, 12, 104, 14, 24
	at := &g.Laboratory.Quartz
	x, w := g.Across()
	across := 4
	if g.Wide() {
		across = 8
	}
	down := cells / across
	at.Cells = atlas.Grid(rect(x, atlas.PageTop, w, down*(tall+gap)-gap), across, down, gap)
	top := atlas.PageTop + down*(tall+gap) + below
	if g.Wide() {
		const right, room, signals, words, step, halved = 1280, 840, 1200, 174, 60, 92
		at.Signals = rect(x, top, signals, g.End()-top-words)
		at.Halved = rect(right, top, room, halved)
		rows := top + 146
		at.Rows = LabRows{Column: atlas.Column{X: right, Room: room, TitleY: rows}, Step: step, Foot: rows + 2*step + foot, Px: atlas.SmallPx}
		at.Shape = atlas.Passage{Column: atlas.Column{X: right, Room: room, TitleY: rows + 3*step + 14}, Foot: 1000, Px: atlas.KeyPx}
		at.Power = atlas.Passage{Column: atlas.Column{X: x, Room: signals, TitleY: at.Signals.Max.Y + 54}, Foot: g.End(), Px: atlas.KeyPx}
		at.NotAll, at.Under = 4, 56
		at.Grounds = LabGrounds{Column: atlas.Column{X: right, Room: room}, Foot: g.End(), Px: atlas.LabelPx}
		return
	}
	const room, right, rightRoom, signals, step = 720, 830, 730, 510, 64
	at.Signals = rect(x, top, w, signals)
	y := at.Signals.Max.Y + 24
	at.Halved = rect(x, y, room, stepHigh)
	rows := y + 156
	at.Rows = LabRows{Column: atlas.Column{X: x, Room: room, TitleY: rows}, Step: step, Foot: rows + 2*step + foot, Px: atlas.SmallPx}
	at.Grounds = LabGrounds{Column: atlas.Column{X: right, Room: rightRoom, TitleY: y + 34}, Foot: rows + 3*step, Px: atlas.LongPx}
	at.Shape = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: y + 370}, Foot: g.End(), Px: atlas.SmallPx}
	at.NotAll = 14
}
