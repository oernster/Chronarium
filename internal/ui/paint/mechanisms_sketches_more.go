package paint

import (
	"image/color"
	"math"

	"chronarium/internal/ui/theme"
)

// The rest of the still drawings: the Sun and water, what swings, atoms, what corrects, what
// strikes and what divides.

// seen is a place on a level plate as the eye has it from above and a little to one side: east
// and north on the plate and up from it, all in the units of the drawing.
func seen(east, north, up float64) spot {
	const turned, height, down = 28, 50, 6 // degrees round and above the plate; how low its middle is
	sin, cos := math.Sincos(rad(turned))
	over, level := math.Sincos(rad(height))
	return spot{east*cos + north*sin, down - (north*cos-east*sin)*over - up*level}
}

// sundial draws a level one made for one latitude. Its style leans at that angle toward the pole.
// The angle of an hour's line from that of noon has the tangent sin(latitude) x tan(hour angle);
// the shadow is that of the style on the day the Sun stands over the equator.
func (p pen) sundial() {
	const (
		latitude, hour, perHour  = 40, 3, 15 // degrees north; hours after noon; degrees the Sun goes in one
		plate, inner, outer      = 84, 60, 77
		foot, style, thick, side = -34, 66, 8, 180 // where the style starts, how long it is; the plate
	)
	sin, cos := math.Sincos(rad(latitude))
	round := func(r, up float64) (out dots) {
		for i := range side {
			q := off(0, 0, r, 2*math.Pi*float64(i)/side)
			out = append(out, seen(q[0], q[1], up))
		}
		return out
	}
	p.outlined(round(plate, -thick), theme.Black, 4)
	p.outlined(round(plate, 0), theme.Brass, 4)
	// upTo is how far from the foot of the style a line at an angle from noon meets a circle.
	upTo := func(r, at float64) float64 {
		along := -foot * math.Cos(at)
		return along + math.Sqrt(along*along-foot*foot+r*r)
	}
	for h := -6; h <= 6; h++ {
		turn := rad(perHour * float64(h))
		at := math.Atan2(sin*math.Sin(turn), math.Cos(turn))
		on := func(r float64) spot { return seen(r*math.Sin(at), foot+r*math.Cos(at), 0) }
		p.line(theme.Black, 3, on(upTo(inner, at)), on(upTo(outer, at)))
	}
	base, high := style*cos, style*sin
	turn := rad(perHour * hour)
	start, under, tip := seen(0, foot, 0), seen(0, foot+base, 0), seen(0, foot+base, high)
	p.Polygon(dots{start, seen(high*math.Tan(turn)/cos, foot+base+high*sin/cos, 0), under}, theme.Grey)
	p.outlined(dots{start, under, tip}, theme.Arbor, 3)
}

// waterClock draws the reservoir, the tank between that keeps the level and the vessel that fills.
func (p pen) waterClock() {
	for _, t := range []struct{ x, y, w, h, level float64 }{{-94, -64, 58, 44, 12}, {-24, -28, 52, 44, 8}, {44, 8, 52, 58, 24}} {
		p.Polygon(dots{{t.x, t.y + t.level}, {t.x + t.w, t.y + t.level}, {t.x + t.w, t.y + t.h}, {t.x, t.y + t.h}}, theme.Water)
		p.line(theme.Black, 5, spot{t.x, t.y}, spot{t.x, t.y + t.h}, spot{t.x + t.w, t.y + t.h}, spot{t.x + t.w, t.y})
	}
	const falls, spout = 26, 21
	for _, q := range (dots{{-36, -44}, {28, 8}}) {
		p.line(theme.Black, 6, q, spot{q[0] + spout, q[1]})
		p.line(theme.Stream, 5, spot{q[0] + spout, q[1]}, spot{q[0] + spout, q[1] + falls})
	}
	p.line(theme.Black, 5, spot{60, 8}, spot{96, 8}) // the edge the rod is read against
	p.line(theme.Black, 5, spot{76, -50}, spot{76, 32})
	p.box(64, 28, 24, 10, theme.Arbor, 3)
	for i := range 5 {
		y := -46 + 11*float64(i)
		p.line(theme.Black, 3, spot{76, y}, spot{86, y})
	}
}

// balance draws the wheel with its spring, held to the staff at its inner end and to the stud at
// its outer. The stud stands still.
func (p pen) balance() {
	const staff, out, turns = 9, 36, 3.5
	p.disc(0, 0, 62, theme.Brass, 4)
	p.disc(0, 0, 48, theme.White, 4)
	p.box(-5, -50, 10, 100, theme.Brass, 3)
	p.line(theme.Spring, 4, spiral(0, 0, staff, out, 0, turns)...)
	p.box(-out-6, -6, 10, 12, theme.Weight, 3)
	p.disc(0, 0, staff, theme.Arbor, 4)
}

