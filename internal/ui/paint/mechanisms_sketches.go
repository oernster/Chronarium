package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/ui/theme"
)

// The still drawings of the mechanisms no construction was worked out for (FR-033) and of the kinds
// no photograph was found of (FR-022). Each is drawn
// about the middle of a box 200 wide and 140 tall, its heights downward and its angles clockwise
// from the right. Which of them are shown is told by the application's list of sketches.

// pen draws one of them.
type pen struct{ *sheet }

type (
	spot = [2]float64
	dots = []spot
)

var sketched = map[string]func(pen){
	"mainspring_and_barrel": pen.mainspring, "fusee": pen.fusee, "remontoire": pen.remontoire, "coaxial_escapement": pen.coaxial,
	"sundial": pen.sundial, "water_clock_constant_level": pen.waterClock, "balance_and_spring": pen.balance, "tuning_fork": pen.fork,
	"caesium_beam": pen.beam, "caesium_fountain": pen.fountain, "optical_lattice": pen.lattice, "compensated_pendulum": pen.gridiron,
	"bimetal_balance": pen.bimetal, "tourbillon": pen.tourbillon, "striking": pen.striking, "quartz_divider": pen.quartz,
	"merkhet": pen.merkhet,
}

// sketch draws that of a mechanism or a kind in the middle of r. It answers where its points are.
func (s *sheet) sketch(id string, r image.Rectangle) atlas.Placed {
	const wide, tall = 100, 70 // to each side of the middle
	at, _ := atlas.PlaceBox([4]float64{-wide, -tall, wide, tall}, r, false)
	draw, ok := sketched[id]
	if !ok {
		s.Cut = append(s.Cut, "the drawing of "+id)
		return at
	}
	mid := at.To([2]float64{})
	on := *s.Sheet
	on.Canvas = s.Within(at.Scale, image.Pt(int(math.Round(mid[0])), int(math.Round(mid[1]))))
	draw(pen{&sheet{Sheet: &on, g: s.g}})
	return at
}

// line draws a line through points in one colour.
func (p pen) line(col color.Color, wide float64, of ...spot) {
	p.Polyline(of, wide, func(int) color.Color { return col })
}

// edged draws a line through points with a black edge along it.
func (p pen) edged(col color.Color, wide, edge float64, of ...spot) {
	p.line(theme.Black, wide+edge+edge, of...)
	p.line(col, wide, of...)
}

// box draws a rectangle with a line round it from its left top corner.
func (p pen) box(x, y, w, h float64, fill color.Color, wide float64) {
	p.outlined(dots{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}, fill, wide)
}

// bar draws a straight piece so broad between the middles of its ends.
func (p pen) bar(from, to spot, broad float64, fill color.Color, wide float64) {
	far := math.Hypot(to[0]-from[0], to[1]-from[1])
	x, y := (from[1]-to[1])/far*broad/2, (to[0]-from[0])/far*broad/2
	p.outlined(dots{{from[0] + x, from[1] + y}, {to[0] + x, to[1] + y}, {to[0] - x, to[1] - y}, {from[0] - x, from[1] - y}}, fill, wide)
}

// disc draws a circle with a line round it; nil fills it with nothing.
func (p pen) disc(x, y, r float64, fill color.Color, wide float64) {
	if fill != nil {
		p.Disc(x, y, r, fill)
	}
	p.Ring(x, y, r+wide/2, wide, theme.Black)
}

// arrow draws a line with a point at its end.
func (p pen) arrow(from, to spot, col color.Color, wide, head float64) {
	far := math.Hypot(to[0]-from[0], to[1]-from[1])
	dx, dy := (to[0]-from[0])/far*head, (to[1]-from[1])/far*head
	base := spot{to[0] - dx, to[1] - dy}
	p.line(col, wide, from, base)
	p.Polygon(dots{to, {base[0] - dy/2, base[1] + dx/2}, {base[0] + dy/2, base[1] - dx/2}}, col)
}

// rad is an angle told in degrees.
func rad(degrees float64) float64 { return degrees * math.Pi / 180 }

