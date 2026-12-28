package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"

	. "chronarium/internal/application"
	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/past"
	"chronarium/testkit"
)

// FR-040, FR-044: the list has every moment once in its order, each with its date letter for
// letter, the sort of event and its place.
func TestEveryMomentIsListed(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	page, all := d.TheTimeline(), d.Past.All()
	same(t, "the moments listed", len(page.Rows), len(all))
	for i, r := range page.Rows {
		m := all[i]
		same(t, m.ID, fmt.Sprint(r.At, r.Date, r.Sort, r.Label, r.Place, r.Year), fmt.Sprint(i, m.Date, m.How, m.Label, m.Place, m.Year))
		same(t, "it stands after the one before", i == 0 || page.Rows[i-1].Year <= r.Year, true)
		same(t, "the sort of "+m.ID, slices.Contains(past.Hows, r.Sort), true)
		same(t, "its line is one of those drawn", r.Line >= 0 && r.Line < len(page.Lines), true)
	}
}

// FR-044: "invented" is said of no moment whose words do not. One source says
// innovation for it.
func TestInventedIsWhatTheSourceSays(t *testing.T) {
	t.Parallel()
	for _, m := range opened().Past.All() {
		var words []string
		for _, w := range m.Words {
			words = append(words, w.Sentences...)
		}
		if m.Dates != nil {
			words = append(words, append(m.Dates.First.Words.Sentences, m.Dates.Second.Words.Sentences...)...)
		}
		if said := strings.Join(words, " "); m.How == "invented" && !strings.Contains(said, "invent") && !strings.Contains(said, "innovation") {
			t.Errorf("%s: its words do not say that it was invented", m.ID)
		}
	}
}

// FR-040, FR-041: a tap on a line of time lists the moments of that part of the world or of that
// sort of event, the counts being those listed; a second tap lists them all again.
func TestALineOfTimeChooses(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	for byEvent, names := range map[bool][]string{false: past.Regions, true: past.Hows} {
		d.LayOut(byEvent)
		same(t, "every line", len(d.TheTimeline().Lines), len(names))
		all := 0
		for i, name := range names {
			d.ChooseLine(i)
			page := d.TheTimeline()
			line := page.Lines[i]
			all += len(page.Rows)
			same(t, name+": as many as are marked", len(page.Rows), len(line.Years))
			same(t, name+" is the one that is on", slices.IndexFunc(page.Lines, func(l atlas.TimeLine) bool { return l.On }), i)
			for _, r := range page.Rows {
				same(t, "a moment of "+name, r.Line, i)
			}
			same(t, "what a bookmark of it is called", d.Head().Title == "Timeline" && d.Keep() == atlas.NoteKept, true)
		}
		same(t, "every moment has one line", all, len(d.Past.All()))
		d.ChooseLine(len(names) - 1)
		same(t, "the same line again", len(d.TheTimeline().Rows), all)
	}
	last := len(d.Past.All()) - 1
	d.StayAt(last)
	d.LayOut(true)
	page := d.TheTimeline()
	same(t, "the last moment is still the one listed", page.Rows[page.Chosen].At, last)
	d.LayOut(false)
	d.ChooseLine(len(past.Regions) - 1)
	same(t, "what is of no one part", d.TheTimeline().Lines[len(past.Regions)-1].Name, "The whole world")
	d.Keep()
	d.SeeMoment("invar")
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "the names of the pages kept", rows[0].Name+"; "+rows[1].Name, "Invar; Timeline: The whole world")
}

// FR-041: the scale is written: the parts of the line follow on, fill it and hold every moment,
// one past an end too.
func TestTheLineHoldsEveryMoment(t *testing.T) {
	t.Parallel()
	far := opened()
	far.Past = past.New([]past.Moment{{ID: "a", Year: -4100, Region: "Europe"}, {ID: "b", Year: 2051, Region: "Europe"}})
	for what, c := range map[string]struct {
		d        desk
		from, to int
	}{"what is built in": {opened(), -2500, 2030}, "two far ones": {far, -4500, 2060}} {
		spans := c.d.TheTimeline().Pace
		same(t, what+" starts", spans[0].From, c.from)
		same(t, what+" ends", spans[len(spans)-1].To, c.to)
		share := 0
		for i, s := range spans {
			share += s.Share
			same(t, "a part ends on a step", (s.To-s.From)%s.Step, 0)
			same(t, "it follows on", i == 0 || spans[i-1].To == s.From, true)
		}
		same(t, "the whole line", share, 100)
		for _, m := range c.d.Past.All() {
			same(t, m.ID+" is on it", m.Year >= c.from && m.Year <= c.to, true)
		}
	}
	page := far.TheTimeline().Rows[0]
	same(t, "a moment with no date and no place", page.Date+page.Place, NotKnown+NotKnown)
}