// fork draws a tuning fork whose two ends carry magnets about coils that stand still. The pawl on
// one side of it pushes the index wheel round; another, on a post, keeps that from going back.
func (p pen) fork() {
	const (
		out, in, top, bend, right, left = 25, 12, -62, 14, 90, 270
		x, y, tip, root, teeth          = 66, 32, 26, 21, 24
		push, stop                      = -105, 0 // where on the wheel the two pawls are, in degrees
	)
	ring := append(dots{{-out, top}}, arcAt(0, bend, out, left, right)...)
	ring = append(ring, spot{out, top}, spot{in, top})
	ring = append(ring, arcAt(0, bend, in, right, left)...)
	p.outlined(append(ring, spot{-in, top}), theme.Steel, 4)
	p.box(-6, bend+out-2, 12, 28, theme.Steel, 4)
	for _, side := range []float64{-1, 1} {
		p.magnet(side, out)
	}
	p.outlined(ratchet(teeth, x, y, root, tip, rad(push), rad(-2)), theme.Brass, 2)
	p.disc(x, y, 5, theme.White, 3)
	at := off(x, y, tip-3, rad(push-4))
	p.line(theme.Arbor, 4, spot{out + 2, at[1] - 3}, at)
	held := off(x, y, tip-3, rad(stop-4))
	p.line(theme.Arbor, 4, spot{held[0] + 5, held[1] - 24}, held)
	p.disc(held[0]+5, held[1]-24, 4, theme.Black, 1)
}

// magnet draws a cup at one end of the fork and the coil within it, whose foot stands still.
func (p pen) magnet(side, from float64) {
	const cup, high, wall, low, coil, turns, step = 34, -58, 5, -26, 44, 6, 6.5
	x := func(far float64) float64 { return side * (from + far) }
	p.line(theme.Black, 6, spot{x(coil), (high + low) / 2}, spot{side * 97, (high + low) / 2}, spot{side * 97, low + 6})
	p.outlined(dots{{x(8), high + 9}, {x(coil), high + 9}, {x(coil), low - 9}, {x(8), low - 9}}, theme.Weight, 3)
	for i := range turns {
		q := x(8 + step*float64(i))
		p.line(theme.Black, 2, spot{q, high + 9}, spot{q, low - 9})
	}
	p.outlined(dots{{x(0), high}, {x(cup), high}, {x(cup), high + wall}, {x(5), high + wall}, {x(5), low - wall}, {x(cup), low - wall}, {x(cup), low}, {x(0), low}}, theme.Steel, 3)
}

// beam draws the way of the atoms from the oven through the first magnet, both ends of the cavity
// and the second magnet to the detector.
func (p pen) beam() {
	const side, arm, high, low, floor, stem = 32, 12, -14, 30, 42, 66
	for _, x := range []float64{-62, 42} {
		p.box(x, -40, 20, 26, theme.Weight, 4)
		p.box(x, 14, 20, 26, theme.Weight, 4)
	}
	p.outlined(dots{{-side, high}, {arm - side, high}, {arm - side, low}, {side - arm, low}, {side - arm, high}, {side, high}, {side, floor},
		{6, floor}, {6, stem}, {-6, stem}, {-6, floor}, {-side, floor}}, theme.White, 4)
	p.line(theme.Spring, 5, spot{-84, 24}, spot{-52, 0}, spot{52, 0}, spot{88, -28})
	p.box(-98, 14, 24, 24, theme.Arbor, 4)
	p.box(80, -46, 18, 26, theme.Detector, 4)
}

// fountain draws the six beams that meet where the cloud is made, four of them level, the cavity
// it goes up and comes down through and the beam and detector that read it.
func (p pen) fountain() {
	const wide, top, foot, made, cavity, tall, hole, read = 37, -60, 60, 36, -16, 14, 18, 8
	p.box(-wide, top, 2*wide, foot-top, theme.White, 5)
	for _, side := range []float64{-1, 1} {
		for _, down := range []float64{-1, 1} {
			p.arrow(spot{side * 88, made + 18*down}, spot{side * 14, made + 6*down}, theme.Arbor, 4, 11)
		}
		p.arrow(spot{0, side * 70}, spot{0, made + side*14}, theme.Arbor, 4, 11)
		p.box(min(side*hole, side*(wide-3)), cavity, wide-3-hole, tall, theme.Weight, 3)
	}
	p.arrow(spot{-11, 24}, spot{-11, -42}, theme.Black, 3, 10)
	p.arrow(spot{11, -42}, spot{11, 24}, theme.Black, 3, 10)
	p.arrow(spot{-88, read}, spot{-15, read}, theme.Arbor, 3, 9)
	p.box(wide+8, read-9, 14, 18, theme.Detector, 3)
	p.disc(0, made, 9, theme.Spring, 3)
}

