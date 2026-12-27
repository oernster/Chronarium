package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
	"chronarium/testkit"
)

func (p drawn) Principles(h worded.Head, of application.PrinciplesPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Principles(h, of, page), "principles: page %d", page)
}

func (p drawn) Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Principle(h, of, says), "principle: %s", of.ID)
}

func (p drawn) Accuracy(h worded.Head, of application.AccuracyPage) atlas.Drawn {
	return p.Said(p.Painter.Accuracy(h, of), "accuracy: %s", of.Name)
}

// principleAt is the place of a principle among them all.
func principleAt(id string) int { return testkit.Sources().Principles.Place(id) }

// FR-001, FR-008, FR-060: the subject opens from its tile, turns its pages and turns with the
// tablet; a principle opens at a tap, its arrows go on and its list comes back.
func TestThePrinciplesOpen(t *testing.T) {
	t.Parallel()
	all := testkit.Sources().Principles.All()
	r := opened(t, application.Principles)
	r.Sees("principles: page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("principles: page 1")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("principles: page 1")
	at := principleAt("utc")
	r.Does(paint.SeePrinciple, at)
	r.Sees("principle: utc")
	r.Does(atlas.Move, 1)
	r.Sees("principle: " + all[(at+1)%len(all)].ID)
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("principles: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-061: the pendulum leads to its experiment and by a name under it to another page.
func TestAPrincipleLeadsOn(t *testing.T) {
	t.Parallel()
	const kind = 0
	for act, want := range map[atlas.Act]string{paint.TryIt: "pendulum: ", paint.FollowPrinciple: "kind: pendulum"} {
		r := opened(t, application.Principles)
		r.Sees("principles: ")
		r.Does(paint.SeePrinciple, principleAt("pendulum"))
		r.Sees("principle: pendulum")
		r.Does(act, kind)
		r.Sees(want)
	}
}

// FR-063: the chart opens from the list; its arrows step the clock told of and its two buttons
// lead to what accurate and stable mean and to longitude.
func TestTheChartOpens(t *testing.T) {
	t.Parallel()
	for act, want := range map[atlas.Act]string{paint.SeeStable: "principle: accuracy-stability", paint.SeeLongitude: "longitude: "} {
		r := opened(t, application.Principles)
		r.Sees("principles: ")
		r.Does(paint.SeeAccuracy, 0)
		r.Sees("accuracy: Harrison's marine chronometer")
		r.Does(atlas.Move, 1)
		r.Sees("accuracy: ")
		r.Does(atlas.Move, -1)
		r.Sees("accuracy: Harrison's marine chronometer")
		r.Does(act, 0)
		r.Sees(want)
	}
}
