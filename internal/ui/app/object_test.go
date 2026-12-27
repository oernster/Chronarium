package app

import (
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
	"chronarium/testkit"
)

func (p drawn) Object(h worded.Head, of application.ObjectPage) atlas.Drawn {
	return p.Said(p.Painter.Object(h, of), "object: %s %s", of.ID, strings.Join(of.Also, ", "))
}

func (p drawn) Compare(h worded.Head, of application.ComparePage) atlas.Drawn {
	var ids []string
	for _, o := range of.Of {
		ids = append(ids, o.ID)
	}
	return p.Said(p.Painter.Compare(h, of), "beside: %s. %s", strings.Join(ids, ", "), of.Asks)
}

func (p drawn) Pick(h worded.Head, of application.PickPage, page int) atlas.Drawn {
	return p.Said(p.Painter.Pick(h, of, page), "pick: %s page %d", of.Asks, page)
}

// The objects of these tests, by date.
const (
	first  = "rijksmuseum-bk-nm-7299"
	second = "rijksmuseum-bk-vbr-356"
	third  = "rijksmuseum-bk-16671"
)

// at is the app started on a page kept from before.
func at(t *testing.T, p application.Page) *rig {
	r := newRig(t)
	r.store.State = worded.State[application.Page]{Bookmarks: []application.Page{p}}
	r.start()
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks")
	r.Does(atlas.Bookmark, 0)
	return r
}

func onObject(t *testing.T, id string) *rig {
	return at(t, application.Page{Subject: application.Collection, Collection: application.CollectionAt{View: application.OneObject, Object: id}})
}

// FR-008, FR-019: a tap on the object of the day opens its page, which turns with the tablet.
func TestTheObjectOfTheDayOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Front)
	r.Does(paint.SeeDay, 0)
	r.Sees("object: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("object: ")
}

// FR-026: a tap on a way opens its page; the arrows lead to the objects before and after.
func TestTheWaysFromAnObject(t *testing.T) {
	t.Parallel()
	r := onObject(t, third)
	r.Sees("object: " + third + " Longcase clock, Anchor escapement")
	r.Does(atlas.Move, 1)
	r.Sees("object: ")
	r.Does(atlas.Move, -1)
	r.Sees("object: " + third)
	r.Does(paint.LeadsOn, 1)
	r.Sees("mechanism: anchor_escapement")
}

// FR-029, FR-008: an object is put beside others; one is added, one gives way and one goes; the
// page turns with the tablet and an object opens from it.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	r := onObject(t, first)
	r.Sees("object: " + first)
	r.Does(paint.CompareIt, 0)
	r.Sees("beside: " + first + ". ")
	r.Does(paint.AddCompared, 0)
	r.Sees("pick: Which object stands beside Repeating Watch? page -1")
	r.Does(atlas.Turn, 0)
	r.Sees("page 0")
	r.Does(paint.BackToCompare, 0)
	r.Sees("beside: " + first + ". ")
	r.Does(paint.ChangeOne, 0)
	r.Sees("Which one gives way?")
	r.Does(paint.BackToCompare, 0)
	r.Sees("beside: " + first + ". ")
	r.Does(paint.TapCompared, 0)
	r.Sees("object: " + first)
}

// FR-029: what a tap on one of three asks for is what the question said.
func TestTheQuestionsSideBySide(t *testing.T) {
	t.Parallel()
	r := at(t, application.Page{Subject: application.Collection, Collection: application.CollectionAt{View: application.SideBySide, Beside: [application.MostBeside]string{first, second, third}}})
	r.Sees("beside: " + first + ", " + second + ", " + third + ". ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("beside: " + first + ", " + second + ", " + third + ". ")
	r.Does(paint.TakeOneOut, 0)
	r.Sees("Which one goes?")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("Which one goes?") // the question stays (FR-008)
	r.Does(paint.TapCompared, 1)
	r.Sees("beside: " + first + ", " + third + ". ")
	r.Does(paint.ChangeOne, 0)
	r.Sees("Which one gives way?")
	r.Does(paint.TapCompared, 0)
	r.Sees("pick: Which object takes the place of Repeating Watch? page -1")
	r.Does(atlas.Turn, 0)
	r.Sees("page 0")
	d := application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log)
	d.SeeObject(first)
	d.StartCompare()
	d.SeeObject(third)
	d.StartCompare()
	d.PickFor(0)
	of := d.ThePick().Of
	r.Does(paint.PickIt, 0)
	r.Sees("beside: " + of[0].ID + ", " + third + ". ")
}
