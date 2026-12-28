package paint

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// What the pages of the experiments ask for.
const (
	SeeExperiment = LaboratoryActs + iota // by the number of its page
	StepLess                              // by the knob
	StepMore
	HangOn     // a world by its number
	HalveTo    // so many halvings
	ShareArbor // 0 for one arbor, 1 for two
	ResetExperiment
	ChooseRod    // a material by its number
	ChooseSeries // a clock by its number
	SetNow
)

type labPoint = [2]float64

// labAt is a point so far from another at an angle in degrees clockwise from the top.
func labAt(from labPoint, far, degrees float64) labPoint {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return labPoint{from[0] + far*sin, from[1] - far*cos}
}

// labArc are points along a circle from one angle to another.
func labArc(about labPoint, r, from, to float64) (out []labPoint) {
	const parts = 60
	for i := range parts + 1 {
		out = append(out, labAt(about, r, from+(to-from)*float64(i)/parts))
	}
	return out
}

func (s *sheet) labLine(of []labPoint, width float64, col color.Color) {
	screens.Strokes(s.Canvas, col, width, of)
}

// labTip draws the point of an arrow at its end, coming from another place.
func (s *sheet) labTip(from, to labPoint, head float64, col color.Color) {
	sin, cos := math.Sincos(math.Atan2(to[1]-from[1], to[0]-from[0]))
	x, y := to[0]-head*cos, to[1]-head*sin
	s.Polygon([]labPoint{to, {x - head*sin/2, y + head*cos/2}, {x + head*sin/2, y - head*cos/2}}, col)
}

// labArrow draws an arrow from one place to another.
func (s *sheet) labArrow(from, to labPoint, width, head float64, col color.Color) {
	long := math.Hypot(to[0]-from[0], to[1]-from[1])
	part := (long - head) / long
	s.Line(from[0], from[1], from[0]+(to[0]-from[0])*part, from[1]+(to[1]-from[1])*part, width, col)
	s.labTip(from, to, head, col)
}

// labShape draws a filled shape with a line round it.
func (s *sheet) labShape(of []labPoint, fill color.Color, width float64) {
	s.Polygon(of, fill)
	s.Round(of, width)
}

// How large a number in its circle is.
const (
	labRound = 28
	labEdge  = 4
)

// labNumber draws the number of a thing in a circle.
func (s *sheet) labNumber(at labPoint, n int, r float64, fill color.Color, px int) {
	const drop = .36 // of the size, from the middle to the baseline
	s.Disc(at[0], at[1], r+labEdge/2, theme.Black)
	s.Disc(at[0], at[1], r-labEdge/2, fill)
	s.Say(strconv.Itoa(n), image.Pt(int(math.Round(at[0])), int(math.Round(at[1]+drop*float64(px)))), px, canvas.SansBold, theme.Black, canvas.Middle)
}

// setting draws a figure between the arrows that change it. In the place of an arrow that leads
// nowhere it says which limit the figure is at (FR-072).
func (s *sheet) setting(r image.Rectangle, of application.Setting) {
	const arrow, up, down = 96, 6, 28 // the two words about the middle
	s.Stepper(r, of.Stepper, atlas.Asks{Act: StepLess, At: int(of.Knob)}, atlas.Asks{Act: StepMore, At: int(of.Knob)})
	if of.Limit == "" {
		return
	}
	at, other := atlas.Ends(r, arrow)
	if of.Less {
		at = other
	}
	s.Card(at)
	words := strings.Fields(of.Limit)
	mid := image.Pt(at.Min.X+at.Dx()/2, at.Min.Y+at.Dy()/2)
	for i, y := range []int{mid.Y - up, mid.Y + down} {
		s.Label(words[i], image.Pt(mid.X, y), at.Dx()-labEdge-labEdge, atlas.LeastPx, canvas.SansBold, canvas.Middle)
	}
}

// labRows draws the figures of an experiment.
func (s *sheet) labRows(of []worded.Row, at layout.LabRows) {
	s.Rows(of, at.Column, at.TitleY, at.Step, at.Foot, at.Px)
}

// grounds draws the formulas, what their letters are and what is taken for granted.
func (s *sheet) grounds(of application.Grounds, at layout.LabGrounds) {
	const (
		headPx, under, more  = 36, 52, 14 // from a heading to its words; over a line's size
		px, step, apart, all = atlas.AxisPx, 43, 70, 9
		granted              = 46
	)
	head := func(words string, x, y, room int) {
		s.Label(words, image.Pt(x, y), room, headPx, canvas.SansBold, canvas.Start)
	}
	head("Formula", at.X, at.TitleY, at.Room)
	x, y := at.X, at.TitleY+under
	for _, f := range of.Formulas {
		if x > at.X && x+s.WidthOf(f, at.Px, canvas.Sans) > at.X+at.Room {
			x, y = at.X, y+at.Px+more
		}
		end := s.Label(f, image.Pt(x, y), at.X+at.Room-x, at.Px, canvas.Sans, canvas.Start)
		if at.Along {
			x = end + apart
		} else {
			y += at.Px + more
		}
	}
	if at.Along {
		y += at.Px + more
	}
	if of.Letters != "" {
		y = s.Para(of.Letters, image.Pt(at.X, y), at.Room, all, px, step) + more
		s.labFoot(of.Letters, y-more-step, at.Foot)
	}
	if of.Granted == "" {
		return
	}
	c, foot := at.Granted, s.g.End()
	if c.Room == 0 {
		c, foot = at.Column, at.Foot
		c.TitleY = y
	}
	head("Taken for granted", c.X, c.TitleY, c.Room)
	y = s.Para(of.Granted, image.Pt(c.X, c.TitleY+granted), c.Room, all, px, step)
	s.labFoot(of.Granted, y-step, foot)
}

// labFoot tells of words whose last line is under the foot of their place.
func (s *sheet) labFoot(words string, last, foot int) {
	const under = 10 // that letters reach
	if last+under > foot {
		s.Cut = append(s.Cut, words)
	}
}

// beside draws the buttons to the experiments before one and after it with Reset between them.
func (s *sheet) beside(v application.LaboratoryView) {
	const px, tip, long, half, line = atlas.LongPx, 26, 34, 22, 2
	before, after := v.Beside()
	at := s.g.Laboratory.Buttons
	s.Choice(at[1], "Reset", false, ResetExperiment, 0)
	for _, b := range []struct {
		r   image.Rectangle
		to  application.LaboratoryView
		x   int // of the arrow's tip
		way int
	}{{at[0], before, at[0].Min.X + tip, 1}, {at[2], after, at[2].Max.X - tip, -1}} {
		s.Card(b.r)
		mid := b.r.Min.Y + b.r.Dy()/2
		s.Shrunk(b.to.Name(), image.Pt(b.r.Min.X+b.r.Dx()/2, mid+screens.LabelDrop(px)), b.r.Dx()-2*(tip+long+tip), canvas.SansBold, canvas.Middle, px, atlas.AxisPx)
		x, y, back := float64(b.x), float64(mid), float64(b.x+b.way*long)
		s.labShape([]labPoint{{x, y}, {back, y - half}, {back, y + half}}, theme.Black, line)
		s.Spot(b.r, SeeExperiment, int(b.to))
	}
}
