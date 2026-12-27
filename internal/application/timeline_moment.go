package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"

	"chronarium/internal/domain/past"
)

// SourcedWords are whole sentences of one source. Date is the one that source gives where another
// gives one too, empty for none; From names the source, the shorter names after the longer.
type SourcedWords struct {
	Date, Words string
	From        []string
}

// sourcedWords are some words with the names of their source.
func sourcedWords(w cited.Words, date string) SourcedWords {
	return SourcedWords{Date: date, Words: strings.Join(w.Sentences, " "), From: callings(w.From)}
}

// partOfName parts whose a page is from what it is called, in the name of a source.
const partOfName = ": "

// callings are what a source is called, the longest first.
func callings(s cited.Source) []string {
	whose, page, _ := strings.Cut(s.Name, partOfName)
	switch {
	case page == "":
		return []string{whose}
	case strings.HasPrefix(s.Name, cited.FromWiki):
		return []string{whose + ", article " + page, whose}
	}
	return []string{whose + ", " + page, whose}
}

// wordsBy credits some words in a line: whose they are with their licences.
func wordsBy(of []cited.Words) string {
	short := make([]cited.Words, len(of))
	for i, w := range of {
		if short[i] = w; !strings.HasPrefix(w.From.Name, cited.FromWiki) {
			short[i].From.Name, _, _ = strings.Cut(w.From.Name, partOfName)
		}
	}
	return credits.Line(short)
}

// What stands over the words of two sources that both give a date (FR-043).
const (
	twoDates = "Two sources give two dates"
	oneDate  = "Two sources give this date"
)

// readAt and researchAt say when a thing that may change was read, researchAt that it is not yet
// in use (FR-062).
const (
	readAt     = "As read on " + ReadOn + "."
	researchAt = "Research, as read on " + ReadOn + "."
)

// MomentPage is one moment (FR-042).
type MomentPage struct {
	Date, How, Place string
	// Over stands over the words of two sources that give a date; empty where one does.
	Over string
	Told []SourcedWords
	// Read is the day all this was read, for what may change; empty for the rest.
	Read string
	// Key is the ID the photograph of its object is kept under, empty for none; Caption says what
	// the photograph shows, as an original or a drawing from a book.
	Key, Caption string
	// Stands is said over the line of time, on which it stands at Year among all the Years.
	Stands string
	Spans  []Span
	Year   int
	Years  []int
	// Near are the moments about it in time, the nearest first.
	Near    []TimelineRow
	Also    []string // what it leads to
	Article bool     // there is one to read
}

// TheMoment is that page.
func (d *Desk) TheMoment() MomentPage {
	m := d.moment()
	page := MomentPage{
		Date: or(m.Date, NotKnown), How: m.How, Place: or(m.Place, NotKnown), Read: d.momentRead(m),
		Stands: fmt.Sprintf("Where it stands among the %d moments held here", len(d.Past.All())), Spans: d.spans(), Year: m.Year,
		Also: namesOf(d.waysFrom(m)), Article: m.Article != "", Near: d.momentsNear(m),
	}
	page.Over, page.Told = momentWords(m)
	for _, o := range d.Past.All() {
		page.Years = append(page.Years, o.Year)
	}
	if o := d.Collection.Objects.One(m.Object); o != nil && o.Picture != nil {
		page.Key, page.Caption = o.ID, capital(o.Is)
	}
	return page
}

// momentWords are what is told of a moment: the words of the two sources that date it, then those
// that are not among them.
func momentWords(m *past.Moment) (over string, told []SourcedWords) {
	if two := m.Dates; two != nil {
		if over = twoDates; two.Agree {
			over = oneDate
		}
		told = append(told, sourcedWords(two.First.Words, two.First.Value), sourcedWords(two.Second.Words, two.Second.Value))
	}
	for _, w := range m.Words {
		of := sourcedWords(w, "")
		if !slices.ContainsFunc(told, func(t SourcedWords) bool { return t.Words == of.Words }) {
			told = append(told, of)
		}
	}
	return over, told
}

// defines is the sort of event that says what the second is.
const defines = "defined"

// momentRead is the day a moment was read where it is about what may change.
func (d *Desk) momentRead(m *past.Moment) string {
	if slices.ContainsFunc(m.Kinds, func(id string) bool { return d.Collection.Kinds.One(id).Research }) {
		return researchAt
	}
	if m.How == defines {
		return readAt
	}
	return ""
}

// momentsNear are the other moments, the nearest in the order first.
func (d *Desk) momentsNear(m *past.Moment) (rows []TimelineRow) {
	at, all := d.Past.Place(m.ID), d.Past.All()
	for i := range all {
		if i != at {
			rows = append(rows, d.timelineRow(&all[i]))
		}
	}
	far := func(r TimelineRow) int { return max(r.At-at, at-r.At) }
	slices.SortStableFunc(rows, func(a, b TimelineRow) int { return cmp.Compare(far(a), far(b)) })
	return rows
}

func (d *Desk) momentCredit() string {
	m := d.moment()
	of := slices.Clone(m.Words)
	if m.Dates != nil {
		of = append([]cited.Words{m.Dates.First.Words, m.Dates.Second.Words}, of...)
	}
	said := "Words: " + wordsBy(of) + "."
	if o := d.Collection.Objects.One(m.Object); o != nil && o.Picture != nil {
		what := "Photograph"
		if o.Notice == drawn {
			what = drawn
		}
		by := *o.Picture
		by.Maker = strings.Replace(by.Maker, institute, "NIST", 1)
		said += " " + credits.Picture(what, &by)
	}
	return said
}

// drawn is the notice of an object that is a drawing; institute what NIST is short for.
const (
	drawn     = "Drawing"
	institute = "National Institute of Standards and Technology"
)

// waysFrom are the people a moment is about, the kinds of clock and its object.
func (d *Desk) waysFrom(m *past.Moment) []onward {
	out := append(d.toPeople(m.People...), d.toKinds(m.Kinds...)...)
	if o := d.Collection.Objects.One(m.Object); o != nil {
		out = append(out, onward{theObject(o.Notice), func() { d.SeeObject(o.ID) }})
	}
	return out
}

// FollowMoment goes where way i of the moment showing leads.
func (d *Desk) FollowMoment(i int) { d.waysFrom(d.moment())[i].see() }

// theObject is what the way to a moment's object is called.
func theObject(notice string) string { return "The " + or(strings.ToLower(notice), "object") }
