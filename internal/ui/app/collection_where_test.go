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

func (p drawn) Where(h worded.Head, of application.WherePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Where(h, of, page), "where: %s, page %d", of.Title, page)
}

// FR-008, FR-083: the maps open from the collection; a country opens from the list and from a
// map, an object from the list of its country; each turns with the tablet and leads back.
func TestWhereOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.Sees("collection: ")
	r.Does(paint.ToWhere, 0)
	r.Sees("where: Countries: 17, page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("where: Countries: 17, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("where: Countries: 17, page 1")
	r.Does(atlas.Turn, 0)
	r.Sees("where: Countries: 17, page 0")
	r.Does(paint.CollectionLand, 0)
	r.Sees("where: France: 20, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("where: France: 20, page 1")
	r.Does(paint.ToWhere, 1)
	r.Sees("where: Not on the map: 156, page 0")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("collection: ")
	r.Does(paint.ToWhere, 0)
	r.Sees("where: Countries: 17, page 0")
	r.Does(paint.CollectionMap, paint.TheWorld) // in its middle lies Africa, where nothing was made
	r.Sees("where: Countries: 17, page 0")
	r.Does(paint.CollectionMap, paint.TheEurope) // in its middle lies Hungary
	r.Sees("where: Countries: 17, page 0")
}

// FR-083: an object opened beside the maps leads back to the page of the list it is on.
func TestAnObjectLeadsBackToTheMaps(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.Sees("collection: ")
	r.Does(paint.ToWhere, 0)
	r.Sees("where: Countries: 17")
	r.Does(paint.CollectionLand, 0)
	r.Sees("where: France: 20, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("where: France: 20, page 1")
	all := testkit.Sources().Collection
	made := all.MadeIn("FR")
	late := all.Objects.Place(made[len(made)/2].ID) // on the second page
	r.Does(paint.CollectionMade, late)
	r.Sees("object: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("where: France: 20, page -1")
	r.Box(paint.CollectionMade, late)
}
