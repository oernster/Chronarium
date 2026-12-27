package fit

import (
	"slices"
	"testing"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"chronarium/internal/application"
	"chronarium/internal/domain/collection"
	"chronarium/internal/ui/paint"
)

// objectParts is how many run at once in each layout over the objects.
const objectParts = 4

// letters holds the font to every letter some words have.
func (r rig) letters(name string, of ...string) {
	for _, w := range of {
		r.Letters(name, w)
	}
}

// FR-019, FR-026, FR-027: every object's page holds its record, the word for what is no original
// and the first of its words.
func TestObjectsFit(t *testing.T) {
	parted(t, objectParts, func(r rig, part int) {
		of := r.Collection.Objects.All()
		for i := part; i < len(of); i += objectParts {
			r.SeeObject(of[i].ID)
			page := r.TheObject()
			for _, w := range page.Rows {
				r.letters(of[i].ID, w.Label, w.Value)
			}
			r.letters(of[i].ID, page.Words...)
			r.Fits("the object "+of[i].ID, r.p.Object(r.Head(), page))
		}
	})
}

// FR-029: every object holds its words beside the next two by date, with each question asked,
// beside one other and alone.
func TestTheObjectsSideBySideFit(t *testing.T) {
	parted(t, objectParts, func(r rig, part int) {
		objects := r.Collection.Objects
		of := objects.All()
		for i := part; i < len(of); i += objectParts {
			for n := range application.MostBeside {
				r.SeeObject(objects.Beside(of[i].ID, n))
				r.StartCompare()
			}
			r.Fits("three from "+of[i].ID, r.p.Compare(r.Head(), r.TheCompare(application.NothingAsked)))
			r.Fits("which changes", r.p.Compare(r.Head(), r.TheCompare(application.WhichChanges)))
			r.TakeOut(1)
			r.Fits("two from "+of[i].ID, r.p.Compare(r.Head(), r.TheCompare(application.WhichGoes)))
			r.TakeOut(1)
			r.Fits(of[i].ID+" alone", r.p.Compare(r.Head(), r.TheCompare(application.NothingAsked)))
			r.TakeOut(0)
		}
	})
}

// FR-029: every page of the objects to pick from holds its words, for one more and for one in
// the place of another.
func TestTheObjectsToPickFit(t *testing.T) {
	over(t, func(r rig) {
		r.SeeObject(r.Collection.Objects.All()[0].ID)
		r.StartCompare()
		for place := range 2 {
			r.PickFor(place)
			of := r.ThePick()
			each := len(r.p.Geometry().Object.Compare.Pick.Cards)
			for page := range atlas.PlaceIn(len(of.Of), each, 0, 0).Pages {
				r.Fits("objects to pick", r.p.Pick(r.Head(), of, page))
			}
			if !slices.ContainsFunc(r.p.Pick(r.Head(), of, loop.LastLookedAt).Spots, func(s atlas.Spot) bool { return s.Act == paint.PickIt && s.At == of.First }) {
				r.Error("the list does not open at the family of what is compared")
			}
		}
	})
}

// FR-014, FR-006: every object, person and institution has room for its names in Find and among the
// bookmarks; so have the objects side by side with the longest names.
func TestTheirNamesFitInTheLists(t *testing.T) {
	over(t, func(r rig) {
		for typed := 'a'; typed <= 'z'; typed++ {
			of := r.Find(string(typed))
			r.EachPage("found with "+string(typed), func(page int) atlas.Drawn { return r.p.Find(of, page) })
		}
		of := slices.Clone(r.Collection.Objects.All())
		slices.SortFunc(of, func(a, b collection.Object) int { return len(b.Name) - len(a.Name) })
		for _, o := range of[:application.MostBeside+1] {
			r.SeeObject(o.ID)
			r.Keep()
			r.StartCompare()
			r.Keep()
		}
		rows, keeps := r.Bookmarks()
		r.EachPage("bookmarks", func(page int) atlas.Drawn { return r.p.Bookmarks(rows, keeps, true, "", page) })
	})
}
