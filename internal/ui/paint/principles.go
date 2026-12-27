package paint

import (
	"image"
	"math"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/theme"
)

// What a tap on these pages asks for. The comment says what a Spot's At is.
const (
	SeePrinciple    = PrinciplesActs + iota // the principle's place among all of them
	SeeAccuracy                             // nothing
	FollowPrinciple                         // the way's place on the page
	TryIt                                   // nothing
	SeeStable                               // nothing
	SeeLongitude                            // nothing
)

// Principles draws a page of the principles in their groups, that of the one last looked at where
// page is less than nought (FR-060).
func (p *Painter) Principles(h worded.Head, of application.PrinciplesPage, page int) atlas.Drawn {
	s, g := p.head(h), p.g.Principles
	at := atlas.PlaceIn(len(of.Pages), 1, page, of.Chosen)
	for i, group := range of.Pages[at.Page] {
		cells := g.Lists[at.Page][i]
		s.Barred(cells.Bar, group.Name)
		for k, one := range group.Cells {
			s.principleCell(cells.Of[k], one)
		}
	}
	s.Turning(at, atlas.Button{Label: "Accuracy", Act: SeeAccuracy})
	return s.Finish(h)
}

// principleCell draws a principle's small drawing over its name, which is in plain letters where
// bold ones have no room.
func (s *sheet) principleCell(r image.Rectangle, of application.PrincipleCell) {
	const (
		edge, down, foot = 3, 12, 100 // of the drawing's middle; what is under it
		air              = 17         // what a drawing leaves free of the rest
		px, step, inside = atlas.KeyPx, 40, 10
		up, upTwo, half  = 30, 18, 2
	)
	s.Panel(image.Rect(r.Min.X, r.Min.Y, r.Max.X+edge, r.Max.Y+edge), 0, edge, theme.White, theme.Black)
	mid := image.Pt(r.Min.X+r.Dx()/half, r.Min.Y+(r.Dy()-foot)/half+down)
	tall := min(markedTall, r.Dy()-foot-air)
	s.drawnIn(drawings[of.ID], image.Rect(mid.X-markedWide/half, mid.Y-tall/half, mid.X+markedWide/half, mid.Y+tall/half))
	room := r.Dx() - inside
	if s.WidthOf(of.Title, px, canvas.SansBold) <= room {
		s.Label(of.Title, image.Pt(mid.X, r.Max.Y-up), room, px, canvas.SansBold, canvas.Middle)
	} else {
		upper, lower := s.halves(of.Title, px)
		for i, words := range []string{lower, upper} {
			s.Shrunk(words, image.Pt(mid.X, r.Max.Y-upTwo-step*i), room, canvas.SansBold, canvas.Middle, px, atlas.LeastPx)
		}
	}
	s.Spot(r, SeePrinciple, of.At)
}

// halves cuts words in two where the longer part is shortest.
func (s *sheet) halves(words string, px int) (upper, lower string) {
	least := math.MaxInt
	for i, l := range words {
		if l != ' ' {
			continue
		}
		a, b := words[:i], words[i+1:]
		if longer := max(s.WidthOf(a, px, canvas.SansBold), s.WidthOf(b, px, canvas.SansBold)); longer < least {
			least, upper, lower = longer, a, b
		}
	}
	return upper, lower
}

// Principle draws one principle; says is what came of asking for its article (FR-061).
func (p *Painter) Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn {
	s, g := p.head(h), p.g.Principles.Principle
	if of.Pendulum != nil {
		s.pendulumTold(of)
	} else {
		const inside, most = 60, atlas.FigurePx
		s.Card(g.Drawing)
		s.drawnIn(drawings[of.ID], g.Drawing.Inset(inside))
		var told []atlas.Said
		for _, w := range of.Told {
			told = append(told, atlas.Said{Words: atlas.Legible(w.Words, p.has)})
		}
		if of.Read != "" {
			told = append([]atlas.Said{{Words: of.Read, Aside: true}}, told...)
		}
		s.Flowed(told, atlas.Flow{Beside: g.Beside, Under: g.Under, Turn: g.Turn, Foot: g.Foot}, most, atlas.AxisPx)
	}
	s.LeadOn(of.Also, g.Leads, FollowPrinciple)
	var own []atlas.Button
	if of.Try != "" {
		own = append(own, atlas.Button{Label: of.Try, Act: TryIt})
	}
	s.Footed(own, of.Article, says)
	return s.Finish(h)
}

