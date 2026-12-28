package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/infrastructure/packed"
	"chronarium/internal/infrastructure/sources"
)

const (
	aPage    = "https://example.com/clocks"
	aPicture = "https://example.com/watch.jpg"
)

// site holds an article at revision 7 with what is at each address.
type site map[string]string

// Page answers shared.Pages.
func (site) Page(_ context.Context, revision int64) (shared.Page, error) {
	if revision != 7 {
		return shared.Page{}, errors.New("no such revision")
	}
	return shared.Page{Title: "Watch", Plain: "Awatchissmall."}, nil
}

// Bytes answers shared.Bytes.
func (s site) Bytes(_ context.Context, link string) ([]byte, error) {
	if body, ok := s[link]; ok {
		return []byte(body), nil
	}
	return nil, errors.New("nothing is at " + link)
}

// bench is a packer of a small list, written as the files of the data are. Each plant is a pair
// of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	var shot bytes.Buffer
	if err := jpeg.Encode(&shot, image.NewRGBA(image.Rect(0, 0, 30, 20)), nil); err != nil {
		t.Fatal(err)
	}
	has := site{aPage: "<p>It loses a second a day.</p>", aPicture: shot.String()}
	list := strings.NewReplacer(append(plant, "SHOT", pinned.Sum(shot.Bytes()))...).Replace(`[{"ID": "watch", "Name": "A watch", "Family": "spring",
"Words": {"Sentences": ["A watch is small."], "From": {"Name": "Wikipedia: Watch", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}},
"Picture": {"File": "Watch.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}},
{"ID": "clock", "Name": "A clock", "Family": "spring", "Words": {"Sentences": ["It loses a second a day."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}}]`)
	in := t.TempDir()
	for name, body := range map[string]string{
		packed.ObjectsFile: list, packed.FamiliesFile: `[{"ID": "spring"}]`, packed.KindsFile: "[]", packed.MechanismsFile: "[]", packed.MomentsFile: "[]",
		packed.PeopleFile: "[]", packed.InstitutionsFile: "[]", packed.PrinciplesFile: "[]", packed.ClocksFile: "[]", packed.RecordFile: "{}", packed.LeapsFile: "{}",
	} {
		if err := os.WriteFile(filepath.Join(in, name), []byte(body), readable); err != nil {
			t.Fatal(err)
		}
	}
	all, err := packed.Read(os.DirFS(in))
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	return packer{all: all, wiki: has, from: has, folder: out, credits: filepath.Join(out, "SOURCES.md")}
}

// FR-004, FR-011: a good list passes each part, makes its photographs alone and writes its
// credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	stale := filepath.Join(p.folder, packed.Photographs, "gone.jpg")
	if err := errors.Join(os.MkdirAll(filepath.Dir(stale), 0o755), os.WriteFile(stale, nil, readable)); err != nil {
		t.Fatal(err)
	}
	if err := p.run(context.Background(), ""); err != nil {
		t.Error(err)
	}
	there, err := os.ReadDir(filepath.Dir(stale))
	if err != nil || len(there) != 2 || there[0].Name() != "watch-small.jpg" || there[1].Name() != "watch.jpg" {
		t.Errorf("the photographs are %v, %v", there, err)
	}
	if text, err := os.ReadFile(p.credits); err != nil || !strings.Contains(string(text), "| A watch | ") {
		t.Errorf("the credits are not written: %v", err)
	}
}

// Whatever its source does not have stops the part that checks it, with the name of what it is of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		part, of string
		plant    []string
	}{
		"a sentence":          {"articles", "watch", []string{"A watch is small.", "A watch is large."}},
		"a revision":          {"articles", "watch", []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {"pages", "clock", []string{"It loses a second a day.", "It loses a second a year."}},
		"a page":              {"pages", "nothing is at", []string{aPage, aPage + "2"}},
		"a picture's sum":     {"photographs", "watch", []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {"photographs", "watch", []string{"Public domain", "CC BY-NC 4.0"}},
	} {
		if err := bench(t, c.plant...).run(context.Background(), c.part); err == nil || !strings.Contains(err.Error(), c.of) || !strings.HasPrefix(err.Error(), c.part) {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
	if err := bench(t).run(context.Background(), "none"); err == nil || !strings.Contains(err.Error(), "photographs") {
		t.Errorf("a part that is none is answered with %v", err)
	}
}

// FR-004, FR-011: the fonts have every letter of the words built in, so none is drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	has := atlas.Has(fonts)
	lacks := func(words string) bool { return strings.ContainsFunc(words, func(r rune) bool { return !has(r) }) }
	if !lacks("Su Song (蘇頌)") {
		t.Error("a letter no font has goes unseen")
	}
	all, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	held := func(who string, words ...string) {
		for _, w := range words {
			if lacks(w) {
				t.Errorf("%s: %q cannot be drawn", who, w)
			}
		}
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
