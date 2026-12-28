package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Laboratory is where the parts of the pages of this subject sit.
type Laboratory struct {
	Cards []Experiment
	Told  atlas.Column // beside the last of them
	// Buttons are the experiment before, Reset and the one after.
	Buttons     []image.Rectangle
	Pendulum    PendulumPlaces
	Longitude   LongitudePlaces
	Quartz      QuartzPlaces
	Gears       GearsPlaces
	Temperature TemperaturePlaces
	Relativity  RelativityPlaces
	Sky         SkyPlaces
	Steadiness  SteadinessPlaces
	TimeScales  TimeScalesPlaces
}

// Experiment is the card of one: its drawing with its name and its question under it, about the
// middle X.
type Experiment struct {
	Box, Art   image.Rectangle
	Name, Asks atlas.Column
}

// LabRows are where figures of a size stand, Step apart from the baseline TitleY to Foot.
type LabRows struct {
	atlas.Column
	Step, Foot, Px int
}

// LabGrounds are where the formulas go with what they take for granted, down to Foot. Px is the
// size of a formula; Along says that they stand beside each other. Granted is where the last
// part goes when it is not under the rest; it has no room where it is.
type LabGrounds struct {
	atlas.Column
	Foot, Px int
	Along    bool
	Granted  atlas.Column
}

// LabChart is a chart's box with the place of its title.
type LabChart struct {
	Title atlas.Column
	Box   image.Rectangle
}

// The sizes the pages share.
const (
	labApart  = 20 // between two settings
	labRow    = 104
	stepLow   = 84 // how tall a setting is
	stepHigh  = 96
	titleOver = 32 // a chart's title is over its box
)

func (g *Geometry) laboratory() {
	const buttons = 3
	g.Laboratory.Buttons = g.Along(buttons)
	g.experiments()
	g.pendulum()
	g.longitude()
	g.quartz()
	g.gears()
	g.temperature()
	g.relativity()
	g.sky()
	g.steadiness()
	g.timeScales()
}

func (g *Geometry) experiments() {
	const (
		gap, overStrip       = 20, 110 // the cards reach where other pages have their buttons
		cells, in, inside    = 10, 24, 12
		underWide, underTall = 262, 176 // the words under a drawing
		nameWide, nameTall   = 190, 108 // from the card's foot
		asksWide, asksTall   = 138, 62
		aside, down          = 16, 60
	)
	x, w := g.Across()
	across, under, name, asks := 2, underTall, nameTall, asksTall
	if g.Wide() {
		across, under, name, asks = 5, underWide, nameWide, asksWide
	}
	boxes := atlas.Grid(image.Rect(x, atlas.PageTop, x+w, g.End()+overStrip), across, cells/across, gap)
	for _, b := range boxes[:cells-1] {
		mid := b.Min.X + b.Dx()/2
		g.Laboratory.Cards = append(g.Laboratory.Cards, Experiment{
			Box: b, Art: rect(b.Min.X+in, b.Min.Y+in, b.Dx()-in-in, b.Dy()-under),
			Name: atlas.Column{X: mid, Room: b.Dx() - inside - inside, TitleY: b.Max.Y - name},
			Asks: atlas.Column{X: mid, Room: b.Dx() - aside - aside, TitleY: b.Max.Y - asks},
		})
	}
	last := boxes[cells-1]
	g.Laboratory.Told = atlas.Column{X: last.Min.X + aside, Room: last.Dx() - aside - aside, TitleY: last.Min.Y + down}
}

// halves are two settings side by side.
func halves(r image.Rectangle) (a, b image.Rectangle) {
	two := atlas.Grid(r, 2, 1, labApart)
	return two[0], two[1]
}
