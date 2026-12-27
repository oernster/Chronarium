package shot

import (
	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// principlesShots are the pages of this subject: both pages of the list, the pendulum, a principle
// with its small drawing large and how well clocks keep time.
func principlesShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Principles)
	add("principles", p.Principles(d.Head(), d.ThePrinciples(), 0))
	add("principles-more", p.Principles(d.Head(), d.ThePrinciples(), 1))
	d.SeePrinciple("pendulum")
	add("principle", p.Principle(d.Head(), d.ThePrinciple(), ""))
	d.SeePrinciple("nuclear-clock")
	add("principle-small", p.Principle(d.Head(), d.ThePrinciple(), ""))
	d.SeeAccuracy()
	add("accuracy", p.Accuracy(d.Head(), d.TheAccuracy()))
}
