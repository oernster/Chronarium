package paint

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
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
	s := p.head(h)
	place := s.Times(p.g.Timeline.Times, of.Times, page, ChooseLine, SeeMoment)
	s.Turning(place, atlas.Button{Label: "By place", Act: LayOut, At: byPlace, On: !of.ByEvent}, atlas.Button{Label: "By event", Act: LayOut, At: ByEvent, On: of.ByEvent})
	return s.Finish(h)
}

// FirstListed is the place among all the moments of the first on a page of the list.
func (p *Painter) FirstListed(of application.TimelinePage, page int) int {
	return p.g.Timeline.Times.FirstOn(of.Times, page)
}
