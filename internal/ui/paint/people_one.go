package paint

import (
	"image"
	"slices"
	"strings"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// The spaces between the parts of a page of the people.
const (
	underWords = 46 // from the last line told to the next heading
	overBar    = 24 // the least from the words to the next heading
	underBoxes = 20 // from the photographs to the next heading
)

// Person draws one person (FR-051); says is what came of asking for the article.
func (p *Painter) Person(h words.Head, of application.PersonPage, says string) atlas.Drawn {
	const lifePx = 44
	s, at := p.head(h), p.g.People.Person
	p.portrait(s, of)
	s.Shrunk(of.Life, image.Pt(at.Life.X, at.Life.TitleY), at.Life.Room, canvas.SansBold, canvas.Start, lifePx, atlas.LeastPx)
	s.Shrunk(of.Role, image.Pt(at.Role.X, at.Role.TitleY), at.Role.Room, canvas.SerifItalic, canvas.Start, atlas.SmallPx, atlas.LeastPx)

	foot := s.Over(of.Also, at.Leads)
	moments := 0
	if len(of.Moments) > 0 {
		moments = atlas.HeadBar + len(of.Moments)*at.Moment
	}
	switch {
	case len(of.Objects) == 0:
		under := at.Under
		under.Foot = foot - moments - overBar
		last := s.toldWhole(of.Words, of.Must, at.Beside, under)
		top := min(foot-moments, max(last, at.Box.Max.Y)+underWords)
		s.personMoments(of.Moments, image.Rect(at.Objects.X, top, at.Objects.X+at.Objects.Room, top+moments))
	case s.g.Wide():
		s.toldWhole(of.Words, of.Must, at.Beside, atlas.Passage{})
		top := at.SectionsY
		tall := min(at.Pictures, foot-top-atlas.HeadBar)
		r := image.Rect(at.Objects.X, top, at.Objects.X+at.Objects.Room, top+atlas.HeadBar+tall)
		if moments > 0 {
			beside := r
			r.Max.X = r.Min.X + at.ObjectsWide
			beside.Min.X = at.Moments.X
			s.personMoments(of.Moments, beside)
		}
		p.personObjects(s, r, application.MadeBar, of.Objects, len(of.Objects), 1, OpenMade)
	default:
		if moments > 0 {
			moments += underBoxes
		}
		under, foot := at.Under, foot-moments-atlas.HeadBar
		under.Foot = foot - min(at.Pictures, foot-at.SectionsY) - overBar
		last := max(at.Box.Max.Y, s.toldWhole(of.Words, of.Must, at.Beside, under))
		tall := min(at.Pictures, foot-last-underWords)
		top := min(foot-tall, max(at.SectionsY, last+underWords))
		r := image.Rect(at.Objects.X, top, at.Objects.X+at.Objects.Room, top+atlas.HeadBar+tall)
		p.personObjects(s, r, application.MadeBar, of.Objects, len(of.Objects), 1, OpenMade)
		s.personMoments(of.Moments, image.Rect(r.Min.X, r.Max.Y+underBoxes, r.Max.X, r.Max.Y+moments))
	}
	s.LeadOn(of.Also, at.Leads, PersonLeadsOn)
	s.Footed(nil, of.Read, says)
	return s.Finish(h)
}

// portrait draws that of a person in its box: the words that say what it is under one that is
// no likeness, other words in the place of none (FR-052).
func (p *Painter) portrait(s *sheet, of application.PersonPage) {
	const caption, down = 44, 34
	at := s.g.People.Person
	s.Card(at.Box)
	photo := at.Photo
	if of.Later != "" {
		photo.Max.Y -= caption
		s.Label(of.Later, image.Pt(photo.Min.X+photo.Dx()/2, photo.Max.Y+down), photo.Dx(), atlas.AxisPx, canvas.SerifItalic, canvas.Middle)
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.ID, Held: of.Held, Box: photo, Otherwise: func(r image.Rectangle) { s.Word(application.NoPortrait, r) }})
}

// personMoments draws the moments a person has a part in under their heading, a row to each, no taller
// than the layout has them. With none it draws nothing.
func (s *sheet) personMoments(of []application.PersonMoment, r image.Rectangle) {
	const (
		inside, dateRoom, labelAt = 6, 270, 290
		datePx, labelPx, howPx    = atlas.KeyPx, atlas.LabelPx, atlas.AxisPx
		howRoom                   = 160
	)
	if len(of) == 0 {
		return
	}
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), "Moments")
	y := r.Min.Y + atlas.HeadBar
	each := min(s.g.People.Person.Moment, (r.Max.Y-y)/len(of))
	for i, m := range of {
		row := image.Rect(r.Min.X, y, r.Max.X, y+each)
		mid := y + each/2
		line := func(words string, x, room, px int, st canvas.Style, a canvas.Anchor) {
			px = s.Fitting(words, room, st, px, atlas.LeastPx)
			s.Label(words, image.Pt(x, mid+screens.LabelDrop(px)), room, px, st, a)
		}
		line(m.Date, r.Min.X+inside, dateRoom, datePx, canvas.Sans, canvas.Start)
		s.InTwo(m.Label, image.Pt(r.Min.X+labelAt, mid), r.Dx()-labelAt-howRoom, labelPx, canvas.SansBold, canvas.Start)
		line(m.How, r.Max.X-inside, howRoom-inside, howPx, canvas.SerifItalic, canvas.End)
		y += each
		s.Ruled(r.Min.X, r.Max.X, y)
		s.Spot(row, OpenMoment, i)
	}
}