// lattice draws light in waves with an atom in the foot of each.
func (p pen) lattice() {
	const steps, waves, wide, mid, high, atom, sits = 144, 3, 96, 24, 20, 8, 31
	light := make(dots, steps+1)
	for i := range light {
		part := float64(i) / steps
		light[i] = spot{-wide + 2*wide*part, mid - high*math.Cos(2*math.Pi*waves*part)}
	}
	p.line(theme.Arbor, 7, light...)
	for i := range waves {
		p.disc(-64+64*float64(i), sits, atom, theme.Spring, 4)
	}
	for _, side := range []float64{-1, 1} {
		p.arrow(spot{side * 96, -34}, spot{side * 30, -34}, theme.Arbor, 6, 18)
	}
}

// gridiron draws the nine rods a pendulum of steel and brass needs. The outermost of steel hang from
// the top bar and hold the lowest; those of brass stand on a bar and lift the next one. So warmth
// lets the bob down by the steel and lifts it by the brass.
func (p pen) gridiron() {
	const apart, wide, half, line = 11, 6, 3, 1.5
	const bob, bobAt, out = 20, 49, 4 * apart
	bars := []float64{-56, 24, -46, 14, -36} // from the outermost inward
	p.box(-wide/2, -70, wide, 14, theme.Steel, line)
	for i, y := range bars[1:] {
		hue := color.Color(theme.Steel)
		if i%2 == 1 {
			hue = theme.Brass
		}
		x, up := float64(out-i*apart), min(y, bars[i])
		for _, side := range []float64{-x, x} {
			p.box(side-wide/2, up, wide, math.Abs(y-bars[i]), hue, line)
		}
	}
	for i, y := range bars {
		reach := float64(out - max(i-1, 0)*apart + wide - 1)
		p.box(-reach, y-half, 2*reach, 2*half, theme.Black, 1)
		if i%2 == 1 { // the rod of the bob goes through a hole in it
			p.Polygon(dots{{-wide/2 - 2, y - half - 1}, {wide/2 + 2, y - half - 1}, {wide/2 + 2, y + half + 1}, {-wide/2 - 2, y + half + 1}}, theme.White)
		}
	}
	p.box(-wide/2, bars[4]+half, wide, bobAt-bars[4]-half, theme.Steel, line)
	p.disc(0, bobAt, bob, theme.Weight, 4)
}

// bimetal draws a balance whose rim is cut in two arms, brass outside and steel inside, each held
// at one end alone and with its weights.
func (p pen) bimetal() {
	const ends, half, apart, weightAt = 158, 180, 32, 68
	for _, from := range []float64{0, half} {
		for _, rim := range []struct {
			r   float64
			hue color.Color
		}{{60, theme.Brass}, {49, theme.Steel}} {
			p.edged(rim.hue, 11, 2.5, arcAt(0, 0, rim.r, from, from+ends)...)
		}
		for i := range 4 {
			at := off(0, 0, weightAt, rad(from-60+apart*float64(i)))
			p.Disc(at[0], at[1], 6, theme.Black)
		}
	}
	p.box(-6, -48, 12, 96, theme.Steel, 4)
	p.disc(0, 0, 9, theme.White, 4)
}

// tourbillon draws the carriage as it is seen from below, turned by the pinion in its middle. It
// takes the escape pinion round the fourth wheel, which stands still, so that the escape wheel on
// that pinion turns; the balance wheel is about the middle of the carriage.
func (p pen) tourbillon() {
	const arms, cage, broad, balance, scape, edge, fine = 3, 65, 5, 51, 14, 2, 1.5
	at := rad(-40)
	fourth := cog{teeth: 30, r: 27, phase: at}
	pinion := fourth.mate(at, 8)
	for i := range arms {
		p.edged(theme.Steel, broad, edge, spot{}, off(0, 0, cage-edge, at+rad(360/arms*float64(i))))
	}
	p.edged(theme.Weight, broad, edge, off(0, 0, balance-edge, rad(50)), off(0, 0, balance-edge, rad(230)))
	for _, w := range []struct {
		r   float64
		hue color.Color
	}{{cage, theme.Steel}, {balance, theme.Weight}} {
		p.Ring(0, 0, w.r+broad/2.+edge, broad+edge+edge, theme.Black)
		p.Ring(0, 0, w.r+broad/2., broad, w.hue)
	}
	p.outlined(ratchet(15, pinion.x, pinion.y, scape-4, scape, 0, rad(6)), theme.Detector, fine)
	p.outlined(fourth.outline(), theme.Brass, fine)
	p.outlined(pinion.outline(), theme.Arbor, fine)
	p.disc(0, 0, 13, theme.White, 2)
	p.outlined(cog{teeth: 8, r: 8}.outline(), theme.Arbor, fine)
	for _, q := range []spot{{}, {pinion.x, pinion.y}} {
		p.disc(q[0], q[1], 2, theme.White, 1.5)
	}
}

