package paint

import (
	"image"
	"strings"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// What a tap on the people asks for, by the place of what it opens among those on the page.
const (
	OpenPerson = PeopleActs + iota
	OpenInstitution
	OpenMade   // an object a person made
	OpenHeld   // an object an institution holds
	OpenMoment // a moment a person has a part in
	PersonLeadsOn
)

// peopleAcross are the most that stand beside each other in the list.
const peopleAcross = 2

// peopleRowsOf is how many rows some people take.
func peopleRowsOf(n int) int { return (n + peopleAcross - 1) / peopleAcross }

// People draws a page of the people, then of the institutions (FR-050). page is that of the
// list; below 0 it is the one with whoever was looked at last.
func (p *Painter) People(h words.Head, of application.PeoplePage, page int) atlas.Drawn {
	const over = 16 // from the last of the people to the next heading
	s, at := p.head(h), p.g.People
	first := peopleRowsOf(len(of.People)) // the first row of the institutions
	chosen := max(0, of.Person) / peopleAcross
	if of.Institution >= 0 {
		chosen = first + of.Institution/peopleAcross
	}
	turn := atlas.PlaceIn(first+peopleRowsOf(len(of.Institutions)), layout.PeopleRows, page, chosen)
	bar := at.Bar
	y := bar.Max.Y
	if turn.From < first {
		s.Barred(bar, application.PeopleBar)
	}
	var faces []atlas.Shown
	for row := turn.From; row < turn.To; row++ {
		some, act, from := of.People, OpenPerson, row*peopleAcross
		if row >= first {
			some, act, from = of.Institutions, OpenInstitution, (row-first)*peopleAcross
			if row == max(first, turn.From) {
				if row > turn.From {
					bar = bar.Add(image.Pt(0, y+over-bar.Min.Y))
				}
				s.Barred(bar, application.InstitutionsBar)
				y = bar.Max.Y
			}
		}
		for i := from; i < min(from+peopleAcross, len(some)); i++ {
			r := image.Rect(at.Cells[i-from], y, at.Cells[i-from]+at.Cell, y+at.Step)
			if act == OpenPerson {
				faces = append(faces, s.face(r, some[i]))
			}
			s.personCard(r, some[i], act == OpenPerson)
			s.Spot(r, act, i)
		}
		y += at.Step
		s.Ruled(bar.Min.X, bar.Max.X, y)
	}
	s.Photographs(p.photographs, true, false, faces...)
	s.Turning(turn)
	return s.Finish(h)
}

// face is where a portrait stands in the list; a stroke stands there for none.
func (s *sheet) face(r image.Rectangle, of application.PersonCard) atlas.Shown {
	const air = 7
	box := image.Rect(r.Min.X, r.Min.Y+air, r.Min.X+s.g.People.Faces, r.Max.Y-air)
	return atlas.Shown{Key: of.ID, Held: of.Held, Box: box, Otherwise: func(b image.Rectangle) {
		const edge, thick = 3, 5
		part := float64(b.Dx()) * 0.3
		mid := float64(b.Min.Y + b.Dy()/2)
		s.Panel(b, 0, edge, theme.White, theme.Grey)
		s.Line(float64(b.Min.X)+part, mid, float64(b.Max.X)-part, mid, thick, theme.Grey)
	}}
}

// personCard draws who somebody was beside the portrait: what has no room on one line stands on
// more, a life broken between its two dates first.
func (s *sheet) personCard(r image.Rectangle, of application.PersonCard, faced bool) {
	const aside, px, air, to = 22, atlas.AxisPx, 4, " to "
	x := r.Min.X
	if faced {
		x += s.g.People.Faces + aside
	}
	room := r.Max.X - x
	fits := func(words string, st canvas.Style) bool { return s.WidthOf(words, atlas.LeastPx, st) <= room }
	when, whole := []string{of.When}, px
	if s.g.Wide() { // whose rows have no room for a line more
		whole = atlas.LeastPx
	}
	if cut := strings.LastIndex(of.When, to); cut > 0 && s.WidthOf(of.When, whole, canvas.Sans) > room {
		cut += len(to)
		when = append(s.Broken(of.When[:cut], room, px, canvas.Sans), of.When[cut:])
	}
	name := []string{of.Name}
	if !fits(of.Name, canvas.SansBold) {
		name = s.Broken(of.Name, room, px, canvas.SansBold)
	}
	type line struct {
		words    string
		px, tall int
		in       canvas.Style
	}
	const nameTall, tall = 44, 40
	var lines []line
	all := 0
	add := func(some []string, l line) {
		l.px = s.evenPx(some, room, l.in, l.px)
		for _, l.words = range some {
			lines, all = append(lines, l), all+l.tall
		}
	}
	add(name, line{px: s.g.People.NameP, tall: nameTall, in: canvas.SansBold})
	add(when, line{px: px, tall: tall, in: canvas.Sans})
	add([]string{of.Role}, line{px: px, tall: tall, in: canvas.SerifItalic})
	if all > r.Dy()-air {
		s.Cut = append(s.Cut, "the card of "+of.Name)
	}
	y := r.Min.Y + (r.Dy()-all)/2 - air
	for _, l := range lines {
		y += l.tall
		s.Label(l.words, image.Pt(x, y), room, l.px, l.in, canvas.Start)
	}
}

// evenPx is the largest size, px at the most, in which each of some lines has room.
func (s *sheet) evenPx(lines []string, room int, in canvas.Style, px int) int {
	for _, l := range lines {
		px = s.Fitting(l, room, in, px, atlas.LeastPx)
	}
	return px
}
