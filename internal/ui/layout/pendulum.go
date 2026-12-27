package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// PendulumPlaces is the page of the pendulum. Hangs is the middle of its support; Gravity is over
// the worlds, with no room where the page has none.
type PendulumPlaces struct {
	Drawing       image.Rectangle
	Hangs         image.Point
	Long          int // from the support to the middle of the bob
	Length, Swing image.Rectangle
	Gravity       atlas.Column
	Worlds        []image.Rectangle
	Period        image.Rectangle
	Rows          LabRows
	Grounds       LabGrounds
	Chart         LabChart
}

func (g *Geometry) pendulum() {
	const (
		down, less, worlds, between = 56, 158, 3, 16 // less is what the drawing has round the pendulum
		foot                        = 24             // under the last figure
	)
	at := &g.Laboratory.Pendulum
	if g.Wide() {
		const x, w, rows, step = 1080, 1040, 506, 62
		at.Drawing = rect(atlas.Margin, atlas.PageTop, 1000, 560)
		at.Hangs = image.Pt(at.Drawing.Min.X+at.Drawing.Dx()/2, at.Drawing.Min.Y+down)
		at.Length, at.Swing = halves(rect(x, atlas.PageTop, w, stepLow))
		at.Worlds = atlas.Grid(rect(x, atlas.PageTop+labRow, w, stepLow), worlds, 1, between)
		at.Period = rect(x, atlas.PageTop+labRow+labRow, w, stepLow)
		at.Rows = LabRows{Column: atlas.Column{X: x, Room: w, TitleY: rows}, Step: step, Foot: rows + 5*step + foot, Px: atlas.SmallPx}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: 900}, Foot: g.End(), Px: atlas.SmallPx, Along: true}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Margin, Room: 990, TitleY: 796 - titleOver}, Box: rect(130, 796, 890, 412)}
	} else {
		const x, w, rows, step, chart = 810, 750, 810, 60, 1202
		at.Drawing = rect(atlas.Side, atlas.PageTop, 720, 596)
		at.Hangs = image.Pt(at.Drawing.Min.X+at.Drawing.Dx()/2-20, at.Drawing.Min.Y+down)
		at.Length, at.Swing = rect(x, atlas.PageTop, w, stepHigh), rect(x, 274, w, stepHigh)
		at.Gravity = atlas.Column{X: x + w/2, Room: w, TitleY: 434}
		at.Worlds = atlas.Grid(rect(x, 452, w, 92), worlds, 1, between)
		at.Period = rect(x, 574, w, stepHigh)
		at.Rows = LabRows{Column: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: rows}, Step: step, Foot: rows + 5*step + foot, Px: atlas.SmallPx}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: chart - titleOver}, Foot: g.End(), Px: atlas.LabelPx}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Side, Room: 690, TitleY: chart - titleOver}, Box: rect(140, chart, 590, 510)}
	}
	at.Long = at.Drawing.Dy() - less
}
