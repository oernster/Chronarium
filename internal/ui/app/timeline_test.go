package app

import (
	"fmt"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/domain/past"
	"chronarium/internal/ui/paint"
	"chronarium/testkit"
)

func (p drawn) Timeline(h worded.Head, of application.TimelinePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Timeline(h, of, page), "timeline: %d moments, page %d, by event %t", len(of.Rows), page, of.ByEvent)
}

func (p drawn) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Moment(h, of, says), "moment: %s", h.Title)
}

// momentAt is the place of a moment among them all.
func momentAt(id string) int { return testkit.Sources().Past.Place(id) }

// momentsOf are the moments of a part of the world, in their order.
func momentsOf(region string) (out []past.Moment) {
	for _, m := range testkit.Sources().Past.All() {
		if m.Region == region {
			out = append(out, m)
		}
	}
	return out
}

// FR-001, FR-008, FR-040, FR-041: the subject opens from its tile and turns its pages; a tap on a
// line lists its moments, which stay when the tablet is turned; the arrows of a moment go round
// those listed; a second tap on the line lists them all.
func TestTheTimelineOpens(t *testing.T) {
	t.Parallel()
	const part = "Africa"
	line, some, all := slices.Index(past.Regions, part), momentsOf(part), len(testkit.Sources().Past.All())
	every, few := fmt.Sprintf("timeline: %d moments, ", all), fmt.Sprintf("timeline: %d moments, ", len(some))
	r := opened(t, application.Timeline)
	r.Sees(every + "page 0, by event false")
	r.Does(atlas.Turn, 1)
	r.Sees(every + "page 1, ")
	r.Does(paint.ChooseLine, line)
	r.Sees(few)
	r.Screen.Turn(t, surface.Landscape)
	r.Sees(few)
	r.Does(paint.SeeMoment, momentAt(some[0].ID))
	r.Sees("moment: " + some[0].Label)
	r.Does(atlas.Move, -1)
	r.Sees("moment: " + some[len(some)-1].Label)
	r.Does(atlas.Move, 1)
	r.Sees("moment: " + some[0].Label)
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees(fmt.Sprintf("timeline: %d moments, ", len(some)))
	r.Does(paint.ChooseLine, line)
	r.Sees(every)
	r.Does(paint.LayOut, paint.ByEvent)
	r.Sees(every, "by event true")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-041: the list stays at the dates it was turned to when its lines change.
func TestTheDatesStayWhenTheLinesChange(t *testing.T) {
	t.Parallel()
	const europe = 0
	r := opened(t, application.Timeline)
	r.DatesStay(paint.SeeMoment,
		atlaskit.Retimed{Act: paint.LayOut, At: paint.ByEvent, All: true, Say: "by event true"}, atlaskit.Retimed{Act: paint.LayOut, At: 0, All: true, Say: "by event false"},
		atlaskit.Retimed{Act: paint.ChooseLine, At: europe, Say: "timeline: "}, atlaskit.Retimed{Act: paint.ChooseLine, At: europe, All: true, Say: "timeline: "},
	)
}

// FR-042: Su Song's tower leads to Su Song by a tap.
func TestAMomentLeadsOn(t *testing.T) {
	t.Parallel()
	const part, id = "East Asia", "clock-tower-of-su-song"
	some := momentsOf(part)
	r := opened(t, application.Timeline)
	r.Sees("timeline: ")
	r.Does(paint.ChooseLine, slices.Index(past.Regions, part))
	r.Sees(fmt.Sprintf("timeline: %d moments, ", len(some)))
	r.Does(paint.SeeMoment, momentAt(some[0].ID))
	for _, m := range some {
		r.Sees("moment: " + m.Label)
		if m.ID == id {
			break
		}
		r.Does(atlas.Move, 1)
	}
	const suSong = 0
	r.Does(paint.FollowMoment, suSong)
	r.Sees("person: su-song")
}
