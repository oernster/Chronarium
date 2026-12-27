package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"

	"chronarium/internal/domain/mechanisms"

	"chronarium/internal/application"
)

// The space round the signs of a train.
const (
	signAir   = 10
	turnWide  = 20                            // half the head of a turning arrow
	turnRound = labRound + signAir + turnWide // the radius of one round a number
	turnLeast = 60                            // a tighter one is hard to read inside a wheel
	turnOut   = signAir + turnWide            // from the teeth to one round a wheel
)

// numberSign is the number of a wheel: where it is and where on the wheel its line ends, the same
// place where it needs none.
type numberSign struct{ at, of labPoint }

func (numberSign) px() int { return atlas.SmallPx - labEdge }

// turnSign is an arrow round a place from one angle to another, clockwise from the top.
type turnSign struct {
	about       labPoint
	r, from, to float64
}

// trainSigns are the number of every wheel and the arrow of every arbor.
type trainSigns struct {
	numbers []numberSign
	arrows  []turnSign
}

// rounded is a wheel on the page.
type rounded struct {
	at          labPoint
	outer, root float64
	arbor       int
	behind      bool
	clockwise   bool
}

// signsOf finds a place for each sign of a train drawn in r: in its wheel or on it where there
// is room, else beside it with a line to it. It is false where one is over another sign, over
// another wheel, over the note or out of the drawing.
func signsOf(of application.TrainDrawing, r, drawing, note image.Rectangle) (signs trainSigns, ok bool) {
	at, _ := atlas.PlaceBox(of.Works.Box, r, false)
	var wheels []rounded
	for _, w := range of.Wheels {
		wheels = append(wheels, rounded{at: at.To(w.At), outer: w.Outer * at.Scale, root: w.Root * at.Scale, arbor: w.Arbor, behind: w.Behind, clockwise: w.Way == mechanisms.Clockwise})
	}
	clear := clearing{wheels: wheels, drawing: drawing, note: note}
	for _, w := range wheels {
		if clear.noted(w.at, w.outer) {
			return signs, false
		}
	}
	signs.numbers = make([]numberSign, len(wheels))
	for i, w := range wheels {
		mate := clear.mate(i)
		if last := mate >= 0 && mate < i; last {
			continue // it has its signs already
		}
		large, small := i, mate
		if mate >= 0 && !w.behind {
			large, small = mate, i
		}
		if !clear.arbor(&signs, large, small) {
			return signs, false
		}
	}
	return signs, true
}

// clearing is what the signs must keep clear of.
type clearing struct {
	wheels        []rounded
	drawing, note image.Rectangle
	numbers       []labPoint
}

// mate is the other wheel of an arbor; less than 0 for none.
func (c *clearing) mate(of int) int {
	for i, w := range c.wheels {
		if i != of && w.arbor == c.wheels[of].arbor {
			return i
		}
	}
	return -1
}

// arbor places the signs of one: the number of its large wheel, that of the small one over it if
// there is one, the arrow.
func (c *clearing) arbor(signs *trainSigns, large, small int) bool {
	big, taken := c.wheels[large], 0.0 // taken is how far from the arbor another wheel lies on it
	put := func(i int, n numberSign) {
		signs.numbers[i] = n
		c.numbers = append(c.numbers, n.at)
	}
	var out []numberSign // those beside their wheel
	beside := func(i int) bool {
		n, ok := c.outside(i)
		if ok {
			put(i, n)
			out = append(out, n)
		}
		return ok
	}
	if small >= 0 {
		little := c.wheels[small]
		taken = little.outer
		if little.root >= labRound+signAir/2 {
			put(small, numberSign{little.at, little.at})
		} else if !beside(small) {
			return false
		}
	}
	switch middle := (taken + big.root) / 2; {
	case small < 0 && big.root >= labRound+signAir/2:
		put(large, numberSign{big.at, big.at})
		taken = labRound
	case small >= 0 && big.root-taken >= 2*labRound+signAir:
		// As near the arbor as it may be, which leaves the most room for the arrow.
		side := 270.0
		if large > small { // the wheel that drives the small one is there
			side = 90
		}
		at := labAt(big.at, min(middle, taken+labRound+signAir), side)
		put(large, numberSign{at, at})
	default:
		if !beside(large) {
			return false
		}
	}
	turn, ok := c.turning(big, taken)
	if !ok && len(out) > 0 { // round a number, as round the wheel
		const half = 70
		turn, ok = turnSign{about: out[len(out)-1].at, r: turnRound, from: -half, to: half}.way(big.clockwise), true
	}
	signs.arrows = append(signs.arrows, turn)
	return ok
}