// FR-042: a moment's page has its date, its place, its sort and its words with their source; the
// tower leads to Su Song, to its kind and to the drawing held.
func TestAMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	const id = "clock-tower-of-su-song"
	d.SeeMoment(id)
	page := d.TheMoment()
	same(t, "it", fmt.Sprint(d.Head().Title, "|", page.Date, "|", page.How, "|", page.Place), "Clock tower of Su Song|1088|made|Kaifeng, China")
	same(t, "its photograph", page.Key != "" && page.Caption == "Drawing from a book", true)
	same(t, "its credit", d.Head().Credit, "Words: NIST, Public domain; Wikipedia, CC BY-SA 4.0. Drawing: Su Song, Public domain.")
	same(t, "its article", d.Article() != "" && page.Article, true)
	same(t, "where it stands", page.Stands, fmt.Sprintf("Where it stands among the %d moments held here", len(d.Past.All())))
	same(t, "every mark", len(page.Years), len(d.Past.All()))
	var names []string
	for i, name := range page.Also {
		names = append(names, name)
		d.SeeMoment(id)
		d.FollowMoment(i)
		same(t, name+" is another subject's page", d.Page().Subject != Timeline, true)
	}
	same(t, "what it leads to", strings.Join(names, "; "), "Su Song; Water-driven astronomical clock tower; The drawing")
	d.SeeMoment(id)
	d.FollowMoment(0)
	same(t, "the first", d.Page().People.Person, "su-song")
}

// FR-005, FR-012, FR-042: every moment has words with a source, its ways on lead somewhere, a
// photograph has its credit and what has no article offers none.
func TestEveryMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Past.All() {
		d.SeeMoment(m.ID)
		page := d.TheMoment()
		same(t, m.ID+" is told", len(page.Told) > 0, true)
		for _, w := range page.Told {
			same(t, "the words and their source", w.Words != "" && len(w.From) > 0 && w.From[0] != "", true)
		}
		same(t, "its article", d.Article(), m.Article)
		same(t, "a button to it", page.Article, m.Article != "")
		same(t, "its photograph is credited", strings.Contains(d.Head().Credit, "Photograph: ") || strings.Contains(d.Head().Credit, "Drawing: "), page.Key != "")
		same(t, "the ways on", len(page.Also) >= len(m.People)+len(m.Kinds), true)
		same(t, "the others about it", len(page.Near), len(d.Past.All())-1)
		at := d.Past.Place(m.ID)
		for i, n := range page.Near[:2] {
			same(t, "none is itself", n.At != at, true)
			same(t, "the nearest is first", i == 0 || max(n.At-at, at-n.At) >= max(page.Near[0].At-at, at-page.Near[0].At), true)
		}
	}
	d.SeeMoment("salisbury-cathedral-clock")
	same(t, "an original is called what it is", d.TheMoment().Caption, "Original")
	same(t, "its photograph", strings.Contains(d.Head().Credit, " Photograph: Rwendland, CC BY-SA 3.0."), true)
}

// FR-043: where two sources give two dates both stand, each with its source; the pole of Taosi has
// the words of both. Two that give the same one are told of as that.
func TestTwoDates(t *testing.T) {
	t.Parallel()
	d := opened()
	pairs := 0
	for _, m := range d.Past.All() {
		if m.Dates == nil {
			continue
		}
		d.SeeMoment(m.ID)
		page := d.TheMoment()
		same(t, m.ID+", the first", page.Told[0].Date, m.Dates.First.Value)
		same(t, m.ID+", the second", page.Told[1].Date, m.Dates.Second.Value)
		same(t, "their sources", page.Told[0].From[0] != "" && page.Told[1].From[0] != "", true)
		over := "Two sources give two dates"
		if m.Dates.Agree {
			over = "Two sources give this date"
		} else {
			pairs++
		}
		same(t, "what stands over them", page.Over, over)
		for i, w := range page.Told {
			same(t, "no words twice", slices.IndexFunc(page.Told, func(o SourcedWords) bool { return o.Words == w.Words }) == i || i == 1, true)
		}
	}
	same(t, "some differ", pairs > 0, true)
	d.SeeMoment("gnomon-pole-of-taosi")
	told := d.TheMoment().Told
	same(t, "its first source", strings.Contains(told[0].Words, "2300 BC") && told[0].From[0] == "Wikipedia, article Gnomon", true)
	same(t, "its second", strings.Contains(told[1].Words, "perhaps 2000 or 2300 BCE") && told[1].From[0] == "Wikipedia, article Taosi", true)
}

