package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// TimeScales draws the page of one instant on four scales (FR-085).
func (p *Painter) TimeScales(h worded.Head, of application.TimeScalesPage) atlas.Drawn {
	const width, words = 7, 4
	s, at := p.head(h), p.g.Laboratory.TimeScales
	s.scaleTable(of, at)
	for i, set := range of.Sets {
		s.setting(at.Sets[i], set)
	}
	leap := int(application.InstantLeap)
	s.Stepper(at.Leap, of.Leap, atlas.Asks{Act: StepLess, At: leap}, atlas.Asks{Act: StepMore, At: leap})
	s.Choice(at.Now, "Now", false, SetNow, 0)
	s.labRows(of.Rows, at.Rows)
	c := at.Words
	s.labFoot(of.Words, s.Para(of.Words, image.Pt(c.X, c.TitleY), c.Room, words, at.WordsPx, at.WordsStep)-at.WordsStep, at.WordsFoot)
	s.grounds(of.Grounds, at.Grounds)
	s.chart(of.Chart, at.Chart, []labLook{{width: width, col: theme.Path}})
	s.beside(application.TimeScales)
	return s.Finish(h)
}

// scaleTable draws three seconds, one after the other, on every scale; the one in the middle is
// that which is set.
func (s *sheet) scaleTable(of application.TimeScalesPage, at layout.TimeScalesPlaces) {
	const line, aside, inside, chosen = 3, 22, 6, 1
	r := at.Table
	each, tall := (r.Dx()-at.NameWide)/len(of.Heads), r.Dy()/(len(of.Table)+1)
	left := func(i int) int { return r.Min.X + at.NameWide + each*i }
	s.Card(r)
	s.Fill(image.Rect(left(chosen), r.Min.Y, left(chosen+1), r.Max.Y), theme.Chosen)
	s.Panel(r, 0, labEdge, nil, theme.Black)
	base := func(row int) int { return r.Min.Y + tall*row + tall/2 + screens.LabelDrop(at.ClockPx) }
	for i, head := range of.Heads {
		s.Label(head, image.Pt(left(i)+each/2, base(0)), each-inside, atlas.AsidePx, canvas.SansBold, canvas.Middle)
		s.Fill(image.Rect(left(i), r.Min.Y, left(i)+line, r.Max.Y), theme.Black)
	}
	for k, row := range of.Table {
		s.Fill(image.Rect(r.Min.X, r.Min.Y+tall*(k+1), r.Max.X, r.Min.Y+tall*(k+1)+line), theme.Black)
		s.Label(row.Name, image.Pt(r.Min.X+aside, base(k+1)), at.NameWide-aside, atlas.SmallPx, canvas.SansBold, canvas.Start)
		for i, shows := range row.Clocks {
			st := canvas.Sans
			if i == chosen {
				st = canvas.SansBold
			}
			s.Shrunk(shows, image.Pt(left(i)+each/2, base(k+1)), each-inside-inside, st, canvas.Middle, at.ClockPx, atlas.AxisPx)
		}
	}
}

// scalesSmall draws the last leap second as two scales show it.
func (s *sheet) scalesSmall(r image.Rectangle, of []application.ScaleRow) {
	const clocks, name, tall, inside, middle = 2, 100, 76, 10, 1
	each := r.Dy() / clocks
	for i, row := range of {
		y := r.Min.Y + each*i + each/2
		box := image.Rect(r.Min.X+name, y-tall/2, r.Max.X, y+tall/2)
		s.Card(box)
		if i == 0 {
			s.Panel(box, 0, labEdge, theme.Chosen, theme.Black)
		}
		base := y + screens.LabelDrop(atlas.SmallPx)
		s.Label(row.Name, image.Pt(r.Min.X, base), name, atlas.SmallPx, canvas.SansBold, canvas.Start)
		s.Shrunk(row.Clocks[middle], image.Pt(box.Min.X+box.Dx()/2, base), box.Dx()-inside, canvas.SansBold, canvas.Middle, atlas.LabelPx, atlas.AxisPx)
	}
}
