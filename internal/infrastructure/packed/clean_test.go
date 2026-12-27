package packed

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/testkit/atlaskit"

	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/domain/people"
)

// shared is where a photograph is that names no holder of its object.
const shared = "https://commons.wikimedia.org/"

// faultyPicture is what a photograph lacks to be passed on (FR-004); nothing where there is none.
func faultyPicture(p *cited.Picture) []string {
	if p == nil {
		return nil
	}
	return atlaskit.Unfit(*p)
}

// notices are the words that every page of an object has for what the records say it is: none
// for what is the thing itself, wherever it stands.
var notices = map[string]string{
	"original": "", "laboratory instrument": "", "original, monument in place": "", "prototype": "", "original experimental model": "",
	"replica": "Replica", "reconstruction": "Reconstruction", "reconstruction of an original": "Reconstruction", "patent model": "Model",
	"drawing from a manuscript": "Drawing", "drawing from a book": "Drawing",
}

// faultyObject is what is wrong with how an object is told (FR-026 to FR-028).
func faultyObject(o collection.Object) (wrong []string) {
	say := func(form string, of ...any) { wrong = append(wrong, fmt.Sprintf(form, of...)) }
	wrong = faultyPicture(o.Picture)
	if o.Name == "" || o.Region == "" || !strings.HasPrefix(o.Page, "http") || o.Museum == "" && !strings.HasPrefix(o.Page, shared) {
		say("its record is %q, %q, %q, %q", o.Name, o.Museum, o.Region, o.Page)
	}
	if o.Dated != (o.Year != 0) || o.Dated && o.Date == "" {
		say("its date is %q in %d", o.Date, o.Year)
	}
	if word, known := notices[o.Is]; !known || o.Notice != word {
		say("it is %q and says %q", o.Is, o.Notice)
	}
	if o.Strong && o.Picture == nil {
		say("a strong photograph of nothing")
	}
	for _, s := range []string{o.Name, o.Maker, o.Date, o.Place, o.Materials, o.Size} {
		if atlaskit.Untidy(s) {
			say("a box says %q", s)
		}
	}
	if o.Words != nil {
		wrong = append(wrong, atlaskit.Faults(*o.Words)...)
	}
	return wrong
}

// FR-004, FR-005, FR-011, FR-026, FR-027, FR-028: every object is told and credited as it
// should be.
func TestTheObjectsAreClean(t *testing.T) {
	t.Parallel()
	said := map[string]bool{}
	for _, o := range load(t).Collection.Objects.All() {
		for _, w := range faultyObject(o) {
			t.Errorf("%s: %s", o.ID, w)
		}
		said[o.Notice] = true
	}
	for _, n := range notices {
		if !said[n] {
			t.Errorf("none is a %s", n)
		}
	}
}

// each does something with every group of words of a thing.
func each(who string, of []cited.Words, do func(string, cited.Words)) {
	for _, w := range of {
		do(who, w)
	}
}

// FR-021, FR-030, FR-042, FR-050, FR-060: whatever has a page has something told on it, in
// whole sentences with their source; a portrait is credited and says what it is.
func TestTheRestIsClean(t *testing.T) {
	t.Parallel()
	all := load(t)
	check := func(who string, w cited.Words) {
		for _, f := range atlaskit.Faults(w) {
			t.Errorf("%s: %s in %q", who, f, w.Sentences)
		}
	}
	told := func(who string, of []cited.Words) {
		if len(of) == 0 {
			t.Errorf("%s: nothing is told of it", who)
		}
		each(who, of, check)
	}
	for _, k := range all.Collection.Kinds.All() {
		told(k.ID, k.Words)
		if k.First != nil && k.First.Words != nil {
			check(k.ID, *k.First.Words)
		}
	}
	for _, m := range all.Mechanisms.All() {
		told(m.ID, m.Explains)
		each(m.ID, m.Parts, check)
		each(m.ID, m.Disputed, check)
		for _, s := range m.Steps {
			check(m.ID, s.Words)
		}
		for _, of := range []*mechanisms.Told{m.Drives, m.Keeps, m.Counts} {
			if of != nil {
				check(m.ID, of.Words)
			}
		}
	}
	for _, m := range all.Past.All() {
		told(m.ID, m.Words)
	}
	for _, p := range all.People.People.All() {
		told(p.ID, p.Words)
		each(p.ID, p.Disputed, check)
		if p.Portrait != nil {
			for _, f := range faultyPicture(&p.Portrait.Picture) {
				t.Errorf("%s: %s", p.ID, f)
			}
			if of := p.Portrait.Of; of != "" && of != people.ImaginedLater {
				t.Errorf("%s: the portrait is %q", p.ID, of)
			}
		}
	}
	for _, i := range all.People.Institutions.All() {
		told(i.ID, i.Words)
	}
	for _, p := range all.Principles.All() {
		told(p.ID, p.Words)
	}
}

