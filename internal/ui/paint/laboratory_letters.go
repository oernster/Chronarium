package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/canvas"
)

// thickened is a line with points no more than some pixels apart.
func thickened(line []labPoint, every float64) (out []labPoint) {
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		n := int(math.Hypot(b[0]-a[0], b[1]-a[1])/every) + 1
		for k := range n {
			part := float64(k) / float64(n)
			out = append(out, labPoint{a[0] + (b[0]-a[0])*part, a[1] + (b[1]-a[1])*part})
		}
	}
	return append(out, line[len(line)-1])
}

// lettered is a place words may go.
type lettered struct {
	at     image.Point
	anchor canvas.Anchor
}

// about are the places for words at a point, the best first.
func about(p labPoint) (out []lettered) {
	x, y := int(p[0]), int(p[1])
	for _, c := range []struct {
		dx, dy int
		a      canvas.Anchor
	}{
		{0, 64, canvas.Middle}, {28, 48, canvas.Start}, {-28, -20, canvas.End}, {0, -32, canvas.Middle}, {30, 12, canvas.Start}, {-30, 12, canvas.End},
		{28, -20, canvas.Start}, {-28, 48, canvas.End}, {84, 0, canvas.Start}, {30, 90, canvas.Start}, {-30, -70, canvas.End}, {30, -70, canvas.Start}, {-30, 90, canvas.End},
	} {
		out = append(out, lettered{image.Pt(x+c.dx, y+c.dy), c.a})
	}
	return out
}

// beside are the places for the name of a line, from its far end back: under it anywhere before
// over it.
func beside(line []labPoint, box image.Rectangle) (out []lettered) {
	const first, by, last = 86, 6, 14 // hundredths of the way across
	const all = 100
	for _, l := range []lettered{{image.Pt(0, 46), canvas.Middle}, {image.Pt(0, 62), canvas.Middle}, {image.Pt(-20, -14), canvas.End}, {image.Pt(0, -30), canvas.Middle}} {
		for part := first; part >= last; part -= by {
			x := float64(box.Min.X + box.Dx()*part/all)
			for _, p := range line {
				if p[0] >= x {
					out = append(out, lettered{image.Pt(int(x), int(p[1])).Add(l.at), l.anchor})
					break
				}
			}
		}
	}
	return out
}

// capHeight is that of capitals by the size of the letters.
const capHeight = .78

// lettersBox is what words take up in a place.
func (s *sheet) lettersBox(words string, px int, l lettered) image.Rectangle {
	const under, air = .22, 4
	x, w := l.at.X, s.WidthOf(words, px, canvas.SansBold)
	switch l.anchor {
	case canvas.Middle:
		x -= w / 2
	case canvas.End:
		x -= w
	}
	return image.Rect(x-air, l.at.Y-int(capHeight*float64(px))-air, x+w+air, l.at.Y+int(under*float64(px))+air)
}

// free says that words in a place are inside the chart and clear of the other words.
func (s *sheet) free(c *charted, words string, px int, l lettered) bool {
	const inside = 6
	r := s.lettersBox(words, px, l)
	return r.In(c.box.Inset(inside)) && !c.meets(r)
}

// lettered writes words in a place, which no others may then take.
func (s *sheet) lettered(c *charted, words string, px int, l lettered) {
	s.Haloed(words, l.at, px, canvas.SansBold, l.anchor)
	c.taken = append(c.taken, s.lettersBox(words, px, l))
}

// labName writes words in the first place where they are free and over no line; where every
// place is over one, in the place that is over the least. Further places are for when none of
// those before them is free.
func (s *sheet) labName(c *charted, words string, px int, places ...[]lettered) {
	const enough = 0
	for _, near := range places {
		best, least := -1, math.MaxInt
		for i, l := range near {
			if !s.free(c, words, px, l) {
				continue
			}
			if over := c.under(s.lettersBox(words, px, l)); over < least {
				best, least = i, over
				if over == enough {
					break
				}
			}
		}
		if best >= 0 {
			s.lettered(c, words, px, near[best])
			return
		}
	}
	s.Cut = append(s.Cut, words)
}

// around are places further from a point, ring by ring.
func around(p labPoint) (out []lettered) {
	const first, by, rings, turn, step = 120, 40, 7, 360, 30
	for far := first; far < first+by*rings; far += by {
		for a := 0; a < turn; a += step {
			at := labAt(p, float64(far), float64(a))
			out = append(out, lettered{image.Pt(int(at[0]), int(at[1])), canvas.Middle})
		}
	}
	return out
}

func (c charted) meets(r image.Rectangle) bool {
	for _, t := range c.taken {
		if r.Overlaps(t) {
			return true
		}
	}
	return false
}

// under is how much of the curves is in a place, with half the width of a line round it.
func (c charted) under(r image.Rectangle) (n int) {
	const half = 5
	r = r.Inset(-half)
	for _, line := range c.curves {
		for _, p := range line {
			if image.Pt(int(p[0]), int(p[1])).In(r) {
				n++
			}
		}
	}
	return n
}
