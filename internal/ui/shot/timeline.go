package shot

import (
	"remarkablepro-common/ui/atlas/loop"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// timelineShots are the pages of this subject: the moments about the pendulum clock by place, all
// of them by event and the tower of Su Song.
func timelineShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeeMoment("pendulum-clock")
	d.First()
	add("timeline", p.Timeline(d.Head(), d.TheTimeline(), loop.LastLookedAt))
	d.LayOut(true)
	add("timeline-events", p.Timeline(d.Head(), d.TheTimeline(), loop.LastLookedAt))
	d.LayOut(false)
	d.SeeMoment("clock-tower-of-su-song")
	add("moment", p.Moment(d.Head(), d.TheMoment(), ""))
}
