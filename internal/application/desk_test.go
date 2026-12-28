package application_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"

	. "chronarium/internal/application"
	"chronarium/testkit"
)

type desk struct {
	*Desk
	own  *testkit.Own
	kept *commonkit.Kept[atlas.State[Page]]
	log  *commonkit.Log
	// books are the notebooks of what the pages show.
	books *commonkit.Notebooks[string]
}

// opened is the desk over what is built in, with pages kept from before.
func opened(marks ...Page) desk {
	d := desk{own: testkit.NewOwn(), kept: &commonkit.Kept[atlas.State[Page]]{State: atlas.State[Page]{Bookmarks: marks}}, log: &commonkit.Log{}, books: &commonkit.Notebooks[string]{}}
	d.Desk = Open(testkit.Sources(), d.own.Kept(), d.kept, d.books, d.log)
	return d
}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

// FR-001: six subjects, each opened by its own tile, in the order of the drawings; the numbers
// on the tiles are those of what is built in.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	d := opened()
	var said []string
	for i, s := range Subjects {
		d.ShowTile(i)
		same(t, "what the tile opens", d.Page().Subject, s)
		same(t, "its title", d.Head().Title, s.String())
		said = append(said, s.String()+": "+s.Under())
	}
	drawn := 0
	for _, m := range d.Mechanisms.All() {
		if d.Mechanisms.Drawing(m.ID) != nil {
			drawn++
		}
	}
	first := d.Past.All()[0].Date
	same(t, "the tiles", strings.Join(said, "; "), fmt.Sprintf("Collection: %d objects, %d kinds; Mechanisms: %d of them, %d stage by stage; Timeline: %d moments from %s; People: %d makers and thinkers; Principles: %d, from shadows to atoms; Laboratory: nine experiments to try",
		len(d.Collection.Objects.All()), len(d.Collection.Kinds.All()), len(d.Mechanisms.All()), drawn, len(d.Past.All()), first, len(d.People.People.All()), len(d.Principles.All())))
}

// FR-009: every start shows the front page, with the settings every experiment starts with.
func TestOpensOnTheFrontPage(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Timeline})
	same(t, "the first page", d.Page().Subject, Front)
	same(t, "nothing stands round it", d.Head(), atlas.Head{})
	same(t, "a pendulum of a metre", d.Page().Laboratory.Pendulum, PendulumSet{Centimetres: 100, Swing: 30, Tenths: 20})
	d.Show(Collection)
	d.Contents()
	same(t, "back on it", d.Page().Subject, Front)
}

// FR-002, FR-003: each subject's page has the word for what stands behind it and says
// where its figures are from.
func TestEachSubjectsPage(t *testing.T) {
	t.Parallel()
	d := opened()
	for s, kind := range map[Subject]string{Collection: "Sources", Mechanisms: "Schematic", Timeline: "Sources", People: "Sources", Principles: "Schematic", Laboratory: "Worked out"} {
		d.Show(s)
		same(t, s.String(), d.Head().Kind, kind)
		same(t, "its credit is said", d.Head().Credit != "", true)
	}
}

// FR-012: the page a subject opens on has no article; none stands beside it.
func TestPagesWithNoArticle(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		same(t, s.String()+"'s article", d.Article(), "")
		before := d.Page()
		d.Move(1)
		same(t, "after the arrow", d.Page(), before)
		same(t, "a page leads to it", d.Inner(), false)
	}
}

// FR-004: each subject has a part of About these figures, which says what the atlas
// is not for; the front page has them all.
func TestAboutTheseFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	const least = 3 // its heading, its words and what it is not for
	all := len(d.Figures().Body)
	for _, s := range Subjects {
		d.Show(s)
		of := d.Figures().Body
		same(t, "it says something", len(of) >= least, true)
		all -= len(of)
		same(t, "its heading", of[0].Text, s.String())
		same(t, "what it is not for", strings.HasPrefix(of[len(of)-1].Text, "This is a museum to explore."), true)
	}
	same(t, "what the front page has over them", all, 0)
}

