package mechanisms

import (
	"math"

	"remarkablepro-common/domain/outlines"
)

// Way is which way something turns, as the reader sees it.
type Way int

// The ways.
const (
	Anticlockwise Way = iota - 1
	Still
	Clockwise
)

// Stage is one of the positions a mechanism passes through. Angle is how far its pendulum or
// balance has swung and Going which way that is moving; Wheel is the way the escape wheel turns.
// Turned is how far each wheel of a train has gone, clockwise, in degrees.
type Stage struct {
	outlines.Stage
	Going    Way
	Angle    float64
	Wheel    Way
	Turned   []float64
	Contacts []outlines.Point
}

// View is the part of a drawing a page shows: its Box as left, foot, right and head, with the
// planes it draws from back to front; every part in its order where Planes is empty.
type View struct {
	Box    [4]float64
	Planes []string
}

// Drawing is a mechanism at each of its stages. Source is the construction it follows.
type Drawing struct {
	Source string
	Views  map[string]View
	Stages []Stage
}

// Swinging says that a part that swings about a point stands between the two ends of its swing
// at a stage, counted from 0: it is on its way from one to the other.
func (d *Drawing) Swinging(part string, about outlines.Point, stage int) bool {
	const still = 0.1 // degrees; a drawing gives its points to a thousandth of the wheel
	least, most, now := math.Inf(1), math.Inf(-1), 0.0
	for i, s := range d.Stages {
		p := s.Of(part)
		if p == nil {
			return false
		}
		at := leaning(p, about)
		least, most = min(least, at), max(most, at)
		if i == stage {
			now = at
		}
	}
	return now-least > still && most-now > still
}

// leaning is the way the middle of a part's points lies from a place, in degrees.
func leaning(p *outlines.Part, from outlines.Point) float64 {
	var x, y float64
	for _, s := range p.Shapes {
		for _, q := range s.Outline {
			x, y = x+q[0]-from[0], y+q[1]-from[1]
		}
	}
	const half = 180
	return math.Atan2(x, y) * half / math.Pi
}

// Set are the parts of a stage that a view shows, from back to front.
func (v View) Set(s outlines.Stage) outlines.Stage {
	if len(v.Planes) == 0 {
		return s
	}
	var parts []outlines.Part
	for _, plane := range v.Planes {
		for _, p := range s.Parts {
			if p.Plane == plane {
				parts = append(parts, p)
			}
		}
	}
	s.Parts = parts
	return s
}