// pendulumTold draws what the page of the pendulum has of its own: the drawing with its letters, the
// formula and what they stand for, its words and the periods worked out by it.
func (s *sheet) pendulumTold(of application.PrinciplePage) {
	const (
		half, small, letterPx, letterX, wordsX = 2, 36, 54, 30, 90
		up, px, step, most, under, next        = 4, atlas.KeyPx, 46, 2, 24, 34
	)
	g := s.g.Principles.Principle
	s.Card(g.Swing)
	s.swinging(g.Swing)
	c := g.Letters
	s.formula(g.Formula.At, float64(g.Formula.Px))
	s.Label("for small swings", image.Pt(c.X+c.Room/half, g.Formula.Under), c.Room, small, canvas.SerifItalic, canvas.Middle)
	y := c.TitleY
	for i, l := range of.Pendulum.Letters {
		s.Say(l.Name, image.Pt(c.X+letterX, y), letterPx, canvas.SerifBold, theme.Black, canvas.Middle)
		end := s.Para(l.Words, image.Pt(c.X+wordsX, y-up), c.Room-wordsX, most, px, step)
		if i < len(of.Pendulum.Letters)-1 {
			s.Fill(image.Rect(c.X, end-under, c.X+c.Room, end-under+2), theme.Rule)
		}
		y = end + next
	}
	s.shortest(of.Sentences, g.Told)
	s.workedOut(of.Pendulum.Worked)
}

// shortest draws as many whole sentences as have room, the shortest first to be let in; those
// let in stand in their order.
func (s *sheet) shortest(of []string, at atlas.Passage) {
	const gap, under = 12, 12 // between lines, over their size; what letters reach below their line
	step := at.Px + gap
	lines := 1 + (at.Foot-under-at.TitleY)/step
	in := make([]bool, len(of))
	joined := func() string {
		var some []string
		for i, words := range of {
			if in[i] {
				some = append(some, words)
			}
		}
		return strings.Join(some, " ")
	}
	for range of {
		next := -1
		for i, words := range of {
			if !in[i] && (next < 0 || len(words) < len(of[next])) {
				next = i
			}
		}
		if in[next] = true; len(s.Broken(joined(), at.Room, at.Px, canvas.Sans)) > lines {
			in[next] = false
			break
		}
	}
	s.Para(joined(), image.Pt(at.X, at.TitleY), at.Room, lines, at.Px, step)
}

// workedOut draws a figure in each of its boxes under their heading or after it.
func (s *sheet) workedOut(rows []application.PrincipleRow) {
	const edge, half, inside, namePx, valuePx, down, headPx = 3, 2, 20, 36, atlas.KeyPx, 49, atlas.KeyPx
	const nameDown, valueDown, largePx = 58, 118, atlas.FigurePx
	g := s.g.Principles.Principle
	beside := g.WorkedBar.Empty()
	if beside {
		s.Say("Worked out", image.Pt(g.Told.X, g.Worked[0].Min.Y+down), headPx, canvas.SansBold, theme.Black, canvas.Start)
	} else {
		s.Barred(g.WorkedBar, "Worked out: the period of three pendulums")
	}
	for i, row := range rows {
		r := g.Worked[i]
		s.Panel(image.Rect(r.Min.X, r.Min.Y, r.Max.X+edge, r.Max.Y), 0, edge, theme.White, theme.Black)
		if beside {
			s.Label(row.Name, image.Pt(r.Min.X+inside, r.Min.Y+down), r.Dx(), namePx, canvas.Sans, canvas.Start)
			s.Say(row.Words, image.Pt(r.Max.X-inside, r.Min.Y+down), valuePx, canvas.SansBold, theme.Black, canvas.End)
			continue
		}
		mid := r.Min.X + r.Dx()/half
		s.Label(row.Name, image.Pt(mid, r.Min.Y+nameDown), r.Dx(), valuePx, canvas.Sans, canvas.Middle)
		s.Label(row.Words, image.Pt(mid, r.Min.Y+valueDown), r.Dx(), largePx, canvas.SansBold, canvas.Middle)
	}
}
