package main

import (
	"os"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/sourcekit"

	"chronarium/internal/infrastructure/packed"
	"chronarium/internal/infrastructure/sources"
)

const (
	aPage    = "https://example.com/clocks"
	aPicture = "https://example.com/watch.jpg"
)

// bench is a packer of a small list, written as the files of the data are. Each plant is a pair
// of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	shot := sourcekit.Photograph(t)
	has := sourcekit.Site{Article: shared.Page{Title: "Watch", Plain: "Awatchissmall."}, At: map[string]string{aPage: "<p>It loses a second a day.</p>", aPicture: shot}}
	list := strings.NewReplacer(append(plant, "SHOT", pinned.Sum([]byte(shot)))...).Replace(`[{"ID": "watch", "Name": "A watch", "Family": "spring",
"Words": {"Sentences": ["A watch is small."], "From": {"Name": "Wikipedia: Watch", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}},
"Picture": {"File": "Watch.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}},
{"ID": "clock", "Name": "A clock", "Family": "spring", "Words": {"Sentences": ["It loses a second a day."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}}]`)
	all, err := packed.Read(os.DirFS(sourcekit.Files(t, map[string]string{
		packed.ObjectsFile: list, packed.FamiliesFile: `[{"ID": "spring"}]`, packed.KindsFile: "[]", packed.MechanismsFile: "[]", packed.MomentsFile: "[]",
		packed.PeopleFile: "[]", packed.InstitutionsFile: "[]", packed.PrinciplesFile: "[]", packed.ClocksFile: "[]", packed.RecordFile: "{}", packed.LeapsFile: "{}",
	})))

	if err != nil {
		t.Fatal(err)
	}
	return packer{Holding: sourcekit.Holding(t, has), all: all}
}

// FR-004, FR-011: a good list passes each part, makes its photographs alone and writes its
// credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	sourcekit.Good{In: packed.Photographs, Key: "watch", Credit: "| A watch | "}.Passes(t, p.Holding, p.parts())
}

// Whatever its source does not have stops the part that checks it, with the name of what it is of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	sourcekit.Found(t, func(plant ...string) []shared.Part { return bench(t, plant...).parts() }, map[string]sourcekit.Fault{
		"a sentence":          {Part: "articles", Of: "watch", Plant: []string{"A watch is small.", "A watch is large."}},
		"a revision":          {Part: "articles", Of: "watch", Plant: []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {Part: "pages", Of: "clock", Plant: []string{"It loses a second a day.", "It loses a second a year."}},
		"a page":              {Part: "pages", Of: "nothing is at", Plant: []string{aPage, aPage + "2"}},
		"a picture's sum":     {Part: "photographs", Of: "watch", Plant: []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {Part: "photographs", Of: "watch", Plant: []string{"Public domain", "CC BY-NC 4.0"}},
	})
}

// FR-004, FR-011: the fonts have every letter of the words built in, so none is drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	held := atlaskit.Letters(t, "Su Song (蘇頌)")
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	for who, w := range sources.Words(all) {
		held(who, w.Sentences...)
		held(who, w.From.Name)
	}
	for _, o := range all.Collection.Objects.All() {
		held(o.ID, o.Name, o.Maker, o.Date, o.Place, o.Materials, o.Size, o.Museum, o.Number)
	}
	for _, k := range all.Collection.Kinds.All() {
		held(k.ID, append(k.Also, k.Name, k.Drives, k.Keeps)...)
	}
	for _, m := range all.Mechanisms.All() {
		held(m.ID, m.Name, m.Drawn)
	}
	for _, m := range all.Past.All() {
		held(m.ID, m.Label, m.Date, m.Place)
	}
	for _, p := range all.People.People.All() {
		held(p.ID, p.Name, p.Role, p.Life)
	}
	for _, i := range all.People.Institutions.All() {
		held(i.ID, i.Name, i.Place, i.Founded)
	}
	for _, p := range all.Principles.All() {
		held(p.ID, p.Title)
	}
	for _, c := range all.Principles.Clocks {
		held(c.ID, c.Name, c.Full, c.Date, c.Quote)
	}
	for _, s := range sources.Shots(all) {
		held(s.Key, s.Maker, s.Licence)
	}
}
