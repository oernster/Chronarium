package shot

import (
	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// peopleShots are the pages of this subject: the page of the list with the last of the people
// over the first institutions, a person and an institution.
func peopleShots(add adds, p *paint.Painter, d *application.Desk) {
	const third = 2
	d.Show(application.People)
	add("people", p.People(d.Head(), d.ThePeople(), third))
	d.SeePerson("harrison")
	add("person", p.Person(d.Head(), d.ThePerson(), ""))
	d.SeeInstitution("greenwich")
	add("institution", p.Institution(d.Head(), d.TheInstitution(), ""))
}
