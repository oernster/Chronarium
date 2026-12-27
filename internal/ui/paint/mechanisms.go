package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// What a tap on the pages of this subject asks for.
const (
	OpenMechanism   = MechanismsActs + iota // the mechanism's place among all
	FollowMechanism                         // the link's place on the page
)

// Mechanisms draws all of them by the job they do (FR-030).
func (p *Painter) Mechanisms(h worded.Head, of application.MechanismsPage) atlas.Drawn {
	s := p.head(h)
	counts := make([]int, len(of.Jobs))
	for i, j := range of.Jobs {
		counts[i] = len(j.Of)
	}
	for i, at := range s.g.MechanismJobs(counts) {
		s.Barred(at.Bar, of.Jobs[i].Name)
		for n, c := range at.Cards {
			s.mechanismCard(c, of.Jobs[i].Of[n])
		}
	}
	m := s.g.Mechanisms
	s.Label(of.Note, image.Pt(s.g.Width/2, m.NoteY), m.List.Dx(), atlas.AxisPx, canvas.Sans, canvas.Middle)
	return s.Finish(h)
}

// mechanismCard draws one of them: its drawing, its name and whether it moves by stages.
func (s *sheet) mechanismCard(at layout.MechanismCard, of application.MechanismCard) {
	const edge, few, thick, thin = 3, 9, 2, 1.4
	s.Panel(at.Box, 0, edge, theme.White, theme.Black)
	switch of.How {
	case application.ByStages:
		line := float64(thick)
		if len(of.Works.Stage.Parts) >= few {
			line = thin
		}
		s.Works(of.Works, at.Art, line, false)
	case application.Sketched:
		s.sketch(of.ID, at.Art)
	}
	lines, px := s.named(of.Name, at.Name.Room, at.Px)
	a, y := canvas.Start, at.Name.TitleY-at.Step*(len(lines)-1)/2
	if at.Middle {
		a = canvas.Middle
	}
	for _, l := range lines {
		s.Label(l, image.Pt(at.Name.X, y), at.Name.Room, px, canvas.SansBold, a)
		y += at.Step
	}
	y += at.Under - at.Step
	if at.UnderY > 0 {
		y = at.UnderY
	}
	s.howDrawn(of, image.Pt(at.Name.X, y), at.Name.Room, a)
	s.Spot(at.Box, OpenMechanism, of.At)
}

// named is a name in two lines no wider than room, in a smaller size where it takes that; in
// the least it may have more of them.
func (s *sheet) named(words string, room, px int) ([]string, int) {
	const most = 2
	for {
		lines, wide := s.Broken(words, room, px, canvas.SansBold), false
		for _, l := range lines {
			wide = wide || s.WidthOf(l, px, canvas.SansBold) > room
		}
		if px == atlas.LeastPx || len(lines) <= most && !wide {
			return lines, px
		}
		px--
	}
}

// howDrawn says in plain words whether a mechanism moves by stages.
func (s *sheet) howDrawn(of application.MechanismCard, at image.Point, room int, a canvas.Anchor) {
	const px, inside, up, tall = atlas.AppNamePx, 16, 32, 42
	if of.How != application.ByStages {
		words := application.OneDrawing
		if of.How == application.NotDrawn {
			words = application.NoDrawing
		}
		s.Label(words, at, room, px, canvas.Sans, a)
		return
	}
	words := fmt.Sprintf("%d stages", of.Stages)
	wide := s.WidthOf(words, px, canvas.SansBold) + inside + inside
	if a == canvas.Middle {
		at.X -= wide / 2
	}
	s.Fill(image.Rect(at.X, at.Y-up, at.X+wide, at.Y-up+tall), theme.Black)
	s.Say(words, image.Pt(at.X+inside, at.Y), px, canvas.SansBold, theme.White, canvas.Start)
}
