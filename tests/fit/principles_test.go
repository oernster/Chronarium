package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// FR-060: both pages of the list hold their names; every principle stands on one and has its place.
func TestThePrinciplesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Principles)
		held := map[int]bool{}
		r.EachPage("principles", func(page int) atlas.Drawn {
			d := r.p.Principles(r.Head(), r.ThePrinciples(), page)
			for at := range answering(d, paint.SeePrinciple) {
				held[at] = true
			}
			return d
		})
		if n := len(r.Desk.Principles.All()); len(held) != n {
			r.Errorf("%d of %d stand on a page", len(held), n)
		}
		for _, page := range r.ThePrinciples().Pages {
			for _, g := range page {
				r.Letters("a group", g.Name)
			}
		}
	})
}

// FR-061: the page of every principle holds its words, whatever comes of asking for its article, in
// letters the font has.
func TestEveryPrincipleFits(t *testing.T) {
	over(t, func(r rig) {
		for i, p := range r.Desk.Principles.All() {
			r.SeePrinciple(p.ID)
			page := r.ThePrinciple()
			r.Letters(p.ID, r.Head().Title+r.Head().Credit+atlas.Legible(strings.Join(page.Sentences, " "), atlas.Has(r.Fonts))+page.Read+page.Try)
			for _, w := range page.Told {
				if atlas.Legible(w.Words, atlas.Has(r.Fonts)) != w.Words {
					r.Errorf("%s: the font has not every letter of its words", p.ID)
				}
			}
			for _, says := range []string{"", atlaskit.Coming[i%len(atlaskit.Coming)]} {
				d := r.p.Principle(r.Head(), page, says)
				r.Fits(p.ID, d)
				if n := len(answering(d, paint.FollowPrinciple)); n != len(page.Also) {
					r.Errorf("%s: %d ways of %d", p.ID, n, len(page.Also))
				}
			}
		}
	})
}

// FR-063, FR-064: the chart holds its words with every clock told of in its turn.
func TestTheChartFits(t *testing.T) {
	over(t, func(r rig) {
		r.SeeAccuracy()
		for range r.TheAccuracy().Clocks {
			r.Move(1)
			page := r.TheAccuracy()
			r.Letters(page.Name, page.Name+page.Words+strings.Join(page.Notes, ""))
			r.Fits(page.Name, r.p.Accuracy(r.Head(), page))
		}
	})
}