// FR-006, FR-072: a kept experiment has its settings; one that is past a limit has those of the
// first start.
func TestAKeptExperiment(t *testing.T) {
	t.Parallel()
	first := opened().Page().Laboratory
	good := LaboratoryAt{View: Quartz, Quartz: QuartzSet{Place: 1}}
	d := opened(Page{Subject: Laboratory, Laboratory: good})
	d.Return(0)
	same(t, "the crystal itself", d.Page().Laboratory.Quartz.Place, 1)
	for what, spoil := range map[string]func(*LaboratoryAt){
		"a length of 0":          func(at *LaboratoryAt) { at.Pendulum.Centimetres = 0 },
		"another world":          func(at *LaboratoryAt) { at.Pendulum.World = -1 },
		"a latitude past a pole": func(at *LaboratoryAt) { at.Longitude.Latitude = 91 },
		"a place there is not":   func(at *LaboratoryAt) { at.Quartz.Place = 17 },
		"a wheel with no teeth":  func(at *LaboratoryAt) { at.Gears.Teeth[1] = 0 },
	} {
		for v := Pendulum; v <= Gears; v++ {
			at := first
			spoil(&at)
			at.View = v
			d := opened(Page{Subject: Laboratory, Laboratory: at})
			d.Return(0)
			at = d.Page().Laboratory
			at.View = first.View
			same(t, what, at, first)
		}
	}
}

// FR-006: a page of every subject is kept, listed the latest first and shown again.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range Subjects {
		d.Show(s)
		same(t, "keeping", d.Keep(), atlas.NoteKept)
	}
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	for i, s := range Subjects {
		at := len(Subjects) - 1 - i
		same(t, "its name", rows[at].Name, s.String())
		after.Return(at)
		same(t, "the page kept", after.Page().Subject, s)
	}
}

// FR-006: a bookmark of what is no longer there and one of a page there never was show the page their
// subject opens on.
func TestABookmarkOfNothing(t *testing.T) {
	t.Parallel()
	const far = 99
	bad := []Page{
		{Subject: Collection, Collection: CollectionAt{View: far}}, {Subject: Collection, Collection: CollectionAt{View: OneFamily, Family: "none"}},
		{Subject: Collection, Collection: CollectionAt{View: OneKind, Kind: "none"}}, {Subject: Collection, Collection: CollectionAt{View: OneObject, Object: "none"}},
		{Subject: Mechanisms, Mechanisms: MechanismsAt{View: -1}}, {Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: "none"}},
		{Subject: Timeline, Timeline: TimelineAt{View: far}}, {Subject: Timeline, Timeline: TimelineAt{View: OneMoment, TimesAt: atlas.TimesAt{Moment: "none"}}},
		{Subject: People, People: PeopleAt{View: far}}, {Subject: People, People: PeopleAt{View: OnePerson, Person: "none"}}, {Subject: People, People: PeopleAt{View: OneInstitution, Institution: "none"}},
		{Subject: Principles, Principles: PrinciplesAt{View: far}}, {Subject: Principles, Principles: PrinciplesAt{View: OnePrinciple, Principle: "none"}},
		{Subject: Laboratory, Laboratory: LaboratoryAt{View: far}},
	}
	for i := range bad {
		d := opened(bad[i])
		d.Return(0)
		p := d.Page()
		same(t, "its subject", p.Subject, bad[i].Subject)
		same(t, "its view", int(p.Collection.View)+int(p.Mechanisms.View)+int(p.Timeline.View)+int(p.People.View)+int(p.Principles.View)+int(p.Laboratory.View), 0)
	}
}

// FR-007: a bookmark that cannot be saved is said to be.
func TestABookmarkThatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Timeline)
	d.kept.Err = errors.New("the disk is full")
	same(t, "keeping", d.Keep(), atlas.NoteNotKept)
	same(t, "the log", d.log.Says("the disk is full"), true)
}

// FR-015: what is not found is said and stays as it was entered.
func TestNothingFound(t *testing.T) {
	t.Parallel()
	found := opened().Find("zzz")
	same(t, "what was entered", found.Typed, "zzz")
	same(t, "said", found.None != "", true)
}