// FR-062: a moment about the present second or about what is still research says the day it was
// read, the second that it is research; the rest do not.
func TestWhatMayChangeHasItsDay(t *testing.T) {
	t.Parallel()
	d := opened()
	const dated, research = "As read on 26 December 2026.", "Research, as read on 26 December 2026."
	for id, want := range map[string]string{
		"second-defined-by-caesium": dated, "nuclear-clock-proposed": research, "prototype-nuclear-clocks-announced": research, "pulsar-clock": research, "invar": "",
	} {
		d.SeeMoment(id)
		same(t, id, d.TheMoment().Read, want)
	}
}

// FR-006, FR-008, FR-009: the arrows go round the moments chosen, round all of them from one that
// is not among those; a page kept with another choice of lines has none of the first.
func TestTheArrowsOfAMoment(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	d.ChooseLine(slices.Index(past.Regions, "South Asia"))
	some := d.TheTimeline().Rows
	d.SeeMomentAt(some[0].At)
	for i := range some {
		d.Move(1)
		same(t, "the next of those chosen", d.Past.Place(d.Page().Timeline.Moment), some[(i+1)%len(some)].At)
	}
	d.Move(-1)
	same(t, "before the first is the last", d.Past.Place(d.Page().Timeline.Moment), some[len(some)-1].At)
	d.First()
	same(t, "the list opens at it", d.TheTimeline().Chosen, len(some)-1)
	d.SeeMomentAt(0)
	d.Move(1)
	same(t, "one that is not of the choice", d.Past.Place(d.Page().Timeline.Moment), 1)

	bad := opened(Page{Subject: Timeline, Timeline: TimelineAt{TimesAt: atlas.TimesAt{ByEvent: true, Region: "Europe", Sort: "none"}}}, Page{Subject: Timeline, Timeline: TimelineAt{TimesAt: atlas.TimesAt{Region: "none", Sort: "made"}}})
	for i := range 2 {
		bad.Return(i)
		at := bad.Page().Timeline
		same(t, "a choice there is not", at.Region+at.Sort, "")
	}
}

// noted puts one stroke in the notebook of what is showing.
func noted(t *testing.T, d desk) {
	t.Helper()
	n := d.Write()
	if n == nil {
		t.Fatal("there is no notebook here")
	}
	n.Down(ink.Point{X: 100, Y: 100}, surface.Plain)
	n.Moved(ink.Point{X: 300, Y: 300}, surface.Plain)
	n.Up()
	n.Saved(n.Saving()())
	d.Wrote()
}

// FR-014, FR-016: Find has every moment by its name, which shows its page; what is written about
// one is kept under its own key.
func TestAMomentIsFound(t *testing.T) {
	t.Parallel()
	d := opened()
	of := d.Find("tower of su song")
	same(t, "it is found", len(of.Rows) > 0 && of.Rows[0].Name == "Clock tower of Su Song", true)
	d.Look(of.Rows[0].At)
	same(t, "it shows", d.Page().Timeline.View == OneMoment && d.Page().Subject == Timeline, true)
	for i, m := range d.Past.All() {
		d.SeeMoment(m.ID)
		same(t, m.ID+" has no notes yet", d.Head().Notes, "Notes")
		noted(t, d)
		same(t, "its notes", d.Head().Notes, "Notes 1")
		same(t, "they are listed", d.Notes()[0].Name+fmt.Sprint(len(d.Notes())), m.Label+fmt.Sprint(i+1))
	}
	d.Show(Timeline)
	same(t, "the list has none", d.Head().Notes, "")
}

// FR-042: a source is called by its page where that has room, else by whose it is.
func TestTheNamesOfASource(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{"Wikipedia: Gnomon": "Wikipedia, article Gnomon|Wikipedia", "NIST: A Walk Through Time: Early Clocks": "NIST, A Walk Through Time: Early Clocks|NIST", "BIPM": "BIPM"} {
		d := opened()
		d.Past = past.New([]past.Moment{{ID: "a", Region: "Europe", Object: "none", Words: []cited.Words{{Sentences: []string{"It is told."}, From: cited.Source{Name: name}}}}})
		d.SeeMoment("a")
		same(t, name, strings.Join(d.TheMoment().Told[0].From, "|"), want)
	}
	one := over(testkit.NewOwn(), collection.Object{ID: "o", Name: "An object"})
	one.Past = past.New([]past.Moment{{ID: "a", Region: "Europe", Object: "o"}})
	one.SeeMoment("a")
	same(t, "an object with no photograph", one.TheMoment().Key+one.TheMoment().Also[0], "The object")
}

// FR-007: a bookmark of an earlier version, whose names were others, has the sort of event it had.
func TestABookmarkOfAnEarlierVersion(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Timeline, Timeline: TimelineAt{How: "made", TimesAt: atlas.TimesAt{ByEvent: true}}})
	d.Return(0)
	same(t, "what it shows", d.Page().Timeline, TimelineAt{TimesAt: atlas.TimesAt{Sort: "made", ByEvent: true}})
}
