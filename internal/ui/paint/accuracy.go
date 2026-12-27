package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// Accuracy draws what each clock gains or loses in a day on a scale of powers of ten with NIST's
// own words beside it; the one told of is outlined (FR-063, FR-064).
func (p *Painter) Accuracy(h worded.Head, of application.AccuracyPage) atlas.Drawn {
	const line, px, most = 42, atlas.AxisPx, 3
	s, g := p.head(h), p.g.Principles.Accuracy
	s.scaled(of.Scale)
	for i, c := range of.Clocks {
		s.clockRow(g.Rows[i], c, of.Scale)
	}
	y := g.Told.TitleY
	s.Label(of.Name, image.Pt(g.Told.X, y), g.Told.Room, px, canvas.SansBold, canvas.Start)
	s.Para(of.Words, image.Pt(g.Told.X, y+line), g.Told.Room, most, px, line)
	for i, n := range of.Notes {
		s.Label(n, image.Pt(g.Notes.X, g.Notes.TitleY+line*i), g.Notes.Room, px, canvas.Sans, canvas.Start)
	}
	s.Pressed(s.Between(2), atlas.Button{Label: "Accurate and stable", Act: SeeStable}, atlas.Button{Label: "Longitude", Act: SeeLongitude})
	return s.Finish(h)
}

// powerAt is how far across the chart a power of ten stands.
func (s *sheet) powerAt(e float64, scale []application.PowerOfTen) float64 {
	bar, low, high := s.g.Principles.Bar, float64(scale[0].Of), float64(scale[len(scale)-1].Of)
	return float64(bar.X) + (e-low)/(high-low)*float64(bar.Room)
}

// scaled draws the heading and the scale, whose words stand in two rows.
func (s *sheet) scaled(scale []application.PowerOfTen) {
	const (
		headPx, underPx, under = atlas.SmallPx, 36, 46
		over, wide, even, two  = 10, 2, 52, 2
		odd                    = 18
	)
	g := s.g.Principles.Accuracy
	at := image.Pt(g.Names.X, g.Names.TitleY)
	head, more := "What each gains or loses in a day", "in parts of a second"
	x, w := s.g.Across()
	if s.g.Wide() {
		s.Label(head+", "+more, at, w, headPx, canvas.SansBold, canvas.Start)
		s.Label("NIST's own words", image.Pt(g.Words.X, g.Rows[0].Min.Y-odd), x+w-g.Words.X, atlas.AxisPx, canvas.SansBold, canvas.Start)
	} else {
		s.Label(head, at, w, headPx, canvas.SansBold, canvas.Start)
		s.Label(more, at.Add(image.Pt(0, under)), w, underPx, canvas.Sans, canvas.Start)
	}
	top, foot := float64(g.Rows[0].Min.Y), float64(g.Rows[len(g.Rows)-1].Max.Y)
	for _, e := range scale {
		x := s.powerAt(float64(e.Of), scale)
		if e.Words == "" {
			s.Line(x, top, x, foot, wide, theme.Rule)
			continue
		}
		s.Line(x, top-over, x, foot, wide, theme.Black)
		up := even
		if e.Of%two != 0 {
			up = odd
		}
		s.Say(e.Words, image.Pt(int(x), int(top)-up), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
	}
}

// clockRow draws a clock: its name, the bar of its error with the same in words; NIST's own
// words. One with no number has its words alone.
func (s *sheet) clockRow(r image.Rectangle, c application.AccuracyClock, scale []application.PowerOfTen) {
	const (
		half, drop, inside, least, after = 2, 12, 8, 10, 12
		barEdge                          = 4
		namePx, wordsPx, saysPx          = atlas.AxisPx, atlas.AppNamePx, atlas.LeastPx
		nameDown, wordsDown, tallInside  = 32, 64, 18
		reach, edge, in                  = 14, 6, 2
	)
	g := s.g.Principles.Accuracy
	mid := r.Min.Y + r.Dy()/half
	nameY, wordsY, room, within := mid+drop, mid+drop-1, g.Words.Room, inside
	if !s.g.Wide() {
		nameY, wordsY, within = r.Min.Y+nameDown, r.Min.Y+wordsDown, tallInside
	}
	if c.On {
		s.Outline(image.Rect(r.Min.X-reach, r.Min.Y+in, r.Max.X+reach, r.Max.Y), edge, theme.Black)
	}
	if c.Error > 0 {
		end := int(s.powerAt(math.Log10(c.Error), scale))
		s.Panel(image.Rect(g.Bar.X, r.Min.Y+within, max(end, g.Bar.X+least), r.Max.Y-within), 0, barEdge, theme.Error, theme.Black)
		s.Haloed(c.Says, image.Pt(end+after, mid+drop), saysPx, canvas.SansBold, canvas.Start)
	}
	s.Shrunk(c.Name, image.Pt(g.Names.X, nameY), g.Names.Room, canvas.SansBold, canvas.Start, namePx, atlas.LeastPx)
	s.Shrunk(c.Quote, image.Pt(g.Words.X, wordsY), room, canvas.Sans, canvas.Start, wordsPx, atlas.LeastPx)
	if !c.On {
		s.Fill(image.Rect(r.Min.X, r.Max.Y, r.Max.X, r.Max.Y+2), theme.Rule)
	}
}
