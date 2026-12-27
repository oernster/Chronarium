package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// LongitudePlaces is the page of a clock at sea. Ball is the square of the globe; Sea the water
// the ships are on. Brief says that the rate has less room.
type LongitudePlaces struct {
	Drawing           image.Rectangle
	Ball, Sea         image.Rectangle
	Rate, Days, North image.Rectangle
	Brief             bool
	Rows              LabRows
	Words             atlas.Passage
	Grounds           LabGrounds
	Chart             LabChart
}

func (g *Geometry) longitude() {
	const foot, wet, wordsStep = 24, 128, 48
	at := &g.Laboratory.Longitude
	ball := func(x, y, r int) image.Rectangle { return rect(x-r, y-r, r+r, r+r) }
	if g.Wide() {
		const x, w, rows, step, words = 1080, 1040, 402, 57, 748
		at.Drawing = rect(atlas.Margin, atlas.PageTop, 1000, 560)
		at.Ball, at.Sea = ball(atlas.Margin+206, 430, 192), rect(atlas.Margin+430, 418, 540, wet)
		at.Rate = rect(x, atlas.PageTop, w, stepLow)
		at.Days, at.North = halves(rect(x, atlas.PageTop+labRow, w, stepLow))
		at.Rows = LabRows{Column: atlas.Column{X: x, Room: w, TitleY: rows}, Step: step, Foot: rows + 5*step + foot, Px: atlas.SmallPx}
		at.Words = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: words}, Foot: words + 2*wordsStep + foot, Px: atlas.KeyPx}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: 900}, Foot: g.End(), Px: atlas.AsidePx}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Margin, Room: 1000, TitleY: 796 - titleOver}, Box: rect(150, 796, 870, 412)}
		return
	}
	const rows, step, words, chart = 776, 60, 1142, 1310
	at.Drawing = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 440)
	at.Ball, at.Sea = ball(atlas.Side+270, 356, 176), rect(atlas.Side+560, 354, 900, wet)
	at.Rate, at.Days, at.North, at.Brief = rect(atlas.Side, 612, 633, stepHigh), rect(713, 612, 413, stepHigh), rect(1146, 612, 414, stepHigh), true
	at.Rows = LabRows{Column: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: rows}, Step: step, Foot: rows + 5*step + foot, Px: atlas.SmallPx}
	at.Words = atlas.Passage{Column: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: words}, Foot: words + wordsStep + foot, Px: atlas.KeyPx}
	at.Grounds = LabGrounds{Column: atlas.Column{X: 800, Room: 760, TitleY: chart - titleOver}, Foot: g.End(), Px: atlas.SmallPx}
	at.Chart = LabChart{Title: atlas.Column{X: atlas.Side, Room: 700, TitleY: chart - titleOver}, Box: rect(160, chart, 570, 450)}
}
