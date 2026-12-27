package paint

import (
	"fmt"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
)

// Mechanism draws one of them: its drawing with its parts named (FR-031), its stages one tap
// apart (FR-032) and what is told of it; says is what came of asking for its article.
func (p *Painter) Mechanism(h worded.Head, of application.MechanismPage, says string) atlas.Drawn {
	s, m := p.head(h), p.g.Mechanisms
	at := s.g.MechanismDrawing(of.ID, of.Stages > 0)
	s.Card(at.Frame)
	s.framed(at, of)
	s.mechanismWords(of)
	read := m.ReadOnce
	if of.Stages > 0 { // with none there is nowhere to step to (FR-033)
		read = m.Read
		s.Arrow(m.Earlier, -1, true, atlas.Move, -1)
		s.Arrow(m.Later, 1, true, atlas.Move, 1)
		const px = 48
		s.Label(fmt.Sprintf("Stage %d of %d", of.Stage, of.Stages), image.Pt(m.Stage.X, m.Stage.TitleY), m.Stage.Room, px, canvas.SansBold, canvas.Middle)
	}
	s.ReadIt(read, says)
	return s.Finish(h)
}

// framed draws what stands in the frame with the line that says what it follows (FR-034).
func (s *sheet) framed(at layout.MechanismDrawing, of application.MechanismPage) {
	const followsUp, side = 24, 10
	mid := at.Frame.Min.X + at.Frame.Dx()/2
	switch of.How {
	case application.NotDrawn:
		s.Word(application.NoDrawing, at.Frame)
		return
	case application.Sketched:
		on := s.sketch(of.ID, at.Art)
		s.partsNamed(on, at.Tags, of.Marks)
	case application.ByStages:
		s.stage(at, of)
	}
	s.Label(of.Follows, image.Pt(mid, at.Frame.Max.Y-followsUp), at.Frame.Dx()-side-side, atlas.LeastPx, canvas.Sans, canvas.Middle)
}

// mechanismWords draws what is said of the stage, what drives the mechanism, what is told of it
// and the ways on, all as large as they have room for.
func (s *sheet) mechanismWords(of application.MechanismPage) {
	const (
		largest, least   = atlas.SmallPx, atlas.AxisPx // of a sentence
		titleStep, after = 52, 12
		toFacts, toTold  = 64, 18
	)
	m := s.g.Mechanisms
	foot := s.Over(of.Also, m.Leads)
	s.LeadOn(of.Also, m.Leads, FollowMechanism)
	y := m.Words.TitleY
	if of.Title != "" {
		for _, l := range s.Broken(of.Title, m.Words.Room, m.TitlePx, canvas.SansBold) {
			s.Label(l, image.Pt(m.Words.X, y), m.Words.Room, m.TitlePx, canvas.SansBold, canvas.Start)
			y += titleStep
		}
		y += after
	}
	flow := func(y int) atlas.Flow {
		return atlas.Flow{Beside: atlas.Column{X: m.Words.X, Room: m.Words.Room, TitleY: y}, Foot: foot}
	}
	facts := s.factLines(of.Facts, m.Words.Room)
	// factsAt and toldAt are where those start in a size of the sentences.
	factsAt := func(px int) int {
		if of.Said == "" {
			return y
		}
		return s.FlowEnd(paragraphs(of.Said), flow(y), px) + toFacts
	}
	toldAt := func(px int) int { return factsAt(px) + tallOfFacts(facts) + toTold }
	fits := func(n, px int) bool { return s.FlowEnd(paragraphs(of.Told[:n]...), flow(toldAt(px)), px) <= foot }
	px, n := largest, of.Least
	for px > least && !fits(n, px) {
		px--
	}
	for n < len(of.Told) && fits(n+1, px) {
		n++
	}
	if of.Said != "" {
		s.Flowed(paragraphs(of.Said), flow(y), px, px)
	}
	s.factsAt(facts, m.Words, factsAt(px))
	if n > 0 {
		s.Flowed(paragraphs(of.Told[:n]...), flow(toldAt(px)), px, px)
	}
}

