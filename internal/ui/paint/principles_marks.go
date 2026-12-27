package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/ui/theme"
)

// The small drawings of the principles are lists of marks in a box of 260 by 130, whose places
// are from its middle; the page of a principle has the same one larger.
const (
	markedWide = 260
	markedTall = 130
)

// mark is a part of such a drawing.
type mark func(*sheet)

// xy is a place in one.
type xy = [2]float64

// drawnIn draws marks as large as r holds them.
func (s *sheet) drawnIn(marks []mark, r image.Rectangle) {
	on := *s.Sheet
	scale := min(float64(r.Dx())/markedWide, float64(r.Dy())/markedTall)
	on.Canvas = s.Within(scale, r.Min.Add(image.Pt(r.Dx()/2, r.Dy()/2)))
	for _, m := range marks {
		m(&sheet{Sheet: &on, g: s.g})
	}
}

// markAll are the marks of some parts of a drawing.
func markAll(of ...[]mark) (all []mark) {
	for _, m := range of {
		all = append(all, m...)
	}
	return all
}

func markLine(col color.RGBA, wide float64, at ...xy) mark {
	return func(s *sheet) { s.Polyline(at, wide, func(int) color.Color { return col }) }
}

func markDashes(wide float64, at ...xy) mark {
	const on, off = 10, 8
	return func(s *sheet) { s.Dashed(at, wide, atlas.Dashes{On: on, Off: off}, theme.Black) }
}

// markShape is a filled one with a black edge.
func markShape(fill color.RGBA, edge float64, at ...xy) mark {
	return func(s *sheet) {
		s.Polygon(at, fill)
		s.Polyline(append(append([]xy{}, at...), at[0]), edge, func(int) color.Color { return theme.Black })
	}
}

func markBox(fill color.RGBA, edge, left, top, wide, tall float64) mark {
	return markShape(fill, edge, xy{left, top}, xy{left + wide, top}, xy{left + wide, top + tall}, xy{left, top + tall})
}

// markRound is a filled disc with a black edge half inside it.
func markRound(fill color.RGBA, edge, x, y, r float64) mark {
	return func(s *sheet) {
		s.Disc(x, y, r, fill)
		s.Ring(x, y, r+edge/2, edge, theme.Black)
	}
}

func markSpot(col color.RGBA, x, y, r float64) mark {
	return func(s *sheet) { s.Disc(x, y, r, col) }
}

func markWord(words string, px, x, y int) mark {
	return func(s *sheet) {
		s.Say(words, image.Pt(x, y), px, canvas.SansBold, theme.Black, canvas.Middle)
	}
}

// markArrow points from one place to another.
func markArrow(col color.RGBA, wide float64, from, to xy) mark {
	const head = 20
	return headed(col, wide, head, from, to)
}

// headed is an arrow with a head so long.
func headed(col color.RGBA, wide, head float64, from, to xy) mark {
	const tip, opens = 4, .5
	return func(s *sheet) {
		s.Line(from[0], from[1], to[0], to[1], wide, col)
		turn := math.Atan2(to[1]-from[1], to[0]-from[0])
		off := func(by, angle float64) xy {
			sin, cos := math.Sincos(turn + angle)
			return xy{to[0] + by*cos, to[1] + by*sin}
		}
		s.Polygon([]xy{off(tip, 0), off(-head, -opens), off(-head, opens)}, col)
	}
}

// markWave is a wave of so many turns from a place, its height falling away by fade.
func markWave(col color.RGBA, thick, x, y, wide, tall, turns, fade float64) mark {
	return markLine(col, thick, plotted(func(part float64) xy {
		return xy{x + wide*part, y - tall*math.Exp(-fade*part)*math.Sin(2*math.Pi*turns*part)}
	})...)
}

// plotted are the places of a curve, asked for by the part of it that is behind.
func plotted(at func(part float64) xy) []xy {
	const points = 160
	out := make([]xy, points+1)
	for i := range out {
		out[i] = at(float64(i) / points)
	}
	return out
}

// arced are the places round a middle from one angle to another, in degrees from straight down.
func arced(x, y, r, from, to float64) []xy {
	return plotted(func(part float64) xy {
		sin, cos := math.Sincos((from + (to-from)*part) * math.Pi / 180)
		return xy{x + r*sin, y + r*cos}
	})
}

// markSwing is a pendulum at rest and at both ends of its swing.
func markSwing(y, long, degrees, weight float64) []mark {
	const rod, edge, pivot = 5, 4, 7
	marks := []mark{markDashes(3, arced(0, y, long, -degrees, degrees)...)}
	for _, a := range []float64{-degrees, degrees} {
		end := arced(0, y, long, a, a)[0]
		marks = append(marks, markLine(theme.Rule, rod, xy{0, y}, end), markRound(theme.White, edge, end[0], end[1], weight))
	}
	return append(marks, markLine(theme.Black, rod, xy{0, y}, xy{0, y + long}), markRound(theme.Bob, edge, 0, y+long, weight), markSpot(theme.Black, 0, y, pivot))
}

// markClock is a clock's with its hands at places from its middle.
func markClock(x, y, r float64, hands ...xy) []mark {
	const edge, thick = 5, 6
	marks := []mark{markRound(theme.White, edge, x, y, r)}
	for _, h := range hands {
		marks = append(marks, markLine(theme.Black, thick, xy{x, y}, xy{x + h[0], y + h[1]}))
	}
	return marks
}

// markEarth is the Earth: a globe with its equator and some meridians.
func markEarth(x, y, r float64) []mark {
	const edge, line, flat = 5, 3, .5
	oval := func(wide float64) mark {
		return markLine(theme.Black, line, plotted(func(part float64) xy {
			sin, cos := math.Sincos(2 * math.Pi * part)
			return xy{x + r*wide*sin, y + r*cos}
		})...)
	}
	return []mark{markRound(theme.Globe, edge, x, y, r), oval(flat), markLine(theme.Black, line, xy{x, y - r}, xy{x, y + r}), markLine(theme.Black, line, xy{x - r, y}, xy{x + r, y})}
}

// markSun is the sun with its rays.
func markSun(x, y, r float64) []mark {
	const rays, edge, ray, near, far = 12, 4, 4, 1.3, 1.65
	marks := []mark{markRound(theme.Sun, edge, x, y, r)}
	for i := range rays {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / rays)
		marks = append(marks, markLine(theme.Black, ray, xy{x + r*near*cos, y + r*near*sin}, xy{x + r*far*cos, y + r*far*sin}))
	}
	return marks
}
