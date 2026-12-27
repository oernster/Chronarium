package app

import (
	"errors"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/reader"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
	"chronarium/testkit"
)

func (p drawn) Collection(h worded.Head, of application.CollectionPage) atlas.Drawn {
	return p.Said(p.Painter.Collection(h, of), "collection: %s", of.Kinds)
}

func (p drawn) Family(h worded.Head, of application.FamilyPage) atlas.Drawn {
	return p.Said(p.Painter.Family(h, of), "family: %s", of.ID)
}

func (p drawn) Kind(h worded.Head, of application.KindPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Kind(h, of, says), "kind: %s. %s", of.ID, says)
}

func (p drawn) Objects(h worded.Head, of application.ObjectsPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Objects(h, of, page), "objects: %d, page %d. %s%s", len(of.Of), page, of.Said, of.None)
}

func (p drawn) ChooseObjects(h worded.Head, of application.ChoosePage, page int) atlas.Drawn {
	return p.Said(p.Painter.ChooseObjects(h, of, page), "choose: %s, page %d", of.Show, page)
}

// Where some of them stand among those of their sort.
func family(id string) int { return testkit.Sources().Collection.Families.Place(id) }
func kind(id string) int   { return testkit.Sources().Collection.Kinds.Place(id) }

// FR-001, FR-008, FR-020, FR-021: the subject opens from its tile and leads to a family, to a
// kind and back; each turns with the tablet and stays itself.
func TestCollectionOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	both := func(says string) {
		t.Helper()
		r.Sees(says)
		r.Screen.Turn(t, surface.Landscape)
		r.Sees(says)
		r.Screen.Turn(t, surface.Portrait)
		r.Sees(says)
	}
	both("collection: 60 kinds")
	r.Does(paint.CollectionFamily, family("pendulum"))
	both("family: pendulum")
	r.Does(atlas.Move, 1)
	r.Sees("family: spring-driven")
	r.Does(atlas.Move, -1)
	r.Sees("family: pendulum")
	r.Does(paint.CollectionKind, kind("longcase"))
	both("kind: longcase")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("family: pendulum")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("collection: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-012, FR-013, FR-021, FR-022: every place on the page of a kind does what it says, its
// article too where that cannot be had; one with no object leads to its ways alone.
func TestOnAKind(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Collection)
	r.Sees("collection: ")
	to := func(id string) {
		r.Does(paint.CollectionFamily, family(testkit.Sources().Collection.Kinds.One(id).Family))
		r.Sees("family: ")
		r.Does(paint.CollectionKind, kind(id))
		r.Sees("kind: " + id)
	}
	to("longcase")
	r.Web.Set(func(w *commonkit.Web) { w.Err = errors.New("no network") })
	r.Does(atlas.Read, 0)
	r.Sees("kind: longcase", reader.SaysFetching)
	r.Sees("kind: longcase", reader.SaysOffline)
	r.Does(paint.CollectionObject, testkit.Sources().Collection.Objects.Place(testkit.Sources().Collection.Kinds.One("longcase").Object))
	r.Sees("object: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Collection))
	r.Sees("collection: ")
	to("longcase")
	r.Does(paint.CollectionList, int(application.OfAKind))
	r.Sees("objects: 17, page 0", "the kind Longcase clock")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("collection: ")
	to("tourbillon")
	r.Does(paint.CollectionWay, 0)
	r.Sees("mechanism: tourbillon")
}

// FR-008, FR-023: the list turns its pages, keeps its page as the tablet turns, opens an object
// and comes back to the page that object is on.
func TestTheObjectsOpen(t *testing.T) {
	t.Parallel()
	const each = 12 // objects on a page
	r := opened(t, application.Collection)
	r.Sees("collection: ")
	r.Does(paint.CollectionList, int(application.EveryObject))
	r.Sees("objects: 246, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("objects: 246, page 1")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("objects: 246, page 1")
	r.Does(paint.CollectionObject, each)
	r.Sees("object: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("objects: 246, page -1")
	r.Box(paint.CollectionObject, each)
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Collection))
	r.Sees("collection: ")
	r.Does(paint.CollectionFamily, family("flow"))
	r.Sees("family: flow")
	r.Does(paint.CollectionList, int(application.OfAFamily))
	r.Sees("objects: 23, page 0", "the family Flow")
}

// FR-024, FR-025: a choice leaves the page of choices as it is, that of every museum too; what
// is chosen is listed; where nothing fits it can be changed or cleared.
func TestTheObjectsAreChosen(t *testing.T) {
	t.Parallel()
	of := application.Open(testkit.Sources(), testkit.NewOwn().Kept(), shots.Nowhere[application.Page]{}, &shots.Notebooks{}, &commonkit.Log{}).TheChoices().Of
	named := func(p application.Part, name string) int {
		return slices.IndexFunc(of[p], func(o worded.Option) bool { return o.Name == name })
	}
	r := opened(t, application.Collection)
	r.Sees("collection: ")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: Show the 246 objects, page 0")
	r.Does(paint.ChooseFamily, named(application.ByFamily, "Spring-driven"))
	r.Sees("choose: Show the 69 objects, page 0")
	r.Does(paint.ChooseRegion, named(application.ByRegion, "North America"))
	r.Sees("choose: Show the 10 objects, page 0")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("choose: Show the 10 objects, page 0")
	r.Does(paint.CollectionList, int(application.TheChosen))
	r.Sees("objects: 10, page 0", "Spring-driven; North America")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: Show the 10 objects, page 0")
	r.Does(paint.ClearChoices, 0)
	r.Sees("choose: Show the 246 objects, page 0")
	r.Does(paint.ChooseFamily, named(application.ByFamily, "Atomic"))
	r.Sees("choose: Show the 12 objects")
	r.Does(paint.ChooseCentury, named(application.ByCentury, "15th"))
	r.Sees("choose: No object fits, page 0")
	r.Does(paint.CollectionList, int(application.TheChosen))
	r.Sees("objects: 0", "No object fits: Atomic; 15th century")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: No object fits, page 0")
	r.Does(paint.CollectionList, int(application.TheChosen))
	r.Sees("objects: 0")
	r.Does(paint.ClearChoices, 0)
	r.Sees("objects: 246")
	r.Does(paint.ToChoose, 0)
	r.Sees("choose: Show the 246 objects, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("choose: Show the 246 objects, page 1")
	r.Does(paint.ChooseMuseum, 0)
	r.Sees("choose: Show the 83 objects, page 1")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("objects: 83, page -1")
}