// off is what lies so far from a place at an angle.
func off(x, y, r, at float64) spot {
	sin, cos := math.Sincos(at)
	return spot{x + r*cos, y + r*sin}
}

// cog is a toothed wheel about a middle. Its radius is that at which it rolls on another; phase is
// the angle of the middle of one of its teeth.
type cog struct {
	teeth          int
	x, y, r, phase float64
}

// mate is a wheel of so many teeth that this one drives at an angle from it: it stands where the
// two roll on each other with a gap where this one has a tooth.
func (c cog) mate(at float64, teeth int) cog {
	n, of := float64(c.teeth), float64(teeth)
	r := c.r * of / n
	past := math.Mod(at-c.phase, 2*math.Pi/n) // from this wheel's tooth to where they meet
	on := off(c.x, c.y, c.r+r, at)
	return cog{teeth, on[0], on[1], r, at + math.Pi + past*n/of + math.Pi/of}
}

// outline is the wheel's edge.
func (c cog) outline() (out dots) {
	const over, under, foot, tip = .9, 1.1, .3, .14 // in shares of its size and of a tooth's place
	size, each := 2*c.r/float64(c.teeth), 2*math.Pi/float64(c.teeth)
	for i := range c.teeth {
		for _, q := range []spot{{c.r - under*size, -foot}, {c.r + over*size, -tip}, {c.r + over*size, tip}, {c.r - under*size, foot}} {
			out = append(out, off(c.x, c.y, q[0], c.phase+each*(float64(i)+q[1])))
		}
	}
	return out
}

// rim draws a wheel of which the middle is cut away, so that what stands behind it is seen.
func (p pen) rim(x, y, inner float64, edge dots, fill color.Color, wide float64) {
	p.Shape(fill, canvas.Bounds(edge), func(at canvas.Pen) {
		canvas.PolygonPath(at, edge)
		canvas.CirclePath(at, x, y, inner, false)
	})
	p.outlined(edge, nil, wide)
	p.disc(x, y, inner, nil, wide)
}

// spokes hold a rim to its middle.
func (p pen) spokes(x, y, r, phase float64) {
	const arms, wide = 4, 2.5
	for i := range arms {
		p.line(theme.Black, wide, spot{x, y}, off(x, y, r, phase+2*math.Pi/arms*float64(i)))
	}
}

// ratchet is the edge of a wheel of pointed teeth, each steep on the side that goes first as the
// wheel turns clockwise; on the other side where back is below nought. The steep side is cut under
// by back of an angle.
func ratchet(teeth int, x, y, root, tip, phase, back float64) (out dots) {
	for i := range teeth {
		at := phase + 2*math.Pi*float64(i)/float64(teeth)
		out = append(out, off(x, y, tip, at), off(x, y, root, at-back))
	}
	if back < 0 { // the foot comes before the tip
		for i := range teeth {
			out[2*i], out[2*i+1] = out[2*i+1], out[2*i]
		}
	}
	return out
}

// spiral is a spring about a middle, from one distance to another.
func spiral(x, y, from, to, start, turns float64) dots {
	const steps = 240
	out := make(dots, steps+1)
	for i := range out {
		part := float64(i) / steps
		out[i] = off(x, y, from+(to-from)*part, start+2*math.Pi*turns*part)
	}
	return out
}

// arcAt is part of a circle about a middle, from one angle to another, in degrees clockwise from
// the top.
func arcAt(x, y, r, from, to float64) dots {
	const steps, half = 48, 180
	out := make(dots, steps+1)
	for i := range out {
		sin, cos := math.Sincos((from + (to-from)*float64(i)/steps) * math.Pi / half)
		out[i] = spot{x + r*sin, y - r*cos}
	}
	return out
}

// mainspring draws the spring held to the arbor at its inner end and to the barrel at its outer.
func (p pen) mainspring() {
	const wall, arbor, turns = 54, 13, 4.25
	p.outlined(cog{teeth: 48, r: 64}.outline(), theme.Brass, 3)
	p.disc(0, 0, wall, theme.White, 4)
	p.line(theme.Spring, 5, spiral(0, 0, arbor, wall-2, 0, turns)...)
	p.box(-5, wall-7, 10, 6, theme.Black, 1) // what holds it to the barrel
	p.disc(0, 0, arbor, theme.Arbor, 4)
}

