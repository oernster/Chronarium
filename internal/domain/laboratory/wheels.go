package laboratory

import (
	"math"
	"math/cmplx"

	"remarkablepro-common/domain/outlines"
)

// The teeth are set out as F. J. Britten sets them out: the points are epicycloids, the roots
// hypocycloids, all of a train rolled by one circle. A wheel's pitch circle is as many units
// across as it has teeth, so that teeth of one size mesh.
const (
	pitch   = math.Pi     // from one tooth to the next along the pitch circle
	share   = .48         // of the pitch, that a tooth takes
	rootTo  = .33 * pitch // below the pitch circle
	pointTo = .25 * pitch // above it: no tooth ends in a point before that
	bore    = .9          // the hole for the arbor
	crossed = 24          // a wheel of more teeth has arms
	arms    = 4
	rim     = .86          // the inside of the rim, as a share of the root circle
	hub     = .2           // the outside of the hub
	arm     = .1           // how wide an arm is
	round   = 2 * math.Pi  // all the way round
	right   = math.Pi / 2  // from the top to the next arbor
	left    = 3 * right    // from the top to the arbor before
	bend    = math.Pi / 90 // from one corner of a circle to the next
)

// Wheel is one of a train where it stands. Arbor counts from 0; Plane is the depth it lies at,
// 0 for the first. Outer is how far its teeth reach.
type Wheel struct {
	Teeth        int
	At           outlines.Point
	Outer, Root  float64
	Arbor, Plane int
	Shape        outlines.Shape
}

// Set are the wheels of a train in contact, their arbors in a row, the first turned clockwise
// so far.
func (t Train) Set(turned Degrees) []Wheel {
	roller := pitch
	for _, n := range t.Teeth[:t.Wheels] {
		roller = min(roller, float64(n)/4) // a circle half as wide as the least pitch circle
	}
	out := make([]Wheel, t.Wheels)
	lean := right + turned.Radians()
	at := outlines.Point{}
	arbor, plane := 0, 0
	for i := range out {
		n := t.Teeth[i]
		switch {
		case i == 0:
		case t.Shared && i == 2:
			// It turns with the wheel before it, whose own turn is left of that.
			plane++
			lean = right + turned.Radians()*t.Turns()[i].Value()
		default:
			arbor++
			at[0] += float64(t.Teeth[i-1]+n) / 2
			lean = facing(lean, t.Teeth[i-1], n)
		}
		out[i] = cutWheel(n, roller, lean, at)
		out[i].Arbor, out[i].Plane = arbor, plane
	}
	return out
}

// facing is the turn of a wheel that has a space where the one before it has a tooth: the tooth
// nearest to the line between their arbors stands half a pitch from it.
func facing(lean float64, before, teeth int) float64 {
	past := (right - lean) / (round / float64(before))
	past -= math.Round(past)
	if past > 0 {
		past -= .5
	} else {
		past += .5
	}
	return left + past*round/float64(teeth)
}

// tooth is the shape of the teeth of a wheel.
type tooth struct{ teeth, radius, roller float64 }

// half is how far the side of a tooth is from its middle at a distance from the arbor, as an
// angle.
func (w tooth) half(at float64) float64 {
	r, g := w.radius, w.roller
	side := share * math.Pi / w.teeth
	if at < r {
		far := r - g
		by := math.Acos((at*at-far*far-g*g)/(2*far*g)) * g / r
		return side + cmplx.Phase(cmplx.Rect(far, by)+cmplx.Rect(g, -by*far/g))
	}
	far := r + g
	by := math.Acos(min(1, (far*far+g*g-at*at)/(2*far*g))) * g / r
	return side - cmplx.Phase(cmplx.Rect(far, by)-cmplx.Rect(g, by*far/g))
}

// cutWheel is a wheel about an arbor, the middle of a tooth so far clockwise from the top.
func cutWheel(teeth int, roller, lean float64, at outlines.Point) Wheel {
	const fine, least, most = 240, 3, 10 // corners of a side: more on a tooth that is drawn larger
	w := tooth{float64(teeth), float64(teeth) / 2, roller}
	root, outer := w.radius-rootTo, w.radius+pointTo
	out := Wheel{Teeth: teeth, At: at, Outer: outer, Root: root}
	spot := func(from, angle float64) outlines.Point { return around(at, from, lean+angle) }
	corners := min(max(fine/teeth, least), most)
	var up []outlines.Point // a side of a tooth as its angle from the middle and its distance
	for i := range corners {
		from := root + (w.radius-root)*float64(i)/float64(corners)
		up = append(up, outlines.Point{w.half(from), from})
	}
	for i := range corners {
		from := w.radius + (outer-w.radius)*float64(i)/float64(corners-1)
		up = append(up, outlines.Point{w.half(from), from})
	}
	for i := range teeth {
		mid := round * float64(i) / w.teeth
		for _, p := range up {
			out.Shape.Outline = append(out.Shape.Outline, spot(p[1], mid-p[0]))
		}
		for k := range up {
			p := up[len(up)-1-k]
			out.Shape.Outline = append(out.Shape.Outline, spot(p[1], mid+p[0]))
		}
		out.Shape.Outline = append(out.Shape.Outline, spot(root, mid+math.Pi/w.teeth))
	}
	out.Shape.Holes = append(out.Shape.Holes, arc(spot, bore, 0, round))
	if teeth > crossed {
		narrow, wide := math.Asin(arm/2/rim), math.Asin(arm/2/hub)
		for i := range arms {
			from := round * float64(i) / arms
			window := arc(spot, rim*root, from+narrow, from+right-narrow)
			out.Shape.Holes = append(out.Shape.Holes, append(window, arc(spot, hub*root, from+right-wide, from+wide)...))
		}
	}
	return out
}

// around is a point so far from another, at an angle clockwise from the top.
func around(at outlines.Point, from, angle float64) outlines.Point {
	sin, cos := math.Sincos(angle)
	return outlines.Point{at[0] + from*sin, at[1] + from*cos}
}

// arc is part of a circle from one angle to another.
func arc(spot func(from, angle float64) outlines.Point, radius, start, end float64) (out []outlines.Point) {
	n := int(math.Ceil(math.Abs(end-start) / bend))
	for i := range n + 1 {
		out = append(out, spot(radius, start+(end-start)*float64(i)/float64(n)))
	}
	return out
}
