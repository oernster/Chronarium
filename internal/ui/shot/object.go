package shot

import (
	"remarkablepro-common/ui/atlas/loop"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// shown is the object of the pictures: the one the approved drawings show.
const shown = "rijksmuseum-bk-16671"

// beside are the objects side by side in them, as drawn.
var beside = []string{"rijksmuseum-bk-nm-7299", "rijksmuseum-bk-vbr-356", "the-metropolitan-museum-17-101-69a-c"}

// objectShots are an object's page, the objects side by side and those to pick from.
func objectShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeeObject(shown)
	add("object", p.Object(d.Head(), d.TheObject()))
	for _, id := range beside {
		d.SeeObject(id)
		d.StartCompare()
	}
	add("compare", p.Compare(d.Head(), d.TheCompare(application.NothingAsked)))
	d.TakeOut(1)
	d.PickFor(application.MostBeside)
	add("pick", p.Pick(d.Head(), d.ThePick(), loop.LastLookedAt))
}
