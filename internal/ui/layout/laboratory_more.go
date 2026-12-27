package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// TemperaturePlaces is the page of a warm rod. Before and After are where the two pendulums hang,
// Long how long each is before one grows.
type TemperaturePlaces struct {
	Drawing       image.Rectangle
	Before, After image.Point
	Long          int
	Rods          []image.Rectangle
	Warmer, Rod   image.Rectangle
	Rows          LabRows
	Words         atlas.Passage
	Grounds       LabGrounds
	Chart         LabChart
}

func (g *Geometry) temperature() {
	const (
		hangs, foot, rods       = 110, 24, 6
		passageStep, last, over = 45, 2, 10 // of the passage: its lines after the first
	)
	at := &g.Laboratory.Temperature
	if g.Wide() {
		const x, w, across, gap, tall, step, chart = 1080, 1040, 3, 16, 84, 57, 796
		at.Drawing, at.Long = rect(atlas.Margin, atlas.PageTop, 1000, 560), 240
		at.Rods = atlas.Grid(rect(x, atlas.PageTop, w, tall+gap+tall), across, rods/across, gap)
		at.Warmer, at.Rod = halves(rect(x, atlas.PageTop+2*(tall+gap)+4, w, stepLow))
		const rows = 500
		at.Rows = LabRows{Column: atlas.Column{X: x, Room: w, TitleY: rows}, Step: step, Foot: rows + 3*step + foot, Px: atlas.KeyPx}
		words := rows + 4*step + 4
		at.Words = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: words}, Foot: words + last*passageStep + over, Px: atlas.AsidePx}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: words + (last+1)*passageStep + 6}, Foot: g.End(), Px: atlas.AsidePx}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Margin, Room: 990, TitleY: chart - titleOver}, Box: rect(140, chart, 880, 412)}
		at.Before, at.After = at.Drawing.Min.Add(image.Pt(170, hangs)), at.Drawing.Min.Add(image.Pt(480, hangs))
		return
	}
	const x, w, across, gap, tall, step, chart, rows = 820, 740, 2, 16, 92, 60, 1350, 852
	at.Drawing, at.Long = rect(atlas.Side, atlas.PageTop, 740, 640), 300
	at.Before, at.After = at.Drawing.Min.Add(image.Pt(130, hangs)), at.Drawing.Min.Add(image.Pt(410, hangs))
	at.Rods = atlas.Grid(rect(x, atlas.PageTop, w, 3*(tall+gap)-gap), across, rods/across, gap)
	at.Warmer, at.Rod = rect(x, 494, w, stepHigh), rect(x, 618, w, stepHigh)
	at.Rows = LabRows{Column: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: rows}, Step: step, Foot: rows + 3*step + foot, Px: atlas.SmallPx}
	const words = rows + 4*step + 4
	at.Words = atlas.Passage{Column: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: words}, Foot: words + 2*passageStep + over, Px: atlas.KeyPx}
	at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: chart - titleOver}, Foot: g.End(), Px: atlas.AsidePx}
	at.Chart = LabChart{Title: atlas.Column{X: atlas.Side, Room: 720, TitleY: chart - titleOver}, Box: rect(160, chart, 610, 410)}
}

// RelativityPlaces is the page of height and speed: a half for each, then what is said of both.
type RelativityPlaces struct {
	Halves                [2]RelativityHalf
	Units, Orbit, Granted atlas.Column
}

// RelativityHalf is where the parts of one go.
type RelativityHalf struct {
	Bar, Drawing, Setting image.Rectangle
	Rows                  LabRows
	Grounds               LabGrounds
	Chart                 LabChart
}

