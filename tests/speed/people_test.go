package speed

import (
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// peoplePages are the list of the people, a person and the institution that holds the most, each
// the first time it is shown.
func peoplePages(d *application.Desk) []page {
	const second = 1 // the page of the list with the most portraits
	return []page{
		{"people, the first time", func() { d.Show(application.People) }, func(p *paint.Painter) atlas.Drawn { return afresh(p).People(d.Head(), d.ThePeople(), second) }},
		{"person, the first time", func() { d.SeePerson("harrison") }, func(p *paint.Painter) atlas.Drawn { return afresh(p).Person(d.Head(), d.ThePerson(), "") }},
		{"institution, the first time", func() { d.SeeInstitution("nist") }, func(p *paint.Painter) atlas.Drawn {
			return afresh(p).Institution(d.Head(), d.TheInstitution(), "")
		}},
	}
}