// FR-022, FR-030, FR-044: a kind with no object is there to be told of; each job has a
// mechanism; of what is invented, made, patented and adopted each has a moment.
func TestEachPartHasWhatItsPageShows(t *testing.T) {
	t.Parallel()
	all := load(t)
	none := 0
	for _, k := range all.Collection.Kinds.All() {
		if len(all.Collection.OfKind(k.ID)) == 0 {
			none++
		}
	}
	if none == 0 {
		t.Error("every kind has an object: FR-022 is about none")
	}
	for j := range mechanisms.Jobs {
		if len(all.Mechanisms.Doing(j)) == 0 {
			t.Errorf("no mechanism is one of %q", j)
		}
	}
	hows := map[string]bool{}
	for _, m := range all.Past.All() {
		hows[m.How] = true
	}
	for _, h := range []string{"invented", "made", "patented", "adopted"} {
		if !hows[h] {
			t.Errorf("nothing was %s", h)
		}
	}
}

// Each fault is found where it is planted.
func TestAFaultInTheListsIsFound(t *testing.T) {
	t.Parallel()
	good := *load(t).Collection.Objects.One("the-walters-art-museum-58-17")
	if wrong := faultyObject(good); len(wrong) != 0 || good.Picture == nil || good.Words == nil {
		t.Fatalf("the watch has a fault to begin with: %q", wrong)
	}
	picture := func(change func(*cited.Picture)) func(*collection.Object) {
		return func(o *collection.Object) {
			p := *o.Picture
			change(&p)
			o.Picture = &p
		}
	}
	maker := func(name string) func(*collection.Object) {
		return picture(func(p *cited.Picture) { p.Maker = name })
	}
	words := func(change func(*cited.Words)) func(*collection.Object) {
		return func(o *collection.Object) {
			w := *o.Words
			change(&w)
			o.Words = &w
		}
	}
	said := func(s string) func(*collection.Object) {
		return words(func(w *cited.Words) { w.Sentences = []string{s} })
	}
	for name, plant := range map[string]func(*collection.Object){
		"no maker": maker(""), "a signature": maker("Somebody (talk) 10:00, 1 May 2007 (UTC)"), "an entity": maker("A &amp; B"), "a comma": maker("Somebody ,"),
		"no sum":        picture(func(p *cited.Picture) { p.Sum = "" }),
		"no copy":       picture(func(p *cited.Picture) { p.Copy = "" }),
		"no page":       picture(func(p *cited.Picture) { p.Address = "" }),
		"no licence":    picture(func(p *cited.Picture) { p.Licence = "CC0"; p.LicenceAddress = "" }),
		"no museum":     func(o *collection.Object) { o.Museum = "" },
		"no date":       func(o *collection.Object) { o.Year = 0 },
		"a replica":     func(o *collection.Object) { o.Is = "replica" },
		"a word alone":  func(o *collection.Object) { o.Notice = "Replica" },
		"no photograph": func(o *collection.Object) { o.Picture = nil },
		"a stray mark":  func(o *collection.Object) { o.Materials = "brass;; steel" },
		"half a line":   said("It is made of"),
		"a reference":   said("It is old [4]."),
		"a link":        said("See https://example.com."),
		"a site":        said("See www.example.com."),
		"a page's mark": said("It is <i>old</i>."),
		"a long dash":   said("It is old" + "\u2014" + "very old."),
		"on show":       said("It is currently on display."),
		"nothing":       words(func(w *cited.Words) { w.Sentences = nil }),
		"no source":     words(func(w *cited.Words) { w.From.Name = "" }),
		"no terms":      words(func(w *cited.Words) { w.From.Licence = "" }),
		"no revision":   words(func(w *cited.Words) { w.From.Name = cited.FromWiki + "Watch" }),
		"no address":    words(func(w *cited.Words) { w.From.Address = "" }),
	} {
		bad := good
		plant(&bad)
		if len(faultyObject(bad)) == 0 {
			t.Errorf("%s goes unseen", name)
		}
	}
}

// email is the address of a person.
var email = regexp.MustCompile(`[\w.+-]+@[\w-]+\.\w+`)

// The words built in have no email address of anybody.
func TestNoEmailIsBuiltIn(t *testing.T) {
	t.Parallel()
	if !email.MatchString("write to somebody@example.com") {
		t.Error("an address goes unseen")
	}
	names, err := fs.Glob(files, under+"/*.json")
	if err != nil || len(names) == 0 {
		t.Fatal(names, err)
	}
	for _, name := range names {
		raw, err := files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if found := email.FindString(string(raw)); found != "" {
			t.Errorf("%s has %q", name, found)
		}
	}
}
