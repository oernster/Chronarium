package shot

import (
	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// mechanismsShots are the pages of this subject: all of them and the anchor escapement where the
// approved drawing has it, at its fifth stage.
func mechanismsShots(add adds, p *paint.Painter, d *application.Desk) {
	const toTheFifth = 4
	d.Show(application.Mechanisms)
	add("mechanisms", p.Mechanisms(d.Head(), d.TheMechanisms()))
	d.SeeMechanism("anchor_escapement")
	d.Move(toTheFifth)
	add("mechanism", p.Mechanism(d.Head(), d.TheMechanism(), ""))
}
