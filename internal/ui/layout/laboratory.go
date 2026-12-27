package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Laboratory is where the parts of the pages of this subject sit.
type Laboratory struct {
	Cards []Experiment
	// Buttons are those to the other experiments with Reset after them.
	Buttons   []image.Rectangle
	Pendulum  PendulumPlaces
	Longitude LongitudePlaces
	Quartz    QuartzPlaces
	Gears     GearsPlaces
}

// Experiment is the card of one: its drawing with its name and its question under it or beside it.
type Experiment struct {
	Box, Art   image.Rectangle
	Name, Asks atlas.Column // X is the middle where the page is wide, else where the words start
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
	const others = 4
	g.Laboratory.Buttons = g.Along(others)
	g.experiments()
	g.pendulum()
	g.longitude()
	g.quartz()
	g.gears()
}

func (g *Geometry) experiments() {
	const (
		gap, overStrip       = 24, 110 // the cards reach where other pages have their buttons
		four, half           = 4, 2
		wideIn, tallIn, over = 40, 30, 24
		under                = 190 // the words under a drawing
		artWide, words       = 760, 830
		nameUp, asksUp       = 88, 34 // from the card's foot
		nameRise, asksDrop   = 50, 18 // about its middle
		aside                = 30
	)
	x, w := g.Across()
	area := image.Rect(x, atlas.PageTop, x+w, g.End()+overStrip)
	across := 1
	if g.Wide() {
		across = half
	}
	for _, b := range atlas.Grid(area, across, four/across, gap) {
		e := Experiment{Box: b}
		if g.Wide() {
			mid, room := b.Min.X+b.Dx()/2, b.Dx()-aside
			e.Art = rect(b.Min.X+wideIn, b.Min.Y+over, b.Dx()-wideIn-wideIn, b.Dy()-under)
			e.Name, e.Asks = atlas.Column{X: mid, Room: room, TitleY: b.Max.Y - nameUp}, atlas.Column{X: mid, Room: room, TitleY: b.Max.Y - asksUp}
		} else {
			left, room, mid := b.Min.X+words, b.Dx()-words-aside, b.Min.Y+b.Dy()/2
			e.Art = rect(b.Min.X+tallIn, b.Min.Y+over, artWide, b.Dy()-over-over)
			e.Name, e.Asks = atlas.Column{X: left, Room: room, TitleY: mid - nameRise}, atlas.Column{X: left, Room: room, TitleY: mid + asksDrop}
		}
		g.Laboratory.Cards = append(g.Laboratory.Cards, e)
	}
}

// halves are two settings side by side.
func halves(r image.Rectangle) (a, b image.Rectangle) {
	two := atlas.Grid(r, 2, 1, labApart)
	return two[0], two[1]
}
