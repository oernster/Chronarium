package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// GearsPlaces is the page of the train. Art is the part of the drawing the wheels fill; Which is
// over or beside the two ways to set the wheels in the middle.
type GearsPlaces struct {
	Drawing, Art image.Rectangle
	Teeth        []image.Rectangle
	Wheels       image.Rectangle
	Which        atlas.Column
	Middle       bool // Which starts at its middle
	Arbors       []image.Rectangle
	Rows         LabRows
	Bar          image.Rectangle
	Table        LabTable
	Grounds      LabGrounds
}

// LabTable is a line for each wheel under the bar over them: where its bars start and how long
// the longest is, where its label leaves it that.
type LabTable struct {
	Top, Step          int
	Left, Right        int
	Turns, Force, Long int
}

func (g *Geometry) gears() {
	const (
		inside, over, round        = 24, 40, 64
		four, between, two         = 4, 16, 2
		turnsPart, forcePart, long = 26, 64, 22 // of the table, in hundredths
		all, foot                  = 100, 20
	)
	at := &g.Laboratory.Gears
	table := func(y, step int) {
		x, w := at.Drawing.Min.X, at.Drawing.Dx()
		at.Bar = rect(x, y, w, atlas.HeadBar)
		at.Table = LabTable{Top: at.Bar.Max.Y, Step: step, Left: x, Right: x + w, Turns: x + w*turnsPart/all, Force: x + w*forcePart/all, Long: w * long / all}
	}
	if g.Wide() {
		const x, w, rows, step = 1280, 840, 610, 62
		at.Drawing = rect(atlas.Margin, atlas.PageTop, 1200, 690)
		first, second := halves(rect(x, atlas.PageTop, w, stepLow))
		at.Teeth = []image.Rectangle{first, second, first.Add(image.Pt(0, labRow)), second.Add(image.Pt(0, labRow))}
		at.Wheels = first.Add(image.Pt(0, labRow+labRow))
		at.Which, at.Middle = atlas.Column{X: second.Min.X + second.Dx()/2, Room: second.Dx(), TitleY: 412}, true
		at.Arbors = atlas.Grid(rect(x, 462, w, stepLow), two, 1, between)
		at.Rows = LabRows{Column: atlas.Column{X: x, Room: w, TitleY: rows}, Step: step, Foot: rows + 2*step + foot + foot, Px: atlas.SmallPx}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: 812}, Foot: g.End(), Px: atlas.KeyPx}
		table(862, 70)
	} else {
		const top, tall, second, rows, step, x, w = 870, 92, 982, 1490, 56, 810, 750
		at.Drawing = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 700)
		at.Teeth = atlas.Grid(rect(atlas.Side, top, atlas.SideRoom, tall), four, 1, 12)
		at.Wheels = at.Teeth[0].Add(image.Pt(0, second-top))
		at.Which = atlas.Column{X: at.Wheels.Max.X + 40, Room: 320, TitleY: 1040}
		at.Arbors = atlas.Grid(image.Rect(at.Wheels.Max.X+370, second, atlas.Side+atlas.SideRoom, second+tall), two, 1, between)
		table(1096, 56)
		at.Rows = LabRows{Column: atlas.Column{X: atlas.Side, Room: 700, TitleY: rows}, Step: step, Foot: 1696, Px: atlas.KeyPx}
		at.Grounds = LabGrounds{
			Column: atlas.Column{X: x, Room: w, TitleY: 1476}, Foot: 1700, Px: atlas.KeyPx,
			Granted: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1718},
		}
	}
	at.Art = rect(at.Drawing.Min.X+inside, at.Drawing.Min.Y+over, at.Drawing.Dx()-inside-inside, at.Drawing.Dy()-round)
}
