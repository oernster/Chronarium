package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/text"

	"chronarium/internal/domain/past"
)

// drawnPace is the line of time as it was drawn: more room to a year the more is told of it.
var drawnPace = dates.Pace{
	{From: -2500, To: 1000, Step: 500, Share: 22}, {From: 1000, To: 1600, Step: 100, Share: 19}, {From: 1600, To: 1800, Step: 50, Share: 17},
	{From: 1800, To: 1900, Step: 20, Share: 15}, {From: 1900, To: 2030, Step: 10, Share: 27},
}

// TimelinePage is the moments in their order under their lines of time (FR-040, FR-041), each
// line for a part of the world, else for a sort of event where ByEvent says so.
type TimelinePage struct {
	atlas.Times
	ByEvent bool
}

// wholeWorld is what is said of a moment that is of no one part of the world, which the data
// call by international.
const (
	international = "International"
	wholeWorld    = "The whole world"
)

// lineName is what a line of time is called on the page.
func lineName(name string) string {
	if name == international {
		return wholeWorld
	}
	return text.Capital(name)
}

// TheTimeline is that page.
func (d *Desk) TheTimeline() TimelinePage {
	at := d.page.Timeline.TimesAt
	return TimelinePage{Times: d.past().Times(at, drawnPace, lineName, momentListed), ByEvent: at.ByEvent}
}

// momentRow is a moment as a list has it, momentListed what that says of it.
func (d *Desk) momentRow(m *past.Moment) atlas.Happened {
	return d.past().Row(d.page.Timeline.TimesAt, m, momentListed)
}

func momentListed(m *past.Moment) atlas.Happened {
	return atlas.Happened{Year: m.Year, Date: or(m.Date, NotKnown), Sort: m.How, Label: m.Label, Place: or(m.Place, NotKnown)}
}
