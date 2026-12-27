package sources

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/sources"

	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/domain/past"
	"chronarium/internal/domain/people"
	"chronarium/internal/domain/principles"
	"chronarium/internal/infrastructure/packed"
)

// built is a small atlas with one of each. Every place a sentence may stand has one, by its
// number.
func built() packed.All {
	wiki := func(sentence string) cited.Words {
		return cited.Words{Sentences: []string{sentence}, From: cited.Source{Name: cited.FromWiki + "Clock", Address: "https://en.wikipedia.org/w/index.php?oldid=7", Licence: "CC BY-SA 4.0", Revision: 7}}
	}
	page := func(sentence string) cited.Words {
		return cited.Words{Sentences: []string{sentence}, From: cited.Source{Name: "NIST", Address: "https://www.nist.gov/clocks", Licence: "Public domain"}}
	}
	shot := cited.Picture{File: "A|b.jpg", Address: "https://commons.wikimedia.org/wiki/File:A", Maker: "Somebody", Licence: "CC0", LicenceAddress: "https://creativecommons.org/publicdomain/zero/1.0/"}
	free := shot
	free.Licence, free.LicenceAddress = "Public domain", ""
	one, two := wiki("1."), page("2.")
	return packed.All{
		Collection: collection.New(nil, []collection.Kind{{ID: "sundial", Words: []cited.Words{wiki("3.")}, First: &collection.First{Words: &one}}, {ID: "ball", Name: "Time ball", Shows: "a tower", Picture: &shot}},
			[]collection.Object{{ID: "watch", Name: "A watch", Words: &two, Picture: &shot}, {ID: "dial", Name: "A dial"}}),
		Mechanisms: mechanisms.New([]mechanisms.Mechanism{{
			ID: "anchor", Explains: []cited.Words{wiki("4.")}, Parts: []cited.Words{wiki("5.")}, Steps: []mechanisms.Step{{Words: wiki("6.")}}, Drives: &mechanisms.Told{Words: wiki("7.")},
			Keeps: &mechanisms.Told{Words: wiki("8.")}, Counts: &mechanisms.Told{Words: wiki("9.")}, Disputed: []cited.Words{wiki("10.")}, Forms: []mechanisms.Form{{Explains: []cited.Words{wiki("11.")}}},
		}}, nil),
		Past: past.New([]past.Moment{{ID: "first", Words: []cited.Words{wiki("12.")}, Dates: &past.Two{First: past.Dated{Words: wiki("13.")}, Second: past.Dated{Words: wiki("14.")}}}}),
		People: people.New([]people.Person{{ID: "huygens", Name: "Huygens", Words: []cited.Words{wiki("15.")}, Disputed: []cited.Words{wiki("16.")}, Portrait: &people.Portrait{Picture: free, Part: &[4]int{1, 2, 3, 4}}}, {ID: "nobody", Name: "Nobody"}},
			[]people.Institution{{ID: "bipm", Words: []cited.Words{wiki("17.")}}}),
		Principles: principles.New([]principles.Principle{{ID: "swing", Words: []cited.Words{wiki("18.")}}}, []principles.Clock{{ID: "nist", Sentence: "19.", From: page("").From}, {ID: "quoted", Quote: "a second a day", From: page("").From}}),
	}
}

// FR-011: every sentence built in is one that is checked, wherever it stands.
func TestEverythingBuiltInIsChecked(t *testing.T) {
	t.Parallel()
	articles, pages := Passages(built())
	const every, ofPages = 19, 2
	quoted := 0
	for _, w := range pages {
		quoted += len(w.Sentences)
	}
	if n := sources.Sentences(articles); n != every-ofPages || quoted < ofPages {
		t.Errorf("%d sentences of articles and %d of pages: %v", n, quoted, pages)
	}
	for who, p := range articles {
		if p.Article != "Clock" || p.Revision != 7 {
			t.Errorf("%s is held to %v", who, p)
		}
	}
}

// FR-004, FR-020, FR-051: every photograph is made, a portrait cut where it says so; the credits
// name each with its maker and licence, then every article and page.
func TestTheCreditsNameEverySource(t *testing.T) {
	t.Parallel()
	shots := Shots(built())
	if len(shots) != 3 || shots[0].Key != "watch" || !shots[0].Part.Empty() || shots[1].Key != "kind-ball" || shots[2].Part != image.Rect(1, 2, 3, 4) {
		t.Errorf("the photographs are %v", shots)
	}
	text := Credits(built())
	for _, want := range []string{
		`| A watch | [A\|b.jpg](https://commons.wikimedia.org/wiki/File:A) | Somebody | [CC0](https://creativecommons.org/publicdomain/zero/1.0/) |`,
		"| Time ball: a tower |", "| Huygens |", "| Public domain, cropped |", "- [Clock](https://en.wikipedia.org/w/index.php?oldid=7)\n", "| [NIST](https://www.nist.gov/clocks) | Public domain |", "Britten",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the credits lack %q", want)
		}
	}
	if strings.Contains(text, "| A dial") || strings.Contains(text, "| Nobody") || strings.Count(text, "[NIST](") != 1 {
		t.Error("a source is named twice or something with no photograph is listed")
	}
}