// fusee draws the barrel, the chain and the cone it is wound on. The spring's pull falls evenly
// as it lets down; the cone is as much wider as the pull is weaker, so that the two make one turning
// force. The chain comes off it from the narrow end and is wound on the barrel.
func (p pen) fusee() {
	const (
		mid, top, tall, turns, small = 44, -50, 88, 8, 17
		falls                        = .62 // how much of its pull the spring loses
		left, right, up, foot        = -96, -20, -44, 50
		off, chain, groove           = 3, 4.5, 2 // turns of chain that have come off it; how thick lines are
	)
	wide := func(t float64) float64 { return small / (1 - falls*t) }
	at := func(turn float64) float64 { return top + tall*turn/turns }
	p.box(mid-4, -66, 8, 132, theme.Steel, 3) // the arbors
	p.box((left+right)/2-4, -62, 8, 124, theme.Steel, 3)
	p.box(left, up, right-left, foot-up, theme.Brass, 4)
	var one, other dots
	const steps = 40
	for i := range steps + 1 {
		t := float64(i) / steps
		one = append(one, spot{mid - wide(t), top + tall*t})
		other = append(dots{{mid + wide(t), top + tall*t}}, other...)
	}
	p.outlined(append(one, other...), theme.Weight, 4)
	for i := 1; i < turns; i++ {
		r, line := wide(float64(i)/turns), float64(groove)
		if i >= off {
			line = chain
		}
		p.line(theme.Black, line, spot{mid - r, at(float64(i))}, spot{mid + r, at(float64(i))})
	}
	for i := 1; i <= off; i++ {
		p.line(theme.Black, chain, spot{left, at(float64(i))}, spot{right, at(float64(i))})
	}
	p.line(theme.Black, chain, spot{right, at(off)}, spot{mid - wide(float64(off)/turns), at(off)})
	p.box(mid-52, top+tall, 104, 14, theme.Brass, 3) // the gear that turns with it
	const teeth, step = 16, 6.5
	for i := 1; i < teeth; i++ {
		x := mid - 52 + step*float64(i)
		p.line(theme.Black, groove, spot{x, top + tall}, spot{x, top + tall + 14})
	}
}

// remontoire draws one that a weight drives. The arm turns freely about the arbor of the escape
// wheel; the wheel it carries drives the pinion there. As the weight goes down that wheel's own
// pinion rolls on the wheel of the train, which stands. Twice in a turn of the escape wheel a notch
// lets the fly's arm by: the train then goes on a step and lifts the arm.
func (p pen) remontoire() {
	const x, y, fine, reach, blade = -28, 12, 1.5, 106, 19
	slope := rad(-12)
	train := cog{teeth: 40, x: x, y: y, r: 40, phase: slope}
	low := train.mate(slope, 8)
	scape := cog{teeth: 10, x: x, y: y, r: 10, phase: slope}
	carried := scape.mate(slope, 38)
	next := train.mate(math.Pi, 8)
	flies := cog{teeth: 20, x: next.x, y: next.y, r: 20}
	fly := flies.mate(rad(-60), 6)
	p.rim(x, y, 32, train.outline(), theme.Brass, fine)
	p.spokes(x, y, 32, rad(45))
	p.rim(flies.x, flies.y, 14, flies.outline(), theme.Brass, fine)
	p.spokes(flies.x, flies.y, 14, rad(45))
	p.spokes(carried.x, carried.y, 30, rad(33))
	for _, w := range []cog{next, low} {
		p.outlined(w.outline(), theme.Arbor, fine)
	}
	p.rim(carried.x, carried.y, 30, carried.outline(), theme.Steel, fine)
	p.rim(x, y, 16, ratchet(15, x, y, 20, 26, 0, rad(-6)), theme.Detector, fine)
	p.spokes(x, y, 16, rad(33))
	p.outlined(scape.outline(), theme.Arbor, fine)
	p.line(theme.Black, 4, spot{x, y}, off(x, y, reach-8, slope))
	at := off(x, y, reach, slope)
	p.box(at[0]-10, at[1]-10, 20, 20, theme.Weight, 3)
	p.outlined(fly.outline(), theme.Arbor, fine)
	stops := math.Atan2(y-fly.y, x-fly.x)
	for _, a := range []float64{stops, stops + math.Pi} {
		p.line(theme.Black, 2.5, spot{fly.x, fly.y}, off(fly.x, fly.y, math.Hypot(x-fly.x, y-fly.y)-4, a))
		p.line(theme.Black, 6, off(fly.x, fly.y, blade/2, a+math.Pi/2), off(fly.x, fly.y, blade, a+math.Pi/2))
		p.line(theme.Black, 2.5, spot{fly.x, fly.y}, off(fly.x, fly.y, blade, a+math.Pi/2))
	}
	for _, q := range []spot{{x, y}, {carried.x, carried.y}, {next.x, next.y}} {
		p.disc(q[0], q[1], 3, theme.White, 2)
	}
}

