package application

import (
	"slices"
	"unicode"
	"unicode/utf8"

	"chronarium/internal/domain/past"
)

// Span is a part of the line of time that keeps one pace: the years it goes from and to, how
// many of them are a step and its share of the line in hundredths.
type Span struct{ From, To, Step, Share int }

// pace is the line of time as it was drawn: more room to a year the more is told of it.
var pace = [...]Span{{-2500, 1000, 500, 22}, {1000, 1600, 100, 19}, {1600, 1800, 50, 17}, {1800, 1900, 20, 15}, {1900, 2030, 10, 27}}

// spans are those of the line, whose ends go on by whole steps until every moment is on it.
func (d *Desk) spans() []Span {
	out := pace
	first, last := &out[0], &out[len(out)-1]
	for _, m := range d.Past.All() {
		for m.Year < first.From {
			first.From -= first.Step
		}
		for m.Year > last.To {
			last.To += last.Step
		}
	}
	return out[:]
}

// TimeLine is one line of time: what it stands for, the years of the moments on it and whether
// it is the one chosen.
type TimeLine struct {
	Name  string
	Years []int
	On    bool
}

// TimelineRow is a moment as the list has it. At is its place among all of them, Line that of
// its line of time.
type TimelineRow struct {
	At, Line, Year          int
	Date, How, Label, Place string
}

// TimelinePage is the moments in their order under their lines of time (FR-040, FR-041). Chosen
// is the row of the one last looked at.
type TimelinePage struct {
	ByEvent bool
	Spans   []Span
	Lines   []TimeLine
	Rows    []TimelineRow
	Chosen  int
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
	return capital(name)
}

// capital is words with a capital letter at their start.
func capital(words string) string {
	first, n := utf8.DecodeRuneInString(words)
	return string(unicode.ToUpper(first)) + words[n:]
}

// TheTimeline is that page.
func (d *Desk) TheTimeline() TimelinePage {
	at := d.page.Timeline
	page := TimelinePage{ByEvent: at.ByEvent, Spans: d.spans()}
	for _, name := range at.lines() {
		l := TimeLine{Name: lineName(name), On: name == at.chosen()}
		for _, m := range d.Past.Where(func(m *past.Moment) bool { return at.lineOf(m) == name }) {
			l.Years = append(l.Years, m.Year)
		}
		page.Lines = append(page.Lines, l)
	}
	for i, m := range d.momentsChosen() {
		if m.ID == at.Moment {
			page.Chosen = i
		}
		page.Rows = append(page.Rows, d.timelineRow(m))
	}
	return page
}

func (d *Desk) timelineRow(m *past.Moment) TimelineRow {
	at := d.page.Timeline
	return TimelineRow{
		At: d.Past.Place(m.ID), Line: slices.Index(at.lines(), at.lineOf(m)), Year: m.Year,
		Date: or(m.Date, NotKnown), How: m.How, Label: m.Label, Place: or(m.Place, NotKnown),
	}
}
