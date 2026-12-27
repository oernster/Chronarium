package application

import (
	"slices"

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

// TimelineAt is where the reader is in the past. Region and How are the part of the world and
// the sort of event chosen, empty for all; Moment is the ID of the one last looked at. ByEvent
// says that a line of time stands for a sort of event, not for a part of the world: what is
// chosen is one of those lines.
type TimelineAt struct {
	View                TimelineView
	Region, How, Moment string
	ByEvent             bool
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
	if at.ByEvent || !slices.Contains(past.Regions, at.Region) {
		at.Region = ""
	}
	if !at.ByEvent || !slices.Contains(past.Hows, at.How) {
		at.How = ""
	}
}

func (t timelineTopic) Enter() { t.page.Timeline.View = AllMoments }
func (t timelineTopic) Lead()  { t.page.Timeline.View = AllMoments }

// Step goes round the moments chosen; round all of them from one that is not among those.
func (t timelineTopic) Step(n int) {
	at := &t.page.Timeline
	if at.View != OneMoment {
		return
	}
	all, one := t.momentsChosen(), t.moment()
	if !slices.Contains(all, one) {
		at.Moment = t.Past.Beside(one.ID, n)
		return
	}
	at.Moment = all[(slices.Index(all, one)+n+len(all))%len(all)].ID
}

func (t timelineTopic) Called() string {
	if t.page.Timeline.View == OneMoment {
		return t.moment().Label
	}
	if chosen := t.page.Timeline.chosen(); chosen != "" {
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
			Page: Page{Subject: Timeline, Timeline: TimelineAt{View: OneMoment, Moment: m.ID}},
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
		"Where two sources give a moment two dates its page shows both. Which is right is not said here.",
		"Everything was read on " + ReadOn + ".",
	}, credits.Sources(of)...)
}

// moment is the one showing.
func (d *Desk) moment() *past.Moment { return d.Past.One(d.page.Timeline.Moment) }

// chosen is the line of time chosen; empty for none.
func (at TimelineAt) chosen() string { return or(at.Region, at.How) }

// lines are the names that the lines of time have in the data.
func (at TimelineAt) lines() []string {
	if at.ByEvent {
		return past.Hows
	}
	return past.Regions
}

// lineOf is the name of the one a moment stands on.
func (at TimelineAt) lineOf(m *past.Moment) string {
	if at.ByEvent {
		return m.How
	}
	return m.Region
}

// momentsChosen are the moments on the line chosen, in their order; all of them for none.
func (d *Desk) momentsChosen() []*past.Moment {
	at := d.page.Timeline
	return d.Past.Where(func(m *past.Moment) bool { return at.chosen() == "" || at.lineOf(m) == at.chosen() })
}

// SeeMomentAt shows the moment in place i of them all.
func (d *Desk) SeeMomentAt(i int) { d.SeeMoment(d.Past.All()[i].ID) }

// LayOut lists every moment, with a line of time for each sort of event or for each part of the
// world (FR-040).
func (d *Desk) LayOut(byEvent bool) {
	at := &d.page.Timeline
	at.ByEvent, at.Region, at.How = byEvent, "", ""
}

// ChooseLine lists the moments of the line of time in place i; all of them again where it was
// the one chosen (FR-041).
func (d *Desk) ChooseLine(i int) {
	at := &d.page.Timeline
	name := at.lines()[i]
	if name == at.chosen() {
		name = ""
	}
	if at.ByEvent {
		at.How = name
	} else {
		at.Region = name
	}
}