func (g *Geometry) relativity() {
	const (
		gap, bar, foot, figures = 40, 52, 24, 3
	)
	at := &g.Laboratory.Relativity
	x, w := g.Across()
	each := (w - gap) / 2
	for i := range at.Halves {
		h, left := &at.Halves[i], x+(each+gap)*i
		h.Bar = rect(left, atlas.PageTop, each, bar)
		top := h.Bar.Max.Y
		column := func(y int) atlas.Column { return atlas.Column{X: left, Room: each, TitleY: y} }
		if g.Wide() {
			const drawn, tall, beside, step, rows, chart = 500, 300, 24, 54, 658, 264
			h.Drawing = rect(left, top, drawn, tall)
			h.Setting = rect(left, 526, each, stepLow)
			h.Rows = LabRows{Column: column(rows), Step: step, Foot: rows + (figures-1)*step + foot, Px: atlas.KeyPx}
			h.Chart = LabChart{Title: atlas.Column{X: left + drawn + beside, Room: each - drawn - beside, TitleY: chart - 28}, Box: rect(left+drawn+110, chart, each-drawn-140, 200)}
			h.Grounds = LabGrounds{Column: column(828), Foot: 960, Px: atlas.KeyPx}
			continue
		}
		const tall, step, rows, chart, box = 400, 58, 1158, 666, 96
		h.Drawing = rect(left, top, each, tall)
		h.Setting = rect(left, 1010, each, stepHigh)
		h.Rows = LabRows{Column: column(rows), Step: step, Foot: rows + (figures-1)*step + foot, Px: atlas.KeyPx}
		h.Chart = LabChart{Title: column(chart - 24), Box: rect(left+box, chart, each-130, 280)}
		h.Grounds = LabGrounds{Column: column(1346), Foot: 1470, Px: atlas.KeyPx}
	}
	column := func(y int) atlas.Column { return atlas.Column{X: x, Room: w, TitleY: y} }
	if g.Wide() {
		at.Units, at.Orbit, at.Granted = column(972), column(1018), column(1158)
		return
	}
	at.Units, at.Orbit, at.Granted = column(1489), column(1538), column(1730)
}

// SkyPlaces is the page of the sun and the stars. Dials are the middles of the three, Round how
// far one reaches; Settings are the day, the month, the year, the hour, the minute and the longitude.
type SkyPlaces struct {
	Drawing  image.Rectangle
	Dials    []image.Point
	Round    int
	Settings []image.Rectangle
	Rows     LabRows
	Grounds  LabGrounds
	Chart    LabChart
}

func (g *Geometry) sky() {
	const dials, down, round, sets, foot = 3, 160, 138, 6, 24
	at := &g.Laboratory.Sky
	at.Round = round
	if g.Wide() {
		const x, w, across, gap, tall, rows, step, chart = 1080, 1040, 2, 16, 84, 490, 53, 726
		at.Drawing = rect(atlas.Margin, atlas.PageTop, 1000, 490)
		at.Settings = atlas.Grid(rect(x, atlas.PageTop, w, 3*(tall+gap)-gap), across, sets/across, gap)
		at.Rows = LabRows{Column: atlas.Column{X: x, Room: w, TitleY: rows}, Step: step, Foot: rows + 3*step + foot, Px: atlas.KeyPx}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: rows + 4*step}, Foot: g.End(), Px: atlas.AxisPx}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Margin, Room: 1000, TitleY: chart - titleOver}, Box: rect(150, chart, 870, 476)}
	} else {
		const across, gap, tall, rows, step, chart, x, w = 3, 16, 96, 938, 60, 1226, 820, 740
		at.Drawing = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 500)
		at.Settings = atlas.Grid(rect(atlas.Side, 670, atlas.SideRoom, 2*(tall+gap)-gap), across, sets/across, gap)
		at.Rows = LabRows{Column: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: rows}, Step: step, Foot: rows + 3*step + foot, Px: atlas.SmallPx}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: chart - titleOver}, Foot: g.End(), Px: atlas.AxisPx}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Side, Room: 730, TitleY: chart - titleOver}, Box: rect(160, chart, 600, 526)}
	}
	for i := range dials {
		at.Dials = append(at.Dials, image.Pt(at.Drawing.Min.X+at.Drawing.Dx()*(2*i+1)/(2*dials), at.Drawing.Min.Y+down))
	}
}