// paragraphs are sentences, each to stand by itself.
func paragraphs(of ...string) []atlas.Said {
	out := make([]atlas.Said, len(of))
	for i, w := range of {
		out[i] = atlas.Said{Words: w}
	}
	return out
}

// labelPx is the size of a part's name and of a fact.
const labelPx = 36

// From one fact to the next and from line to line of one that has more.
const (
	factStep = 62
	factLine = 48
)

// factLine is a fact as it is drawn: its value beside its name or in lines under it.
type factLines struct {
	name  string
	px    int
	value []string
	under bool
}

func (f factLines) tall() int {
	n := len(f.value) - 1
	if f.under {
		n++
	}
	return factStep + n*factLine
}

// factLines are facts as room has them.
func (s *sheet) factLines(of []worded.Row, room int) (out []factLines) {
	const between, least = 24, atlas.AxisPx
	for _, r := range of {
		left := room - s.WidthOf(r.Label, labelPx, canvas.Sans) - between
		f := factLines{name: r.Label, px: s.Fitting(r.Value, left, canvas.SansBold, labelPx, least), value: []string{r.Value}}
		if s.WidthOf(r.Value, f.px, canvas.SansBold) > left {
			f.value, f.under = s.Broken(r.Value, room, f.px, canvas.SansBold), true
		}
		out = append(out, f)
	}
	return out
}

func tallOfFacts(of []factLines) (tall int) {
	for _, f := range of {
		tall += f.tall()
	}
	return tall
}

// factsAt draws them, each over a rule.
func (s *sheet) factsAt(of []factLines, at atlas.Column, y int) {
	const down = 16
	for _, f := range of {
		s.Label(f.name, image.Pt(at.X, y), at.Room, labelPx, canvas.Sans, canvas.Start)
		line := y
		if f.under {
			line += factLine
		}
		for _, v := range f.value {
			s.Label(v, image.Pt(at.X+at.Room, line), at.Room, f.px, canvas.SansBold, canvas.End)
			line += factLine
		}
		y += f.tall()
		s.Ruled(at.X, at.X+at.Room, y-factStep+down)
	}
}

// partsNamed draws the number of each part, its name and a line from there to it.
func (s *sheet) partsNamed(at atlas.Placed, tags []layout.Tag, of []application.PartMark) {
	const (
		round, edge, line, dot = 27, 4, 4, 7
		beside, air, drop      = 37, 10, 13
	)
	if len(tags) != len(of) {
		s.Cut = append(s.Cut, fmt.Sprintf("%d places for the names of %d parts", len(tags), len(of)))
		return
	}
	for i, t := range tags {
		m, to := of[i], at.To(of[i].At)
		sign, a := 1, canvas.Start
		if t.End {
			sign, a = -1, canvas.End
		}
		from, end := t.At, t.At.X+sign*(beside+s.WidthOf(m.Name, labelPx, canvas.SansBold)+air)
		if sign*(int(to[0])-end) > 0 { // the part lies beyond the name: the line starts after it
			from.X = end
		}
		s.Line(float64(from.X), float64(from.Y), to[0], to[1], line, black)
		s.Disc(to[0], to[1], dot, black)
		s.numbered(t.At, i+1, round, edge)
		s.Haloed(m.Name, image.Pt(t.At.X+sign*beside, t.At.Y+drop), labelPx, canvas.SansBold, a)
	}
}

// numbered draws a number in a circle.
func (s *sheet) numbered(at image.Point, n int, round, edge float64) {
	x, y := float64(at.X), float64(at.Y)
	s.Disc(x, y, round, white)
	s.Ring(x, y, round+edge/2, edge, black)
	s.Say(fmt.Sprint(n), image.Pt(at.X, at.Y+screens.LabelDrop(labelPx)), labelPx, canvas.SansBold, black, canvas.Middle)
}
