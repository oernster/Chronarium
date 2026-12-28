package paint

import (
	"image"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// What a tap on a page of the collection asks for.
const (
	CollectionFamily atlas.Act = CollectionActs + iota // the one in place At of them all
	CollectionKind
	CollectionObject
	CollectionWay  // the way At from a kind
	CollectionList // the objects of the application.Listing At
	ToChoose
	ClearChoices
	ChooseFamily // the choice At, as those after it, in the order of application.Part
	ChooseRegion
	ChooseCentury
	ChooseMuseum
	ToWhere        // the maps of where they were made: 0 with the countries listed, 1 with what is on none
	CollectionLand // the country in place At of that list
	CollectionMap  // a map: atlas.TheWorld or atlas.TheNear
	CollectionMade // an object of the list beside the maps, by its place among all of them
)

const chooseLabel = "Choose"

// Collection draws the families (FR-020).
func (p *Painter) Collection(h worded.Head, of application.CollectionPage) atlas.Drawn {
	const (
		heading        = "What keeps the time"
		words          = "The families run from the sky to light. Each card says what keeps its time."
		inside         = 24
		headDown       = 48
		wordsDown      = 104
		most, step     = 5, 46
		wordsPx, bigPx = 36, 50
		kindsUp, endUp = 78, 20
	)
	s := p.head(h)
	at := s.g.Collection.FamilyCards(len(of.Of))
	p.clocks(s, of.Of, at.Of, CollectionFamily)
	x, room := at.Beside.Min.X+inside, at.Beside.Dx()-inside-inside
	s.Label(heading, image.Pt(x, at.Beside.Min.Y+headDown), room, atlas.LabelPx, canvas.SansBold, canvas.Start)
	s.Para(words, image.Pt(x, at.Beside.Min.Y+wordsDown), room, most, wordsPx, step)
	s.Label(of.Kinds, image.Pt(x, at.Beside.Max.Y-kindsUp), room, bigPx, canvas.SansBold, canvas.Start)
	s.Label(of.Objects, image.Pt(x, at.Beside.Max.Y-endUp), room, bigPx, canvas.SansBold, canvas.Start)
	s.Pressed(s.g.Along(3), atlas.Button{Label: "All by date", Act: CollectionList, At: int(application.EveryObject)}, atlas.Button{Label: "Where they were made", Act: ToWhere}, atlas.Button{Label: chooseLabel, Act: ToChoose})
	return s.Finish(h)
}

// clocks draws families or kinds as cards, each asking for act at its place among them all.
func (p *Painter) clocks(s *sheet, of []application.ClockCard, at []layout.ClockCard, act atlas.Act) {
	const (
		aside           = 8
		nameUp          = 10 // from a name's line to its middle where it stands alone in the place of two
		small, countPx  = atlas.AppNamePx, atlas.AxisPx
		kindPx, twoStep = atlas.SmallPx, 44
	)
	var photos []atlas.Shown
	for i, c := range of {
		box, mid := at[i].Box, at[i].Box.Min.X+at[i].Box.Dx()/2
		room := box.Dx() - aside - aside
		s.Card(box)
		if c.Drawn != "" {
			s.sketch(c.Drawn, at[i].Photo)
		} else {
			photos = append(photos, atlas.Shown{Key: c.Photo, Held: true, Box: at[i].Photo})
		}
		if c.Keeps != "" {
			s.Shrunk(c.Name, image.Pt(mid, at[i].NameY), room, canvas.SansBold, canvas.Middle, atlas.LabelPx, atlas.LeastPx)
			s.Shrunk(c.Keeps, image.Pt(mid, at[i].KeepsY), room, canvas.Sans, canvas.Middle, small, atlas.LeastPx)
			s.Shrunk(c.Count, image.Pt(mid, at[i].EndY), room, canvas.Sans, canvas.Middle, small, atlas.LeastPx)
		} else {
			lines, px := s.inLines(c.Name, room, kindPx, atlas.LeastPx, 2)
			y := at[i].NameY - nameUp + twoStep/2
			if len(lines) > 1 {
				y -= twoStep / 2
			}
			for _, l := range lines {
				s.Label(l, image.Pt(mid, y), room, px, canvas.SansBold, canvas.Middle)
				y += twoStep
			}
			s.Shrunk(c.Count, image.Pt(mid, at[i].EndY), room, canvas.Sans, canvas.Middle, countPx, atlas.LeastPx)
		}
		s.Spot(box, act, c.At)
	}
	s.Photographs(p.photographs, true, false, photos...)
}

// inLines is a name in bold lines, no more than most of them, at the largest size from one to
// another that does so; in as many as it takes at the last.
func (s *sheet) inLines(name string, room, from, to, most int) (lines []string, px int) {
	for px = from; ; px-- {
		lines = s.Broken(name, room, px, canvas.SansBold)
		wide := slices.ContainsFunc(lines, func(l string) bool { return s.WidthOf(l, px, canvas.SansBold) > room })
		if px == to || len(lines) <= most && !wide {
			return lines, px
		}
	}
}

// Family draws one family with its kinds (FR-020).
func (p *Painter) Family(h worded.Head, of application.FamilyPage) atlas.Drawn {
	const (
		heading             = "What keeps its time"
		aside, inside       = 24, 24
		kindsDown, allDown  = 54, 118
		wordsDown           = 190
		bigPx, restPx, step = 50, 36, 48
		most                = 8
	)
	s, c := p.head(h), p.g.Collection.Keeps
	from := s.Label(heading, image.Pt(c.X, c.TitleY), c.Room, atlas.LabelPx, canvas.SansBold, canvas.Start) + aside
	s.Label(of.Keeps, image.Pt(from, c.TitleY), c.X+c.Room-from, atlas.LabelPx, canvas.Sans, canvas.Start)
	last, n := len(of.Of), len(of.Of)
	if of.Loose.Name != "" {
		n++
	}
	at := s.g.KindCards(n)
	p.clocks(s, of.Of, at.Of[:last], CollectionKind)
	if n > last {
		act, loose := CollectionObject, of.Loose
		if of.Many {
			act, loose.At = CollectionList, int(application.OfNoKind)
		}
		p.clocks(s, []application.ClockCard{loose}, at.Of[last:], act)
	}
	x, room := at.Beside.Min.X+inside, at.Beside.Dx()-inside-inside
	s.Label(of.Kinds, image.Pt(x, at.Beside.Min.Y+kindsDown), room, bigPx, canvas.SansBold, canvas.Start)
	s.Label(of.Objects, image.Pt(x, at.Beside.Min.Y+allDown), room, bigPx, canvas.SansBold, canvas.Start)
	if of.Told != "" {
		down := wordsDown
		if of.Objects == "" { // the words take the place of the number
			down = allDown
		}
		s.Para(of.Told, image.Pt(x, at.Beside.Min.Y+down), room, most, restPx, step)
	}
	s.Footed(listOf(of.All, application.OfAFamily), false, "")
	return s.Finish(h)
}

// listOf is the button to a list of objects; none where it has no label.
func listOf(label string, l application.Listing) []atlas.Button {
	if label == "" {
		return nil
	}
	return []atlas.Button{{Label: label, Act: CollectionList, At: int(l)}}
}

// The word for what is no original stands white on black (FR-027).
const (
	noticePx, noticeTall, noticeUp = atlas.LeastPx, 38, 30
	noticeInside                   = 24
)

// noticeWide is how wide the box of that word is; nothing for none.
func (s *sheet) noticeWide(notice string) int {
	if notice == "" {
		return 0
	}
	return s.WidthOf(notice, noticePx, canvas.SansBold) + noticeInside
}

// notice draws it from x on a baseline.
func (s *sheet) notice(notice string, x, y int) {
	wide := s.noticeWide(notice)
	s.Fill(screens.Rect(x, y-noticeUp, wide, noticeTall), theme.Black)
	s.Say(notice, image.Pt(x+wide/2, y), noticePx, canvas.SansBold, theme.White, canvas.Middle)
}
