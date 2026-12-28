package application

import (
	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"chronarium/internal/domain/past"
)

// TimelineView is a page of this subject. What is kept has its number, so a new one goes at the end.
type TimelineView int

const (
	AllMoments TimelineView = iota
	OneMoment
	timelineViews
)

// TimelineAt is where the reader is in the past: Moment is the ID of a moment. How is what a bookmark
// of an earlier version calls the sort of event.
type TimelineAt struct {
	View TimelineView
	atlas.TimesAt
	How string `json:",omitempty"`
}

// timelineTopic is the desk as this subject uses it.
type timelineTopic struct{ plainTopic }

func (t timelineTopic) Basis() string { return sourced }

func (t timelineTopic) Heading() string {
	if t.page.Timeline.View == OneMoment {
		return t.moment().Label
	}
	return Timeline.String()
}

func (t timelineTopic) Credits() string {
	if t.page.Timeline.View == OneMoment {
		return t.momentCredit()
	}
	return "Dates and words: " + credits.Wikipedia + "; NIST. Each moment's page names its own source."
}

func (t timelineTopic) Reading() string {
	if t.page.Timeline.View == OneMoment {
		return t.moment().Article
	}
	return ""
}

func (t timelineTopic) Mend(p *Page) {
	at := &p.Timeline
	bad := at.View < 0 || at.View >= timelineViews
	if bad || at.View == OneMoment && t.Desk.Past.One(at.Moment) == nil {
		at.View = AllMoments
	}
	if at.How != "" {
		at.Sort, at.How = at.How, ""
	}
	t.past().Mend(&at.TimesAt)
}

func (t timelineTopic) Enter() { t.page.Timeline.View = AllMoments }
func (t timelineTopic) Lead()  { t.page.Timeline.View = AllMoments }

// Step goes round the moments chosen; round all of them from one that is not among those.
func (t timelineTopic) Step(n int) {
	if at := &t.page.Timeline; at.View == OneMoment {
		t.past().Step(&at.TimesAt, n)
	}
}

func (t timelineTopic) Called() string {
	if t.page.Timeline.View == OneMoment {
		return t.moment().Label
	}
	if chosen := t.page.Timeline.Chosen(); chosen != "" {
		return Timeline.String() + ": " + lineName(chosen)
	}
	return Timeline.String()
}

func (t timelineTopic) Matter() (atlas.Thing, bool) {
	if t.page.Timeline.View != OneMoment {
		return atlas.Thing{}, false
	}
	m := t.moment()
	return atlas.Thing{Key: "moment/" + m.ID, Name: m.Label, Sort: "Moment"}, true
}

func (t timelineTopic) Entries() (all []atlas.Findable[Page]) {
	for _, m := range t.Past.All() {
		all = append(all, atlas.Findable[Page]{
			Name: m.Label, Under: Timeline.String() + ": " + or(m.Date, NotKnown) + ", " + m.How,
			Page: Page{Subject: Timeline, Timeline: TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: m.ID}}},
		})
	}
	return all
}

func (t timelineTopic) Behind() (heading string, words []string) {
	var of []cited.Words
	for _, m := range t.Past.All() {
		of = append(of, m.Words...)
		if m.Dates != nil {
			of = append(of, m.Dates.First.Words, m.Dates.Second.Words)
		}
	}
	return Timeline.String(), append([]string{
		"Each date stands as its source writes it. On the line a moment stands at one year: that of its date or one about the middle of an age. The line changes its pace where a year is written on it; the pace is written over each part.",
		"Each moment has the word for what happened, such as made, published or patented.",
		atlas.AboutTheDots,
		"Where two sources give a moment two dates its page shows both. Which is right is not said here.",
		"Everything was read on " + ReadOn + ".",
	}, credits.Sources(of)...)
}

// moment is the one showing.
func (d *Desk) moment() *past.Moment { return d.Past.One(d.page.Timeline.Moment) }

// past is every moment with the lines of time it may stand on.
func (d *Desk) past() atlas.Past[past.Moment] {
	return atlas.Past[past.Moment]{
		Of: d.Past.List, Regions: past.Regions, Sorts: past.Hows,
		On: func(m *past.Moment) ([]string, string) { return []string{m.Region}, m.How },
	}
}

// SeeMomentAt shows the moment in place i of them all.
func (d *Desk) SeeMomentAt(i int) { d.SeeMoment(d.Past.All()[i].ID) }

// StayAt keeps the list at the moment in place i of them all when its lines change.
func (d *Desk) StayAt(i int) { d.past().StayAt(&d.page.Timeline.TimesAt, i) }

// LayOut lists every moment, with a line of time for each sort of event or for each part of the
// world (FR-040).
func (d *Desk) LayOut(byEvent bool) { d.page.Timeline.LayOut(byEvent) }

// ChooseLine lists the moments of the line of time in place i; all of them again where it was the
// one chosen (FR-041).
func (d *Desk) ChooseLine(i int) { d.past().Choose(&d.page.Timeline.TimesAt, i) }
