package paint

import (
	"cmp"
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// Moment draws one moment; says is what came of asking for its article (FR-042, FR-043).
func (p *Painter) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	const datePx, howPx, placeDown, toHow, toBar, readDown = 72, atlas.LabelPx, 62, 30, 26, 48
	s, g := p.head(h), p.g.Timeline.Moment
	at := g.Alone
	if of.Key != "" {
		at = g.Beside
		p.captioned(s, of)
	}
	y := at.TitleY
	howRoom := s.WidthOf(of.How, howPx, canvas.SerifItalic) + toHow
	px := s.Fitting(of.Date, at.Room-howRoom, canvas.SerifBold, datePx, atlas.LabelPx)
	end := s.Label(of.Date, image.Pt(at.X, y), at.Room-howRoom, px, canvas.SerifBold, canvas.Start)
	s.Label(of.How, image.Pt(end+toHow, y), howRoom, howPx, canvas.SerifItalic, canvas.Start)
	y += placeDown
	s.Shrunk(of.Place, image.Pt(at.X, y), at.Room, canvas.Sans, canvas.Start, atlas.LabelPx, atlas.AxisPx)
	if of.Read != "" {
		y += readDown
		s.Label(of.Read, image.Pt(at.X, y), at.Room, atlas.AxisPx, canvas.Sans, canvas.Start)
	}
	y += toBar
	if of.Over != "" {
		s.Barred(image.Rect(at.X, y, at.X+at.Room, y+atlas.HeadBar), of.Over)
		y += atlas.HeadBar
	}
	at.TitleY = y
	foot := s.told(of.Told, at)
	s.near(of.Near, image.Rect(at.X, foot, at.X+at.Room, at.Foot))
	s.stands(of)
	s.LeadOn(of.Also, g.Leads, FollowMoment)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// captioned draws the photograph of a moment's object over what it shows.
func (p *Painter) captioned(s *sheet, of application.MomentPage) {
	const inside, up, px = 14, 20, 36
	g := p.g.Timeline.Moment
	s.Card(g.Photo)
	box := image.Rect(g.Photo.Min.X, g.Photo.Min.Y, g.Photo.Max.X, g.Caption.Min.Y)
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Key, Held: true, Box: box.Inset(inside)})
	s.Fill(g.Caption, theme.Black)
	room := g.Caption.Dx() - inside
	size := s.Fitting(of.Caption, room, canvas.SansBold, px, atlas.LeastPx)
	if s.WidthOf(of.Caption, size, canvas.SansBold) > room {
		s.Cut = append(s.Cut, of.Caption)
	}
	s.Say(of.Caption, image.Pt((g.Caption.Min.X+g.Caption.Max.X)/2, g.Caption.Max.Y-up), size, canvas.SansBold, theme.White, canvas.Middle)
}

// The sizes of what a source tells: its date and its name over its words.
const (
	saidDatePx = atlas.FigurePx
	saidFromPx = atlas.AxisPx
)

// told draws the words of each source under its name, as large as all of them may be; it answers
// where they end.
func (s *sheet) told(of []application.SourcedWords, at atlas.Passage) int {
	px := at.Px
	for px > atlas.AxisPx && s.telling(of, at, px, false) > at.Foot {
		px--
	}
	end := s.telling(of, at, px, true)
	if end > at.Foot {
		s.Cut = append(s.Cut, of[0].Words)
	}
	return end
}

