package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
)

// noObjectOfIt stands under the photograph of a kind that no object is held of (FR-022).
const noObjectOfIt = "not one of the museum objects"

// Kind draws one kind of clock (FR-021). says is what came of asking for its article, empty for
// nothing.
func (p *Painter) Kind(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	const (
		toldPx, toldLeast = atlas.SmallPx, atlas.AxisPx
		factsDown         = 12 // from the facts to the words
	)
	s, at := p.head(h), p.g.Collection.Kind
	foot := s.Over(of.Also, at.Leads)
	at.Photo.Max.Y = min(at.Photo.Max.Y, foot)
	p.kindShown(s, at.Photo, of)

	least := 0
	if len(of.Others) > 0 {
		least = at.Least
	}
	beside := atlas.Flow{Beside: at.Facts, Foot: foot - least}
	beside.Beside.TitleY = s.facts(of.Facts) + factsDown
	if !s.g.Wide() {
		beside.Foot = at.Photo.Max.Y
	}
	tell := func(words []string, f atlas.Flow, must int) (rest []string, end int) {
		n := len(words)
		for n > must && s.FlowEnd(said(words[:n]), f, toldPx) > f.Foot {
			n--
		}
		if n == 0 {
			return words, f.Beside.TitleY
		}
		return words[n:], s.Flowed(said(words[:n]), f, toldPx, toldLeast)
	}
	rest, end := tell(of.Words, beside, 1)
	under := image.Rect(at.Facts.X, end, at.Facts.X+at.Facts.Room, foot)
	if !s.g.Wide() {
		under = image.Rect(at.Under.X, max(end, at.Photo.Max.Y), at.Under.X+at.Under.Room, foot)
		if len(rest) > 0 {
			if left, last := tell(rest, atlas.Flow{Beside: at.Under, Foot: foot - least}, 0); len(left) < len(rest) {
				under.Min.Y = last
			}
		}
	}
	if len(of.Others) > 0 {
		p.kindOthers(s, under, of)
	}

	s.LeadOn(of.Also, at.Leads, CollectionWay)
	s.Footed(listOf(of.All, application.OfAKind), of.Reads, says)
	return s.toList(h)
}

// said is some sentences as one paragraph.
func said(words []string) []atlas.Said { return []atlas.Said{{Words: strings.Join(words, " ")}} }

// facts draws what is told of a kind in a few words, a thin line under each. It answers the line
// where the next would stand.
func (s *sheet) facts(of []application.Fact) int {
	const px, wrapped, rule = atlas.LabelPx, 50, 18
	at := s.g.Collection.Kind
	y := at.Facts.TitleY
	for _, f := range of {
		s.Label(f.Label, image.Pt(at.Facts.X, y), at.Label, px, canvas.SansBold, canvas.Start)
		room := at.Facts.Room - at.Label
		for i, l := range s.Broken(f.Value, room, px, canvas.Sans) {
			if i > 0 {
				y += wrapped
			}
			s.Label(l, image.Pt(at.Facts.X+at.Label, y), room, px, canvas.Sans, canvas.Start)
		}
		s.Ruled(at.Facts.X, at.Facts.X+at.Facts.Room, y+rule)
		y += at.Step
	}
	return y
}

// kindShown draws the object that stands for a kind over its name, its maker and its date, then
// what the foot has no room to credit; a tap on it opens it. Of a kind with no object it is the
// photograph of the kind itself, else a drawing; neither opens anything.
func (p *Painter) kindShown(s *sheet, r image.Rectangle, page application.KindPage) {
	const (
		inside, aside          = 14, 12
		largest, least         = 32, atlas.LeastPx
		namesMost              = 2
		nameStep, step, lastUp = 36, 34, 14
		noticeStep, over       = 40, 34
	)
	of := page.Shown
	title, under := of.Name, of.Date
	if of.ID == "" {
		title, under = page.Shows, noObjectOfIt
	}
	s.Card(r)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-aside-aside
	name, namePx := s.inLines(title, room, largest, least, namesMost)
	if page.Maker != "" {
		under = page.Maker + ", " + under
	}
	lines := s.Broken(under, room, least, canvas.Sans)
	if page.Credit != "" {
		lines = append(lines, s.Broken(page.Credit, room, least, canvas.Sans)...)
	}
	tall := (len(name)-1)*nameStep + len(lines)*step
	wide := s.noticeWide(of.Notice)
	if wide > 0 {
		tall += noticeStep
	}
	y := r.Max.Y - lastUp - tall
	photo := r.Inset(inside)
	photo.Max.Y = y - over
	for i, l := range name {
		s.Label(l, image.Pt(mid, y+i*nameStep), room, namePx, canvas.SansBold, canvas.Middle)
	}
	if y += (len(name) - 1) * nameStep; wide > 0 {
		y += noticeStep
		s.notice(of.Notice, mid-wide/2, y)
	}
	for _, l := range lines {
		y += step
		s.Label(l, image.Pt(mid, y), room, least, canvas.Sans, canvas.Middle)
	}
	if page.Drawn != "" {
		s.sketch(page.Drawn, photo)
	} else {
		s.Photographs(p.photographs, false, false, atlas.Shown{Key: page.Photo, Held: true, Box: photo})
	}
	if of.ID != "" {
		s.Spot(r, CollectionObject, of.At)
	}
}

// kindOthers draws some of the other objects of a kind in a row under a heading, each over the
// first year of its date.
func (p *Painter) kindOthers(s *sheet, r image.Rectangle, of application.KindPage) {
	const (
		headDown, boxDown  = 56, 74 // from the end of the words
		gap, inside, aside = 14, 6, 4
		yearUp, yearTall   = 13, 46
		noticeTall         = 40
		widest, tallest    = 300, 420
		headPx, yearPx     = atlas.KeyPx, atlas.LeastPx
	)
	s.Label(of.Here, image.Pt(r.Min.X, r.Min.Y+headDown), r.Dx(), headPx, canvas.SansBold, canvas.Start)
	need := 0
	for _, c := range of.Others {
		need = max(need, s.WidthOf(c.Year, yearPx, canvas.Sans), s.noticeWide(c.Notice))
	}
	some := of.Some(min(s.g.Collection.Kind.Most, (r.Dx()+gap)/(need+aside+aside+gap)))
	each := min(widest, (r.Dx()-(len(some)-1)*gap)/len(some))
	r.Min.Y += boxDown
	r.Max.Y = min(r.Max.Y, r.Min.Y+tallest)
	var photos []atlas.Shown
	for i, c := range some {
		box := image.Rect(r.Min.X+i*(each+gap), r.Min.Y, r.Min.X+i*(each+gap)+each, r.Max.Y)
		mid, photo := box.Min.X+each/2, box.Inset(inside)
		s.Card(box)
		if photo.Max.Y = box.Max.Y - yearTall; c.Notice != "" {
			photo.Max.Y -= noticeTall
			s.notice(c.Notice, mid-s.noticeWide(c.Notice)/2, box.Max.Y-yearUp-noticeTall)
		}
		s.Label(c.Year, image.Pt(mid, box.Max.Y-yearUp), each-aside-aside, yearPx, canvas.Sans, canvas.Middle)
		photos = append(photos, atlas.Shown{Key: c.ID, Held: true, Box: photo})
		s.Spot(box, CollectionObject, c.At)
	}
	s.Photographs(p.photographs, true, false, photos...)
}