// personObjects draws some objects under a heading, so many across and down, each with its photograph
// over the name it goes by here.
func (p *Painter) personObjects(s *sheet, r image.Rectangle, title string, of []application.PersonObject, across, down int, act atlas.Act) {
	const (
		inside, edge       = 8, 3
		onePx, oneTall     = atlas.KeyPx, 54 // a label on one line
		px, line, most, up = atlas.LeastPx, 34, 4, 14
	)
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), title)
	boxes := atlas.Grid(image.Rect(r.Min.X, r.Min.Y+atlas.HeadBar, r.Max.X, r.Max.Y), across, down, 0)
	room := boxes[0].Dx() - inside - inside
	labels, deep := make([][]string, len(of)), 1
	for i, o := range of {
		if labels[i] = []string{o.Label}; s.WidthOf(o.Label, px, canvas.SansBold) > room {
			labels[i] = s.brokenLabel(o.Label, room, px)
		}
		deep = max(deep, len(labels[i]))
	}
	if deep > most {
		s.Cut = append(s.Cut, "the names under "+title)
	}
	shown := make([]atlas.Shown, len(of))
	for i, o := range of {
		b := boxes[i]
		s.Panel(b, 0, edge, theme.White, theme.Black)
		photo := b.Inset(inside)
		photo.Max.Y = b.Max.Y - oneTall - (deep-1)*line
		shown[i] = atlas.Shown{Key: o.ID, Held: o.Held, Box: photo, Otherwise: s.objectWithout}
		even := s.evenPx(labels[i], room, canvas.SansBold, onePx-(deep-1)*(onePx-px)/(most-1))
		for n, l := range labels[i] {
			at := image.Pt(b.Min.X+b.Dx()/2, b.Max.Y-up-(len(labels[i])-1-n)*line)
			s.Label(l, at, room, even, canvas.SansBold, canvas.Middle)
		}
		s.Spot(b, act, i)
	}
	s.Photographs(p.photographs, true, false, shown...)
}

// brokenLabel is a name broken between its words, after a hyphen too where a word alone has no
// room.
func (s *sheet) brokenLabel(words string, room, px int) []string {
	lines := s.Broken(words, room, px, canvas.SansBold)
	if !slices.ContainsFunc(lines, func(l string) bool { return s.WidthOf(l, px, canvas.SansBold) > room }) {
		return lines
	}
	lines = s.Broken(strings.ReplaceAll(words, "-", "- "), room, px, canvas.SansBold)
	for i, l := range lines {
		lines[i] = strings.ReplaceAll(l, "- ", "-")
	}
	return lines
}

// Institution draws one institution (FR-050); says is what came of asking for the article.
func (p *Painter) Institution(h words.Head, of application.InstitutionPage, says string) atlas.Drawn {
	const largest, namePx, nameStep, tall, least = 340, 44, 60, 400, 270 // of the box of an object
	s, at := p.head(h), p.g.People.Institution
	down := 0
	line := func(words string, c atlas.Column, px int, st canvas.Style) {
		s.Shrunk(words, image.Pt(c.X, c.TitleY+down), c.Room, st, canvas.Start, px, atlas.LeastPx)
	}
	if of.Name != "" {
		line(of.Name, at.Founded, namePx, canvas.SansBold)
		down = nameStep
	}
	line(of.Founded, at.Founded, namePx, canvas.SansBold)
	line(of.Place, at.Place, atlas.SmallPx, canvas.SerifItalic)
	told, foot := at.Words, s.g.End()
	told.TitleY += down
	rows := (len(of.Objects) + at.Across - 1) / at.Across
	told.Foot = foot
	if rows > 0 {
		told.Foot -= atlas.HeadBar + rows*least + overBar
	}
	last := s.toldWhole(of.Words, 1, told, atlas.Passage{})
	if rows > 0 {
		across := at.Across
		if rows == 1 { // no wider than two in a page
			across = max(len(of.Objects), 2)
		}
		top := last + underWords
		x, w := s.g.Across()
		each := min(tall, (foot-top-atlas.HeadBar)/rows)
		p.personObjects(s, image.Rect(x, top, x+w, top+atlas.HeadBar+rows*each), of.Holds, of.Objects, across, rows, OpenHeld)
	}
	s.Footed(nil, of.Read, says)
	return s.Finish(h)
}