// striking draws the wheel of the striking train whose pins draw the hammer back, the hammer and
// the gong it falls on, a coil of wire held at its inner end.
func (p pen) striking() {
	const (
		x, y, pins, pinAt, pin, first = -60, 18, 8, 22, 3, 22
		gongX, gongY, near, far       = 52, -14, 16, 42
	)
	p.outlined(cog{teeth: 36, x: x, y: y, r: 32}.outline(), theme.Brass, 2)
	for i := range pins {
		at := off(x, y, pinAt, rad(first+360/pins*float64(i)))
		p.Disc(at[0], at[1], pin, theme.Black)
	}
	p.disc(x, y, 5, theme.White, 3)
	hinge, tail := spot{-8, 48}, off(x, y, pinAt, rad(first))
	tail[1] += pin + 2.5
	p.edged(theme.Steel, 3, 1.5, tail, hinge, spot{-3, -14})
	p.disc(hinge[0], hinge[1], 4, theme.White, 3)
	p.box(-14, -24, 20, 20, theme.Arbor, 4)
	p.box(gongX-4, gongY, 8, 80, theme.Black, 1) // what it is held by
	p.edged(theme.Steel, 3, 1.5, spiral(gongX, gongY, near, far, rad(90), 2.75)...)
	p.box(gongX-8, gongY+near-7, 16, 14, theme.Weight, 3)
}

// quartz draws a crystal and its signal. A flip-flop makes half of it and another half of that.
func (p pen) quartz() {
	const right, left, x, wide, tall, top, step, middle, thin = 90, 270, -30, 122, 28, -50, 42, 16, 3
	ring := append(dots{{-96, -46}}, arcAt(-80, 14, 16, left, right)...)
	p.outlined(append(ring, dots{{-64, -46}, {-75, -46}, {-75, 10}, {-85, 10}, {-85, -46}}...), theme.Steel, 4)
	for i, n := range []int{8, 4, 2} {
		y := top + step*float64(i)
		p.line(theme.Black, 4, signal(x, y, wide, tall, n)...)
		from := spot{x - middle, y + tall/2} // the signal goes from here to the next flip-flop too
		if i == 0 {
			from[0] = -64
		} else {
			p.box(x-middle-9, y+4, 18, tall-8, theme.Arbor, 3)
			from[0] += 9
		}
		p.line(theme.Black, thin, from, spot{x, y + tall/2})
		if i < 2 {
			p.arrow(spot{x - middle, y + tall/2 + 10*float64(i)}, spot{x - middle, y + step + 3}, theme.Black, thin, 9)
		}
	}
}

// signal goes high and low so many times over a width.
func signal(x, y, w, h float64, times int) (out dots) {
	each := w / float64(times)
	for i := range times {
		a := x + each*float64(i)
		out = append(out, dots{{a, y + h}, {a, y}, {a + each/2, y}, {a + each/2, y + h}}...)
	}
	return append(out, spot{x + w, y + h})
}

// merkhet draws what the words on its page tell: a level bar with a hole through its raised end, a
// plumb line that hangs from there and a wooden handle.
func (p pen) merkhet() {
	const top, barTall, endTall, left, right, handle, wide = -46, 12, 24, -62, 38, 34, 4
	const hole, line, bobTop = left + 9, top + barTall - endTall + 9, 36
	p.box(right, top-2, handle, barTall+4, theme.Weight, wide)
	p.outlined(dots{{left, top + barTall - endTall}, {left + 18, top + barTall - endTall}, {left + 18, top}, {right, top}, {right, top + barTall}, {left, top + barTall}}, theme.Brass, wide)
	p.line(theme.Black, 2, spot{hole, line}, spot{hole, bobTop})
	p.disc(hole, line, 3, theme.White, 2)
	p.outlined(dots{{hole - 7, bobTop}, {hole + 7, bobTop}, {hole + 7, bobTop + 12}, {hole, bobTop + 24}, {hole - 7, bobTop + 12}}, theme.Brass, 3)
}
