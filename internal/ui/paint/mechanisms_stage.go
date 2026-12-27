package paint

import (
	"image"
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

var black, white = theme.Black, theme.White

// stage draws a mechanism at one of its stages: its parts, the ways they are going, where a
// tooth is held and the names.
func (s *sheet) stage(at layout.MechanismDrawing, of application.MechanismPage) {
	const ring, wide, drop = 30, 7, 13
	works := staffed(of.Works)
	fitted, _ := atlas.PlaceBox(works.Box, at.Art, false)
	on := s.Works(works, at.Art, outlines.Line*fitted.Scale, false)
	for _, way := range of.Turns {
		s.goes(on.Ring(way))
	}
	if of.Touch != nil {
		hit := on.To(*of.Touch)
		if at.Inset != (image.Point{}) {
			s.closer(works, *of.Touch, on, at.Inset)
		}
		s.Ring(hit[0], hit[1], ring+wide/2.0, wide, theme.Touch)
	}
	s.partsNamed(on, at.Tags, of.Marks)
	if of.Wheel != "" {
		a := canvas.Start
		if at.Way.End {
			a = canvas.End
		}
		s.Say(of.Wheel, at.Way.At.Add(image.Pt(0, drop)), labelPx, canvas.SansBold, black, a)
	}
}

// staffed gives the staff of the pallets a colour of its own, so that it is seen in them, where
// no other part has it.
func staffed(of outlines.Works) outlines.Works {
	const staff = "pallet staff"
	if slices.ContainsFunc(of.Stage.Parts, func(p outlines.Part) bool { return p.Colour == theme.Staff }) {
		return of
	}
	of.Stage.Parts = slices.Clone(of.Stage.Parts)
	for i, p := range of.Stage.Parts {
		if p.Name == staff {
			of.Stage.Parts[i].Colour = theme.Staff
		}
	}
	return of
}

// goes draws a way along a line of points: a band with a point at its end.
func (s *sheet) goes(line [][2]float64) {
	const thick, edge, long, half = 12, 6, 30, 20
	tip := line[len(line)-1]
	for len(line) > 2 && math.Hypot(line[len(line)-1][0]-tip[0], line[len(line)-1][1]-tip[1]) < long {
		line = line[:len(line)-1]
	}
	base := line[len(line)-1]
	if len(line) == 2 { // a straight way has no points between its ends
		far := math.Hypot(tip[0]-line[0][0], tip[1]-line[0][1])
		base = [2]float64{tip[0] - (tip[0]-line[0][0])/far*long, tip[1] - (tip[1]-line[0][1])/far*long}
		line = [][2]float64{line[0], base}
	}
	dx, dy := tip[0]-base[0], tip[1]-base[1]
	far := math.Hypot(dx, dy)
	dx, dy = dx/far, dy/far
	head := [][2]float64{tip, {base[0] - half*dy, base[1] + half*dx}, {base[0] + half*dy, base[1] - half*dx}}
	s.Polyline(line, thick+edge, func(int) color.Color { return black })
	s.outlined(head, theme.Turning, edge)
	s.Polyline(line, thick, func(int) color.Color { return theme.Turning })
}

// outlined draws a filled outline with a line round it; nil fills it with nothing.
func (s *sheet) outlined(ring [][2]float64, fill color.Color, width float64) {
	if fill != nil {
		s.Polygon(ring, fill)
	}
	s.Round(ring, width)
}

// closer draws the same outlines larger in a circle, where a tooth is held, with a line to it
// from there.
func (s *sheet) closer(of outlines.Works, touch outlines.Point, on atlas.Placed, mid image.Point) {
	const times, line, edge = 4.6, 5, 7
	const fromX, fromY, toX, toY, thin = 28, 8, 4, 20, 4
	const wordsDown, words = 48, "Where they touch"
	reach := float64(layout.InsetReach)
	hit, x, y := on.To(touch), float64(mid.X), float64(mid.Y)
	s.Line(hit[0]+fromX, hit[1]+fromY, x-reach+toX, y-toY, thin, black)
	box := canvas.CircleBox(x, y, reach)
	drawn := image.NewRGBA(box)
	large := *s.Sheet
	large.Img = drawn
	in := &sheet{Sheet: &large, g: s.g}
	in.Fill(box, white)
	// The point that touches stands in the middle.
	at := atlas.Placed{Scale: on.Scale * times, Left: touch[0], Foot: touch[1], X: x, Y: y}
	in.Stage(of.Stage, at, line)
	s.Paint(box, func(px, py float64) (color.RGBA, bool) {
		return drawn.RGBAAt(int(px), int(py)), math.Hypot(px-x, py-y) < reach
	})
	s.Ring(x, y, reach+edge/2.0, edge, theme.Touch)
	s.Label(words, image.Pt(mid.X, box.Max.Y+wordsDown), box.Dx(), labelPx, canvas.SansBold, canvas.Middle)
}
