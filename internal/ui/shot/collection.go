package shot

import (
	"slices"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

// drawnChoice are the choices of the approved drawing, by their names under each heading.
var drawnChoice = [application.Parts][]string{
	application.ByFamily: {"Pendulum", "Spring-driven"}, application.ByRegion: {"Western Europe"},
	application.ByCentury: {"17th", "18th"}, application.ByMuseum: {"J. Paul Getty Museum", "Rijksmuseum"},
}

// chooses takes choices by their names; those that were taken it leaves out.
func chooses(d *application.Desk, of [application.Parts][]string) {
	for part, names := range of {
		for _, o := range d.TheChoices().Of[part] {
			if slices.Contains(names, o.Name) {
				d.Choose(application.Part(part), o.At)
			}
		}
	}
}

// collectionShots are the pages of this subject as their drawings have them, then those that say
// what is not there.
func collectionShots(add adds, p *paint.Painter, d *application.Desk) {
	const each = 12 // objects on a page
	d.Show(application.Collection)
	add("collection", p.Collection(d.Head(), d.TheCollection()))
	d.SeeFamily("flow")
	add("family", p.Family(d.Head(), d.TheFamily()))
	d.SeeKind("longcase")
	add("kind", p.Kind(d.Head(), d.TheKind(), ""))
	d.SeeKind("tourbillon")
	add("kind-no-object", p.Kind(d.Head(), d.TheKind(), ""))
	d.SeeObjects(application.EveryObject)
	replica := slices.IndexFunc(d.TheObjects().Of, func(c application.ObjectCard) bool { return c.Notice == "Replica" })
	add("objects", p.Objects(d.Head(), d.TheObjects(), replica/each))
	where := p.Geometry().Collection.Where
	rooms := application.WhereRooms{World: where.World.Size(), Europe: where.Europe.Size()}
	d.SeeWhere(false)
	add("where-made", p.Where(d.Head(), d.TheWhere(rooms), 0))
	d.SeeLandAt(0)
	add("where-made-country", p.Where(d.Head(), d.TheWhere(rooms), 0))
	d.SeeWhere(true)
	add("where-made-off", p.Where(d.Head(), d.TheWhere(rooms), 0))
	d.StartChoosing()
	chooses(d, drawnChoice)
	add("choose", p.ChooseObjects(d.Head(), d.TheChoices(), 0))
	add("choose-museums", p.ChooseObjects(d.Head(), d.TheChoices(), 1))
	d.SeeObjects(application.TheChosen)
	add("objects-chosen", p.Objects(d.Head(), d.TheObjects(), 0))
	d.ClearChoices()
	chooses(d, [application.Parts][]string{application.ByFamily: {"Atomic"}, application.ByCentury: {"15th"}})
	add("objects-none", p.Objects(d.Head(), d.TheObjects(), 0))
	d.ClearChoices()
}
