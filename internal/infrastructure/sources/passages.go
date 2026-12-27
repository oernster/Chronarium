// Package sources is what the atlas has built in, by the sources it names. Only
// cmd/packchronarium uses it, never the app.
package sources

import (
	"fmt"
	"strings"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"

	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/infrastructure/packed"
)

// said gathers words by what each is of.
type said map[string]cited.Words

// add keeps some words of one thing.
func (s said) add(who string, some ...cited.Words) {
	for _, w := range some {
		s[fmt.Sprintf("%s, words %d", who, len(s)+1)] = w
	}
}

// told is add for words that may not be there.
func (s said) told(who string, w *cited.Words) {
	if w != nil {
		s.add(who, *w)
	}
}

// Words are all the sentences built in, by what each is of.
func Words(all packed.All) map[string]cited.Words {
	out := said{}
	for _, k := range all.Collection.Kinds.All() {
		out.add(k.ID, k.Words...)
		if k.First != nil {
			out.told(k.ID, k.First.Words)
		}
	}
	for _, o := range all.Collection.Objects.All() {
		out.told(o.ID, o.Words)
	}
	for _, m := range all.Mechanisms.All() {
		out.add(m.ID, m.Explains...)
		out.add(m.ID, m.Parts...)
		out.add(m.ID, m.Disputed...)
		for _, s := range m.Steps {
			out.add(m.ID, s.Words)
		}
		for _, t := range []*mechanisms.Told{m.Drives, m.Keeps, m.Counts} {
			if t != nil {
				out.add(m.ID, t.Words)
			}
		}
		for _, f := range m.Forms {
			out.add(m.ID, f.Explains...)
		}
	}
	for _, m := range all.Past.All() {
		out.add(m.ID, m.Words...)
		if m.Dates != nil {
			out.add(m.ID, m.Dates.First.Words, m.Dates.Second.Words)
		}
	}
	for _, p := range all.People.People.All() {
		out.add(p.ID, p.Words...)
		out.add(p.ID, p.Disputed...)
	}
	for _, i := range all.People.Institutions.All() {
		out.add(i.ID, i.Words...)
	}
	for _, p := range all.Principles.All() {
		out.add(p.ID, p.Words...)
	}
	for _, c := range all.Principles.Clocks {
		quoted := cited.Words{Sentences: []string{c.Quote}, From: c.From}
		if c.Sentence != "" {
			quoted.Sentences = append(quoted.Sentences, c.Sentence)
		}
		out.add(c.ID, quoted)
	}
	return out
}

// Passages are the sentences built in, by what each is of: those of Wikipedia's articles, then
// those of other pages.
func Passages(all packed.All) (articles map[string]passage.Passage, pages map[string]cited.Words) {
	articles, pages = map[string]passage.Passage{}, map[string]cited.Words{}
	for key, w := range Words(all) {
		if title, ok := strings.CutPrefix(w.From.Name, cited.FromWiki); ok {
			articles[key] = passage.Passage{Article: title, Revision: w.From.Revision, Sentences: w.Sentences}
		} else {
			pages[key] = w
		}
	}
	return articles, pages
}
