package paint

import (
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// Relativity draws the page of that experiment (FR-081).
func (p *Painter) Relativity(h worded.Head, of application.RelativityPage) atlas.Drawn {
	const under, step, words, wordsStep, all, overButtons = 47, 45, 46, 42, 4, 12
	s, at := p.head(h), p.g.Laboratory.Relativity
	for i, half := range []application.RelativityHalf{of.Higher, of.Faster} {
		to := at.Halves[i]
		s.Barred(to.Bar, half.Title)
		s.Card(to.Drawing)
		s.setting(to.Setting, half.Setting)
		s.labRows(half.Rows, to.Rows)
		s.grounds(half.Grounds, to.Grounds)
		s.chart(half.Chart, to.Chart, []labLook{{width: 7, col: theme.Black}})
	}
	s.mountain(of.Higher.Shown, at.Halves[0])
	s.goingBy(of.Faster.Shown, at.Halves[1])
	s.Para(of.Units, image.Pt(at.Units.X, at.Units.TitleY), at.Units.Room, 1, atlas.AxisPx, wordsStep)
	head := func(words string, c atlas.Column) {
		s.Label(words, image.Pt(c.X, c.TitleY), c.Room, atlas.AsidePx, canvas.SansBold, canvas.Start)
	}
	head(of.Neither, at.Orbit)
	y := s.Para(of.Orbit, image.Pt(at.Orbit.X, at.Orbit.TitleY+under), at.Orbit.Room, all, atlas.AsidePx, step)
	s.labFoot(of.Orbit, y-step, at.Granted.TitleY-atlas.AsidePx)
	head("Taken for granted", at.Granted)
	y = s.Para(of.Granted, image.Pt(at.Granted.X, at.Granted.TitleY+words), at.Granted.Room, all, atlas.AxisPx, wordsStep)
	s.labFoot(of.Granted, y-wordsStep, s.g.Laboratory.Buttons[0].Min.Y-overButtons)
	s.beside(application.Relativity)
	return s.Finish(h)
}

// Two clocks of the page: the one that stays is white, the other in the colour of what is chosen.
const (
	faceWide = 50
	faceTall = 58
)

func (s *sheet) faceRound() float64 {
	if s.g.Wide() {
		return faceWide
	}
	return faceTall
}

// clockFace draws a clock as a disc with its hours and two hands.
func (s *sheet) clockFace(at labPoint, r float64, fill color.Color) {
	const edge, mark, thin, thick, ticks, turn, from, to = 5, 4, 5, 7, 12, 360, .8, .92
	s.Disc(at[0], at[1], r+edge/2, theme.Black)
	s.Disc(at[0], at[1], r-edge/2, fill)
	for i := range ticks {
		a := float64(turn * i / ticks)
		s.labLine([]labPoint{labAt(at, r*from, a), labAt(at, r*to, a)}, mark, theme.Black)
	}
	s.Line(at[0], at[1], at[0]-r*.42, at[1]-r*.26, thick, theme.Black)
	s.Line(at[0], at[1], at[0]+r*.3, at[1]-r*.58, thin, theme.Black)
}

// hill draws a mountain that stands on the sea between two places, flat at its top.
func (s *sheet) hill(left, right, sea, top, peak, half float64) {
	s.labShape([]labPoint{{left, sea}, {top - half, peak}, {top + half, peak}, {right, sea}}, theme.Hill, 5)
}

// mountain draws a clock at the foot of one and another at its top.
func (s *sheet) mountain(high string, at layout.RelativityHalf) {
	const (
		water, inside, edge, flat    = 56, 4, 20, 40
		from, top                    = .4, .64 // of the drawing's width
		peakWide, peakTall           = 140, 156
		footWide, footTall           = 126, 170
		arrowWide, arrowTall         = 36, 60
		thick, head, gap, back       = 7, 26, 30, 2
		name, over, shore, rulerRoom = 18, 18, 5, 190
	)
	d, r := at.Drawing, s.faceRound()
	x, w := float64(d.Min.X), float64(d.Dx())
	peak, foot, aside := float64(d.Min.Y+peakTall), x+footTall, x+arrowTall
	if s.g.Wide() {
		peak, foot, aside = float64(d.Min.Y+peakWide), x+footWide, x+arrowWide
	}
	sea := float64(d.Max.Y - water)
	s.Fill(image.Rect(d.Min.X+inside, int(sea), d.Max.X-inside, d.Max.Y-inside), theme.Sea)
	s.hill(x+w*from, x+w-edge, sea, x+w*top, peak, flat)
	s.Line(x+shore, sea, x+w-shore, sea, shore, theme.Black)
	s.clockFace(labPoint{foot, sea - r}, r, theme.White)
	s.clockFace(labPoint{x + w*top, peak - r}, r, theme.Chosen)
	s.labArrow(labPoint{aside, sea - gap}, labPoint{aside, peak}, thick, head, theme.Marked)
	s.labArrow(labPoint{aside, peak + gap}, labPoint{aside, sea - back}, thick, head, theme.Marked)
	s.Label(high, image.Pt(d.Min.X+name, int(peak)-over), rulerRoom, atlas.SmallPx, canvas.SansBold, canvas.Start)
}

// goingBy draws a clock that stays and one that goes by.
func (s *sheet) goingBy(fast string, at layout.RelativityHalf) {
	const (
		line, middle, aside, drop      = 3, 8, 80, 14
		upWide, upTall, name           = 80, 96, 20
		downWide, downTall             = 80, 106
		at44                           = .44 // of the drawing's width
		apart, far, near, longer, wake = 26, 90, 16, 30, 5
		thick, head, gap, edge         = 9, 30, 14, 30
		saysWide, saysTall, saysRoom   = 2, 22, 290
	)
	d, r := at.Drawing, s.faceRound()
	mid := float64(d.Min.Y+d.Max.Y) / 2
	up, down, says := mid-upTall, mid+downTall, int(mid)-saysTall
	if s.g.Wide() {
		up, down, says = mid-upWide, mid+downWide, int(mid)-saysWide
	}
	s.Line(float64(d.Min.X), mid+middle, float64(d.Max.X), mid+middle, line, theme.Grid)
	x := float64(d.Min.X + aside)
	s.clockFace(labPoint{x, down}, r, theme.White)
	s.Label("stays", image.Pt(int(x+r)+name, int(down)+drop), d.Dx()/2, atlas.AsidePx, canvas.Sans, canvas.Start)
	x = float64(d.Min.X) + at44*float64(d.Dx())
	s.clockFace(labPoint{x, up}, r, theme.Chosen)
	for i, long := range []float64{longer, 0, longer} {
		y := up + float64(i-1)*apart
		s.Line(x-r-far+long-longer, y, x-r-near, y, wake, theme.Black)
	}
	s.labArrow(labPoint{x + r + gap, up}, labPoint{float64(d.Max.X - edge), up}, thick, head, theme.Marked)
	right := d.Max.X - name
	s.Shrunk(fast, image.Pt(right, says), saysRoom, canvas.SansBold, canvas.End, atlas.AsidePx, atlas.LeastPx)
}
