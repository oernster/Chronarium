package application

import (
	"slices"

	"remarkablepro-common/application/atlas"

	"chronarium/internal/domain/collection"
)

// Asking is what a tap on one of the objects side by side answers.
type Asking int

const (
	NothingAsked Asking = iota
	WhichChanges        // another takes its place
	WhichGoes
)

// ComparedObject is one of those side by side. Notice is the word for what is no original
// (FR-027).
type ComparedObject struct {
	ID, Name, Notice string
	Held             bool // that there is a photograph of it
}

// ComparePage is one to three objects side by side (FR-029).
type ComparePage struct {
	Of   []ComparedObject
	Rows []atlas.Compared
	// Asks is the question a tap on one of them answers; empty where it opens the object.
	Asks string
	// More and Fewer say that one can be added and one taken out.
	More, Fewer bool
}

// TheCompare is that page while a is asked.
func (d *Desk) TheCompare(a Asking) ComparePage {
	of := d.compared()
	page := ComparePage{More: len(of) < MostBeside, Fewer: len(of) > 1}
	switch a {
	case WhichChanges:
		page.Asks = "Which one gives way? Tap it."
	case WhichGoes:
		page.Asks = "Which one goes? Tap it."
	}
	for _, o := range of {
		page.Of = append(page.Of, ComparedObject{ID: o.ID, Name: atlas.Shortened(o.Name, headLetters), Notice: o.Notice, Held: o.Picture != nil})
	}
	for _, r := range comparedRows {
		row := atlas.Compared{Name: r.name}
		for _, o := range of {
			row.Cells = append(row.Cells, cellOf(or(r.told(d, o), NotKnown)))
		}
		page.Rows = append(page.Rows, row)
	}
	return page
}

// comparedRows are the rows in the one order they stand in.
var comparedRows = []struct {
	name string
	told func(*Desk, *collection.Object) string
}{
	{"Date", func(_ *Desk, o *collection.Object) string { return o.Date }},
	{"Made in", func(_ *Desk, o *collection.Object) string { return o.Place }},
	{"Maker", func(_ *Desk, o *collection.Object) string { return o.Maker }},
	{"Family", func(d *Desk, o *collection.Object) string { return d.Collection.Families.One(o.Family).Name }},
	{"Materials", func(_ *Desk, o *collection.Object) string { return o.Materials }},
	{"Size", func(_ *Desk, o *collection.Object) string { return o.Size }},
	{"Museum", func(_ *Desk, o *collection.Object) string { return o.Museum }},
}

// cellOf is what a record says as far as a cell has room; where that is not all of it the cell
// says where the rest is.
func cellOf(words string) string {
	const most, rest = 90, " (the rest is on its page)"
	if short := atlas.Shortened(words, most); short != words {
		return short + rest
	}
	return words
}

// comparedCredit names the licence of the records where all of them have one.
func (d *Desk) comparedCredit() string {
	const photographs = " Each photograph is credited on its object's page."
	licence := ""
	for i, o := range d.compared() {
		if i > 0 && o.Record != licence {
			return "Figures: each museum's record." + photographs
		}
		licence = o.Record
	}
	if licence != "" {
		licence = ", " + licence
	}
	return "Figures: each museum's record" + licence + "." + photographs
}

// compared are the objects side by side, each once.
func (d *Desk) compared() []*collection.Object { return d.besideIn(&d.page.Collection) }

func (d *Desk) besideIn(at *CollectionAt) (of []*collection.Object) {
	for _, id := range at.Beside {
		if o := d.Collection.Objects.One(id); o != nil && !slices.Contains(of, o) {
			of = append(of, o)
		}
	}
	return of
}

func (at *CollectionAt) setBeside(of []*collection.Object) {
	at.Beside = [MostBeside]string{}
	for i, o := range of {
		at.Beside[i] = o.ID
	}
}

// StartCompare shows the object showing beside the others or as the first of them. Where there
// is no place left the one that has stood there longest gives way.
func (d *Desk) StartCompare() {
	o, of := d.object(), d.compared()
	if !slices.Contains(of, o) {
		if len(of) == MostBeside {
			of = of[1:]
		}
		of = append(of, o)
	}
	d.page.Collection.setBeside(of)
	d.BackToCompare()
}

// BackToCompare shows the objects side by side.
func (d *Desk) BackToCompare() { d.page.Collection.View = SideBySide }

// TakeOut takes the one in place i from those side by side.
func (d *Desk) TakeOut(i int) { d.page.Collection.setBeside(slices.Delete(d.compared(), i, i+1)) }

// PickFor asks which object stands in place i; the first place with none is that of one more.
func (d *Desk) PickFor(i int) {
	d.page.Collection.View, d.page.Collection.Place = PickObject, min(i, len(d.compared()))
}

// PickedObject puts an object where one was asked for; one that stands there already stays where
// it is.
func (d *Desk) PickedObject(id string) {
	at := &d.page.Collection
	of, o := d.compared(), d.Collection.Objects.One(id)
	switch {
	case slices.Contains(of, o):
	case at.Place < len(of):
		of[at.Place] = o
	default:
		of = append(of, o)
	}
	at.setBeside(of)
	d.BackToCompare()
}

// mendBeside puts back what a page kept from before has of these pages and no longer holds.
func (d *Desk) mendBeside(at *CollectionAt) {
	of := d.besideIn(at)
	at.setBeside(of)
	at.Place = min(max(0, at.Place), len(of), MostBeside-1)
	if len(of) == 0 && (at.View == SideBySide || at.View == PickObject) {
		at.View = Families
	}
}