// telling draws them in a size or only measures how far down they go. On a page wide enough whose
// words they are stands beside them.
func (s *sheet) telling(of []application.SourcedWords, at atlas.Passage, px int, draw bool) (foot int) {
	const (
		dateDown, fromDown = 56, 40
		apart, toDate, gap = 14, 24, 12 // over a rule; from a date to whose it is; between lines, over their size
		under, toWords     = 12, 8      // what letters reach below their line
		wide, lead         = 2000, 440  // how wide such a page is; what stands beside the words has
	)
	y, words := at.TitleY, at.Column
	beside := at.Room >= wide
	if beside {
		words.X, words.Room = at.X+lead, at.Room-lead
	}
	for i, w := range of {
		if i > 0 {
			y += under + apart
			if draw {
				s.Fill(image.Rect(at.X, y, at.X+at.Room, y+2), theme.Rule)
			}
		}
		x, down := at.X, fromDown
		if beside {
			y = s.sideways(w, at.X, lead, y, words, px, draw)
			continue
		}
		if w.Date != "" {
			x, down = x+s.WidthOf(w.Date, saidDatePx, canvas.SansBold)+toDate, dateDown
		}
		y += down
		if draw {
			if w.Date != "" {
				s.Label(w.Date, image.Pt(at.X, y), at.Room, saidDatePx, canvas.SansBold, canvas.Start)
			}
			s.saidBy(w.From, image.Pt(x, y), at.X+at.Room-x)
		}
		lines := s.Broken(w.Words, at.Room, px, canvas.Sans)
		y += toWords
		for _, l := range lines {
			y += px + gap
			if draw {
				s.Label(l, image.Pt(at.X, y), at.Room, px, canvas.Sans, canvas.Start)
			}
		}
	}
	return y + under
}

// sideways draws the words of one source beside its date and its name; it answers the line that
// the lower of them ends on.
func (s *sheet) sideways(w application.SourcedWords, x, lead, y int, words atlas.Column, px int, draw bool) int {
	const first, gap, nameDown, air = 48, 12, 46, 24
	y += first
	left, end := y, y
	if w.Date != "" {
		if draw {
			s.Shrunk(w.Date, image.Pt(x, y), lead-air, canvas.SansBold, canvas.Start, saidDatePx, atlas.LeastPx)
		}
		left += nameDown
	}
	for i, l := range s.Broken(w.Words, words.Room, px, canvas.Sans) {
		end = y + i*(px+gap)
		if draw {
			s.Label(l, image.Pt(words.X, end), words.Room, px, canvas.Sans, canvas.Start)
		}
	}
	if draw {
		s.saidBy(w.From, image.Pt(x, left), lead-air)
	}
	return max(left, end)
}

// saidBy draws the longest name of a source that has room.
func (s *sheet) saidBy(names []string, at image.Point, room int) {
	i := slices.IndexFunc(names, func(n string) bool { return s.WidthOf(n, saidFromPx, canvas.Sans) <= room })
	if i < 0 {
		i = len(names) - 1
	}
	s.Label(names[i], at, room, saidFromPx, canvas.Sans, canvas.Start)
}

// near draws the moments about one in time where its own words leave room for them.
func (s *sheet) near(of []application.TimelineRow, r image.Rectangle) {
	const over, least, apart, twoAt = 40, 1000, 40, 2000 // how wide a cell must be; how wide two are
	g := s.g.Timeline
	across := 1
	if r.Dx() >= twoAt {
		across = 2
	}
	r.Min.Y += over
	down := (r.Max.Y - r.Min.Y - atlas.HeadBar) / g.Cell
	if r.Dx() < least || down < 1 {
		return
	}
	some := slices.Clone(of[:min(len(of), across*down)])
	slices.SortFunc(some, func(a, b application.TimelineRow) int { return cmp.Compare(a.At, b.At) })
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), "Before and after it")
	r.Min.Y += atlas.HeadBar
	r.Max.Y = r.Min.Y + down*g.Cell
	for i, column := range atlas.Grid(r, across, 1, apart) {
		for j, cell := range atlas.Grid(column, 1, down, 0) {
			if at := i*down + j; at < len(some) {
				s.momentCell(cell, some[at], g.First)
			}
		}
	}
}

// stands draws the line of time with the moment on it among the others.
func (s *sheet) stands(of application.MomentPage) {
	const reach, wide, round = 22, 4, 15
	g := s.g.Timeline.Moment
	x, w := s.g.Across()
	s.Label(of.Stands, image.Pt(x, g.StandsY), w, atlas.KeyPx, canvas.SansBold, canvas.Start)
	s.Label("One step is", image.Pt(x, g.Stands.StepY), g.Stands.Box.Min.X-x, atlas.LeastPx, canvas.Sans, canvas.Start)
	t, y := along(g.Stands, of.Spans), float64(g.Stands.Box.Min.Y+g.Stands.Box.Max.Y)/2
	s.paced(t, g.Stands)
	s.marked(t, of.Years, y, reach, wide)
	s.disced(t.at(of.Year), y, round)
}
