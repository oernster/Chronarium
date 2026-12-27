package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// answering are the places on a page that ask for something, by which one.
func answering(d atlas.Drawn, act atlas.Act) map[int]bool {
	out := map[int]bool{}
	for _, s := range d.Spots {
		if s.Act == act {
			out[s.At] = true
		}
	}
	return out
}

// FR-040, FR-041: every page of the list holds its words, for all of it and for every part of the
// world and every sort of event; every moment stands on a page of each and every line answers a tap.
func TestTheTimelineFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Timeline)
		held := map[int]int{}
		pages := func(what string) {
			r.EachPage(what, func(page int) atlas.Drawn {
				of := r.p.Timeline(r.Head(), r.TheTimeline(), page)
				for at := range answering(of, paint.SeeMoment) {
					held[at]++
				}
				if n := len(answering(of, paint.ChooseLine)); n != len(r.TheTimeline().Lines) {
					r.Errorf("%s: %d lines answer", what, n)
				}
				return of
			})
		}
		for _, byEvent := range []bool{false, true} {
			r.LayOut(byEvent)
			pages("every moment")
			for i, l := range r.TheTimeline().Lines {
				r.ChooseLine(i)
				pages(l.Name)
			}
		}
		const lists = 4 // by place and by event, all of them and those of one line
		for i, m := range r.Past.All() {
			if held[i] != lists {
				r.Errorf("%s stands on %d pages", m.ID, held[i])
			}
		}
	})
}

// FR-042, FR-043: every moment's page holds its words, whatever comes of asking for its article,
// in letters the font has.
func TestEveryMomentFits(t *testing.T) {
	over(t, func(r rig) {
		for i, m := range r.Past.All() {
			r.SeeMoment(m.ID)
			page := r.TheMoment()
			for _, w := range page.Told {
				r.Letters(m.ID, w.Date+w.Words+strings.Join(w.From, ""))
			}
			r.Letters(m.ID, r.Head().Title+r.Head().Credit+page.Date+page.Place+page.How+page.Caption+page.Read+page.Over)
			for _, says := range []string{"", atlaskit.Coming[i%len(atlaskit.Coming)]} {
				d := r.p.Moment(r.Head(), page, says)
				r.Fits(m.ID, d)
				if n := len(answering(d, paint.FollowMoment)); n != len(page.Also) {
					r.Errorf("%s: %d ways of %d", m.ID, n, len(page.Also))
				}
			}
		}
	})
}
