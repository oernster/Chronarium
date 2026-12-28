package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/domain/laboratory"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// rodDashes are those of the line of each rod in the chart when another is chosen.
var rodDashes = map[laboratory.Rod]atlas.Dashes{
	laboratory.Steel: {}, laboratory.Brass: {On: 8, Off: 12}, laboratory.Aluminium: {On: 24, Off: 12}, laboratory.Invar: {On: 4, Off: 10}, laboratory.FirWood: {On: 34, Off: 8},
}

// Temperature draws the page of that experiment (FR-080).
func (p *Painter) Temperature(h worded.Head, of application.TemperaturePage) atlas.Drawn {
	const mine, other, passage = 8, 6, 1
	s, at := p.head(h), p.g.Laboratory.Temperature
	s.Card(at.Drawing)
	s.warmed(of, at)
	for i, r := range of.Rods {
		s.Choice(at.Rods[i], r, i == int(of.Rod), ChooseRod, i)
	}
	s.setting(at.Warmer, of.Warmer)
	s.setting(at.Rod, of.Long)
	s.labRows(of.Rows, at.Rows)
	s.Passages([]string{of.Words}, passage, at.Words)
	s.grounds(of.Grounds, at.Grounds)
	var looks []labLook
	for r := range laboratory.Rods {
		if r == laboratory.FusedQuartz {
			continue // it has the line of Invar 36
		}
		look := labLook{width: other, col: theme.Path, dashes: rodDashes[r]}
		if of.Chart.Curves[len(looks)].Mine {
			look = labLook{width: mine, col: theme.Black}
		}
		looks = append(looks, look)
	}
	s.chart(of.Chart, at.Chart, looks)
	s.beside(application.Temperature)
	return s.Finish(h)
}

// warmed draws the pendulum before and after, how much its rod grew drawn far too large.
func (s *sheet) warmed(of application.TemperaturePage, at layout.TemperaturePlaces) {
	const (
		aside, edge, down    = 60, 20, 4 // of the words from the pendulum and from the edge
		level, on, off, from = 3, 12, 10, 14
		under, step, lines   = 50, 42, 4
	)
	s.hung(hanging{at.Before, hungBob}, at.Long, 0, "Before", false)
	s.hung(hanging{at.After, hungBob}, at.Long, int(of.Share*float64(at.Long)), of.After, of.Hot)
	y := float64(at.Before.Y + at.Long)
	s.Dashed([]labPoint{{float64(at.Before.X + aside), y}, {float64(at.After.X - labBob - from + labHead), y}}, level, atlas.Dashes{On: on, Off: off}, theme.Black)
	x := at.After.X + aside
	room := at.Drawing.Max.X - edge - x
	s.Shrunk(of.Grown, image.Pt(x, int(y)+down), room, canvas.SansBold, canvas.Start, atlas.SmallPx, atlas.LeastPx)
	s.Para(of.Drawn, image.Pt(x, int(y)+under), room, lines, atlas.AxisPx, step)
}

// hungBob is half as wide as the bob of a pendulum at rest.
const hungBob = 42

// hanging is where a pendulum hangs and how large its weight is.
type hanging struct {
	at  image.Point
	bob int
}

// hung draws a pendulum at rest with what its rod has grown by; below 0 for what it has lost.
func (s *sheet) hung(of hanging, long, grown int, name string, hot bool) {
	const (
		up, half, tall, edge = 44, 70, 22, 4
		rod, more, mark      = 10, 14, 34
		round                = 5
	)
	at, bob := of.at, float64(of.bob)
	if name != "" {
		s.Label(name, image.Pt(at.X, at.Y-up), 2*at.X, atlas.AsidePx, canvas.SansBold, canvas.Middle)
	}
	s.Panel(image.Rect(at.X-half, at.Y-tall, at.X+half, at.Y), 0, edge, theme.Quiet, theme.Black)
	x, was, is := float64(at.X), float64(at.Y+long), float64(at.Y+long+grown)
	s.Line(x, float64(at.Y), x, is, rod, theme.Black)
	fill := theme.Cooled
	if hot {
		fill = theme.Bob
	}
	s.Disc(x, is+bob, bob+round/2, theme.Black)
	s.Disc(x, is+bob, bob-round/2, fill)
	if grown != 0 {
		s.Line(x, was, x, is, more, theme.Heated)
		s.Line(x-mark, was, x+mark, was, edge, theme.Black)
	}
}