func (t turnSign) way(clockwise bool) turnSign {
	if !clockwise {
		t.from, t.to = t.to, t.from
	}
	return t
}

// outside is a place for a wheel's number over it, else under it, as near as is clear, with room
// for an arrow round it.
func (c *clearing) outside(of int) (numberSign, bool) {
	const step, room = 4, turnRound + turnWide + signAir
	w := c.wheels[of]
	for _, way := range []float64{0, 180} {
		for far := w.outer + room; ; far += step {
			at := labAt(w.at, far, way)
			if !c.within(at, room) {
				break
			}
			if !c.noted(at, room) && c.free(at, room) {
				return numberSign{at: at, of: labAt(w.at, w.root/2, way)}, true
			}
		}
	}
	return numberSign{}, false
}

// turning is an arrow for an arbor: on its large wheel, outside what is taken there, else round
// it.
func (c *clearing) turning(w rounded, taken float64) (turnSign, bool) {
	const inner, outer, half, small, sides = .65, .75, 42, 30, 4 // half of an arrow's angle
	low, high := max(turnLeast, taken+turnWide+signAir/2), w.root-turnWide-signAir/2
	middles := [sides]float64{77, 0, 283, 180}
	if !w.clockwise {
		middles = [sides]float64{281, 77, 0, 180}
	}
	for _, over := range []int{w.arbor, -1} { // over no other wheel, else over one
		for _, part := range []float64{inner, outer, 1, 0} {
			r := min(max(part*w.root, low), high)
			for _, m := range middles {
				if t := (turnSign{about: w.at, r: r, from: m - half, to: m + half}); low <= high && c.clear(t, over) {
					return t.way(w.clockwise), true
				}
			}
		}
	}
	for _, over := range []int{w.arbor, -1} {
		for _, m := range [sides]float64{0, 180, 90, 270} {
			for _, wide := range []float64{half, small} {
				if t := (turnSign{about: w.at, r: w.outer + turnOut, from: m - wide, to: m + wide}); c.clear(t, over) {
					return t.way(w.clockwise), true
				}
			}
		}
	}
	return turnSign{}, false
}

// clear says whether an arrow is over nothing: no number. One round an arbor is over no wheel of
// another arbor either.
func (c *clearing) clear(t turnSign, round int) bool {
	for _, p := range labArc(t.about, t.r, t.from, t.to) {
		if !c.within(p, turnWide) || c.noted(p, turnWide) {
			return false
		}
		for _, n := range c.numbers {
			if math.Hypot(p[0]-n[0], p[1]-n[1]) < labRound+turnWide {
				return false
			}
		}
		for _, w := range c.wheels {
			if round >= 0 && w.arbor != round && math.Hypot(p[0]-w.at[0], p[1]-w.at[1]) < w.outer+turnWide {
				return false
			}
		}
	}
	return true
}

// free says whether a circle is over no wheel and no number.
func (c *clearing) free(at labPoint, r float64) bool {
	for _, w := range c.wheels {
		if math.Hypot(at[0]-w.at[0], at[1]-w.at[1]) < w.outer+r {
			return false
		}
	}
	for _, n := range c.numbers {
		if math.Hypot(at[0]-n[0], at[1]-n[1]) < labRound+r {
			return false
		}
	}
	return true
}

func (c *clearing) within(at labPoint, r float64) bool {
	d := c.drawing
	return at[0]-r > float64(d.Min.X) && at[0]+r < float64(d.Max.X) && at[1]-r > float64(d.Min.Y) && at[1]+r < float64(d.Max.Y)
}

// noted says whether a circle is over the note.
func (c *clearing) noted(at labPoint, r float64) bool {
	if c.note.Empty() {
		return false
	}
	x := min(max(at[0], float64(c.note.Min.X)), float64(c.note.Max.X))
	y := min(max(at[1], float64(c.note.Min.Y)), float64(c.note.Max.Y))
	return math.Hypot(at[0]-x, at[1]-y) < r
}