// coaxial draws the two wheels on one arbor, the lever with its three pallets and the roller on
// the balance staff. A tooth of the larger wheel stands locked on one pallet of the lever, whose
// third is ready for a tooth of the smaller. The balance swings free, with the pallet that the
// larger wheel drives on its way back and the pin that moves the lever.
func (p pen) coaxial() {
	const (
		x, y, teeth        = -37, -10, 8
		tip, root          = 55, 46.5
		small, held, ready = 33, 97.8, 57 // the smaller wheel's reach; where a tooth of each is
		rollX, rollY       = x + 93, y
		roller, hollow     = 34, 21
		jewel, line        = 5.5, 2.5
	)
	lever := func(q spot) spot { return spot{x + q[0], y + q[1]} }
	p.outlined(ratchet(teeth, x, y, root, tip, rad(held), rad(4)), theme.Brass, 3)
	var smaller dots
	for i := range teeth {
		a := ready + 360/teeth*float64(i)
		for _, q := range []spot{{14, -32}, {24, -24}, {31, -13}, {small, 0}, {26, -7}, {20, -10}, {14, -9}} {
			smaller = append(smaller, off(x, y, q[0], rad(a+q[1])))
		}
	}
	p.outlined(smaller, theme.Weight, line)
	p.disc(x, y, 5, theme.White, 3)
	p.disc(rollX, rollY, roller, theme.White, 3)
	p.bar(off(rollX, rollY, hollow-2, rad(14)), off(rollX, rollY, tip-roller+19, rad(14)), jewel, theme.Arbor, line)
	p.disc(rollX, rollY, hollow, theme.White, line)
	pin := off(rollX, rollY, 28, rad(-22))
	p.disc(pin[0], pin[1], 3.5, theme.Arbor, line)
	p.disc(rollX, rollY, 6, theme.Steel, 3)
	for _, q := range [][2]spot{{{-12, 63}, {-12, 51.5}}, {{68, 46}, {56, 37}}, {{23, 62}, {14.5, 30}}} {
		p.bar(lever(q[0]), lever(q[1]), jewel, theme.Arbor, line)
	}
	// The fork, told by how far from the roller's middle and to which side of the lever.
	bend := lever(spot{60, 51})
	toward := math.Atan2(bend[1]-rollY, bend[0]-rollX)
	body := dots{lever(spot{-17, 68}), lever(spot{27, 67}), bend, off(rollX, rollY, 39, toward)}
	p.line(theme.Black, 12, body...)
	var fork dots
	for _, q := range []spot{{40, -9.5}, {24, -9.5}, {24, -4.5}, {33, -4.5}, {33, 4.5}, {24, 4.5}, {24, 9.5}, {40, 9.5}} {
		on := off(rollX, rollY, q[0], toward)
		fork = append(fork, off(on[0], on[1], q[1], toward+math.Pi/2))
	}
	p.outlined(fork, theme.Steel, line)
	p.line(theme.Steel, 7.5, body...)
	p.disc(body[1][0], body[1][1], 4, theme.White, 3)
}
