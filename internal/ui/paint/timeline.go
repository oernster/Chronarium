package paint

import (
	"image"
	"image/color"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// What a tap on these pages asks for. The comment says what a Spot's At is.
const (
	SeeMoment    = TimelineActs + iota // the moment's place among all of them
	ChooseLine                         // the line's place
	LayOut                             // byPlace or byEvent
	FollowMoment                       // the way's place on the page
)

// What the lines of time stand for.
const (
	byPlace = iota
	ByEvent
)

// Timeline draws every moment or those of the line chosen, a page of them at a time, under the
// lines of time (FR-040, FR-041).
func (p *Painter) Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn {
	const (
		discX, discUp, round = 14, 10, 12
		toWords, down, toEnd = 36, 42, 22
	)
	s, g := p.head(h), p.g.Timeline
	n, y := g.Names, g.Names.TitleY
	s.Label("One step is", image.Pt(n.X, y), n.Room, atlas.LeastPx, canvas.Sans, canvas.Start)
	s.disced(float64(n.X+discX), float64(y+down-discUp), round)
	s.Label("listed", image.Pt(n.X+toWords, y+down), n.Room/2, atlas.LeastPx, canvas.Sans, canvas.Start)
	s.Label("moments", image.Pt(n.X+n.Room-toEnd, y+down), n.Room/2, atlas.LeastPx, canvas.Sans, canvas.End)
	at := atlas.PlaceIn(len(of.Rows), len(g.Cells), page, of.Chosen)
	at.Onward = "Later"
	s.lines(of, at)
	for i, row := range of.Rows[at.From:at.To] {
		s.momentCell(g.Cells[i], row, g.First)
		if i%g.Down < g.Down-1 {
			s.Fill(image.Rect(g.Cells[i].Min.X, g.Cells[i].Max.Y, g.Cells[i].Max.X, g.Cells[i].Max.Y+2), theme.Rule)
		}
	}
	s.Turning(at, atlas.Button{Label: "By place", Act: LayOut, At: byPlace, On: !of.ByEvent}, atlas.Button{Label: "By event", Act: LayOut, At: ByEvent, On: of.ByEvent})
	return s.Finish(h)
}

// lines draws the lines of time, each with its name and how many moments it has; a disc marks
// those listed on the page.
func (s *sheet) lines(of application.TimelinePage, listed atlas.Place) {
	const (
		rule, half, reach, wide, round = 2, 2, 22, 7, 13
		toEnd, px, countRoom, down     = 22, atlas.AxisPx, 76, 12
	)
	g := s.g.Timeline
	t := along(g.Line, of.Spans)
	s.paced(t, g.Line)
	for i, l := range of.Lines {
		r := g.Rows[i]
		mid := r.Min.Y + r.Dy()/half
		ink := theme.Black
		s.Fill(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+rule), theme.Black)
		if l.On { // white on black, as every choice that is on
			s.Fill(image.Rect(r.Min.X, r.Min.Y, r.Min.X+g.Names.Room-toEnd/half, r.Max.Y), theme.Black)
			ink = theme.White
		}
		s.lineName(l.Name, r.Min.X, mid, g.Names.Room-countRoom, ink)
		s.Say(strconv.Itoa(len(l.Years)), image.Pt(r.Min.X+g.Names.Room-toEnd, mid+down), px, canvas.Sans, ink, canvas.End)
		s.marked(t, l.Years, float64(mid), reach, wide)
		s.Spot(r, ChooseLine, i)
	}
	last := g.Rows[len(g.Rows)-1]
	s.Fill(image.Rect(last.Min.X, last.Max.Y, last.Max.X, last.Max.Y+rule), theme.Black)
	for _, row := range of.Rows[listed.From:listed.To] {
		r := g.Rows[row.Line]
		s.disced(t.at(row.Year), float64(r.Min.Y+r.Dy()/half), round)
	}
}

// lineName is the name of a line of time about the height mid, in two rows where one has no room.
func (s *sheet) lineName(name string, x, mid, room int, ink color.Color) {
	const px, least, two, step, most, wider = atlas.AxisPx, atlas.LeastPx, atlas.AppNamePx, 34, 2, 16
	if size := s.Fitting(name, room, canvas.SansBold, px, least); s.WidthOf(name, size, canvas.SansBold) <= room {
		s.Say(name, image.Pt(x, mid+screens.LabelDrop(size)), size, canvas.SansBold, ink, canvas.Start)
		return
	}
	rows := s.Broken(name, room+wider, two, canvas.SansBold)
	if len(rows) > most {
		s.Cut = append(s.Cut, name)
	}
	for i, row := range rows {
		s.Say(row, image.Pt(x, mid+screens.LabelDrop(two)+(i+i+1-len(rows))*step/2), two, canvas.SansBold, ink, canvas.Start)
	}
}

// momentCell draws a moment of a list: its date over the sort of event (FR-044), what happened
// over where; first is how wide its date is, a longer one moving what is beside it along. A name
// with no room in bold is in plain letters and may start nearer to its date.
func (s *sheet) momentCell(r image.Rectangle, of application.TimelineRow, first int) {
	const (
		upper, lower, all = 42, 80, 100 // how far down each baseline is, in hundredths
		air, sortPx       = 16, atlas.AxisPx
	)
	top, foot := r.Min.Y+r.Dy()*upper/all, r.Min.Y+r.Dy()*lower/all
	hand, date := canvas.SansBold, s.WidthOf(of.Date, atlas.LeastPx, canvas.Sans)+air
	first = max(first, date)
	if s.WidthOf(of.Label, atlas.LeastPx, hand) > r.Dx()-first {
		hand = canvas.Sans
		first = max(date, min(first, r.Dx()-s.WidthOf(of.Label, atlas.LeastPx, hand)))
	}
	x, room := r.Min.X+first, r.Dx()-first
	s.Shrunk(of.Date, image.Pt(r.Min.X, top), first-air, canvas.Sans, canvas.Start, atlas.KeyPx, atlas.LeastPx)
	s.Label(of.How, image.Pt(r.Min.X, foot), first-air, sortPx, canvas.SerifItalic, canvas.Start)
	s.Shrunk(of.Label, image.Pt(x, top), room, hand, canvas.Start, atlas.LabelPx, atlas.LeastPx)
	s.Shrunk(of.Place, image.Pt(x, foot), room, canvas.Sans, canvas.Start, atlas.AxisPx, atlas.LeastPx)
	s.Spot(r, SeeMoment, of.At)
}
