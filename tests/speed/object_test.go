package speed

import (
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// objectPages are an object's page, the one with the longest record, the objects side by side and
// those to pick from, each the first time it is shown.
func objectPages(d *application.Desk) []page {
	drawn := func(p *paint.Painter) atlas.Drawn { return afresh(p).Object(d.Head(), d.TheObject()) }
	return []page{
		{"object, the first time", func() { d.SeeObject("rijksmuseum-bk-16671") }, drawn},
		{"object with a long record, the first time", func() { d.SeeObject(longest(d)) }, drawn},
		{"compare, the first time", func() {
			for _, id := range []string{"rijksmuseum-bk-nm-7299", "rijksmuseum-bk-vbr-356", "the-metropolitan-museum-17-101-69a-c"} {
				d.SeeObject(id)
				d.StartCompare()
			}
		}, func(p *paint.Painter) atlas.Drawn {
			return afresh(p).Compare(d.Head(), d.TheCompare(application.NothingAsked))
		}},
		{"pick, the first time", func() { d.PickFor(0) }, func(p *paint.Painter) atlas.Drawn {
			return afresh(p).Pick(d.Head(), d.ThePick(), loop.LastLookedAt)
		}},
	}
}

// longest is the object with the longest record.
func longest(d *application.Desk) (id string) {
	most := 0
	for _, o := range d.Collection.Objects.All() {
		if n := len(o.Name + o.Maker + o.Materials + o.Size); n > most {
			most, id = n, o.ID
		}
	}
	return id
}
