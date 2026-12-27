package paint

import (
	"image"
	"image/color"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// Sky draws the page of the time by the sun and by the stars (FR-082).
func (p *Painter) Sky(h worded.Head, of application.SkyPage) atlas.Drawn {
	const (
		clockPx, clockUp, nameUp, whatUp = 52, 128, 76, 30
		inside, width                    = 30, 7
	)
	s, at := p.head(h), p.g.Laboratory.Sky
	s.Card(at.Drawing)
	room := at.Drawing.Dx()/len(of.Dials) - inside
	for i, d := range of.Dials {
		mid, foot := at.Dials[i], at.Drawing.Max.Y
		of24 := hand{hours: d.Hours, col: theme.DialHands[i]}
		if i > 0 {
			of24.beside = &of.Dials[0].Hours // the mean sun, to see how far it is off
		}
		s.dial(labPoint{float64(mid.X), float64(mid.Y)}, float64(at.Round), of24)
		s.Label(d.Clock, image.Pt(mid.X, foot-clockUp), room, clockPx, canvas.SansBold, canvas.Middle)
		s.Label(d.Name, image.Pt(mid.X, foot-nameUp), room, atlas.KeyPx, canvas.SansBold, canvas.Middle)
		s.Shrunk(d.What, image.Pt(mid.X, foot-whatUp), room, canvas.Sans, canvas.Middle, atlas.AppNamePx, atlas.LeastPx)
	}
	for i, set := range []application.Setting{of.Day, of.Month, of.Year, of.Hour, of.Minute, of.East} {
		s.setting(at.Settings[i], set)
	}
	s.labRows(of.Rows, at.Rows)
	s.grounds(of.Grounds, at.Grounds)
	s.chart(of.Chart, at.Chart, []labLook{{width: width, col: theme.Black}})
	s.beside(application.Sky)
	return s.Finish(h)
}

// hand is that of a dial: the hour it is at and its colour. Beside is the hour of another, drawn
// dashed; nil for none.
type hand struct {
	hours  float64
	col    color.Color
	beside *float64
}

// dial draws a clock of 24 hours with midday at its top.
func (s *sheet) dial(at labPoint, r float64, of hand) {
	const (
		edge, hours, quarter, turn = 5, 24, 6, 360
		noon, short, long          = 12, .92, .84
		thin, thick, figures, drop = 3, 5, .66, 12
		thickHand, head, pin       = 11, 26, 9
		alone, among               = .54, .5
		ghost, on, off             = 4, 10, 8
		least                      = 100 // the smallest dial with its hours written
	)
	angle := func(h float64) float64 { return (h - noon) * turn / hours }
	s.Disc(at[0], at[1], r+edge/2, theme.Black)
	s.Disc(at[0], at[1], r-edge/2, theme.White)
	for h := range hours {
		a, from, width := angle(float64(h)), short, float64(thin)
		if h%quarter == 0 {
			from, width = long, thick
		}
		s.labLine([]labPoint{labAt(at, r*from, a), labAt(at, r, a)}, width, theme.Black)
		if h%quarter == 0 && r >= least {
			p := labAt(at, r*figures, a)
			s.Say(strconv.Itoa(h), image.Pt(int(p[0]), int(p[1])+drop), atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
	reach := alone
	if of.beside != nil {
		reach = among
		s.Dashed([]labPoint{at, labAt(at, r*among, angle(*of.beside))}, ghost, atlas.Dashes{On: on, Off: off}, theme.Black)
	}
	s.labArrow(at, labAt(at, r*reach, angle(of.hours)), thickHand, head, of.col)
	s.Disc(at[0], at[1], pin, theme.Black)
}
