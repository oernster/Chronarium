package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// People is where the parts of the list of the people and of the pages of one of them sit.
type People struct {
	// The list: its first heading and how tall a row of two is; Faces is how wide a portrait is.
	Bar   image.Rectangle
	Cells []int // where each of a row's two starts
	Cell  int   // how wide each is
	Step  int
	Faces int
	NameP int // the largest a name is

	Person      Person
	Institution Institution
}

// PeopleRows is how many rows of two a page of the list has.
const PeopleRows = 7

// Person is where the parts of a person's page sit: the portrait in its box, what is told beside
// it and under it, the photographs of the objects and the moments.
type Person struct {
	Box, Photo  image.Rectangle
	Life, Role  atlas.Column
	Beside      atlas.Passage
	Under       atlas.Passage // no higher than its TitleY
	SectionsY   int           // where the objects or the moments start at the highest
	Objects     atlas.Column  // of the whole page; TitleY is not used
	ObjectsWide int           // with the moments beside them; 0 where those stand under them
	Moments     atlas.Column  // beside the objects
	Pictures    int           // how tall the boxes of the photographs are at the most
	Moment      int           // and the row of a moment
	Leads       atlas.Leads
}

// Institution is where the parts of an institution's page sit.
type Institution struct {
	Founded, Place atlas.Column
	Words          atlas.Passage
	Across, Down   int // how many objects stand along each side
	Leads          atlas.Leads
}

func (g *Geometry) people() {
	const apart, heads, over = 40, 2, 8
	x, w := g.Across()
	p := &g.People
	p.Bar = rect(x, atlas.PageTop, w, atlas.HeadBar)
	p.Cell = (w - apart) / 2
	p.Cells = []int{x, x + p.Cell + apart}
	p.Step = (g.End() + over - atlas.PageTop - heads*(atlas.HeadBar+over)) / PeopleRows
	if p.Faces, p.NameP = 170, atlas.LongPx; g.Wide() {
		p.Faces, p.NameP = 130, atlas.LabelPx
	}
	g.person()
	g.institution()
}

func (g *Geometry) person() {
	const (
		inside, aside          = 14, 40
		lifeDown, roleDown     = 44, 98
		wordsDown, under, last = 166, 56, 24
	)
	x, w := g.Across()
	o := &g.People.Person
	wide, tall := 440, 540
	if g.Wide() {
		wide, tall = 400, 500
	}
	o.Box = rect(x, atlas.PageTop, wide, tall)
	o.Photo = o.Box.Inset(inside)
	at := atlas.Column{X: o.Box.Max.X + aside, Room: w - wide - aside}
	down := func(c atlas.Column, y int) atlas.Column { c.TitleY = atlas.PageTop + y; return c }
	o.Life, o.Role = down(at, lifeDown), down(at, roleDown)
	o.Beside = atlas.Passage{Column: down(at, wordsDown), Foot: o.Box.Max.Y + last, Px: atlas.SmallPx}
	o.Under = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: o.Box.Max.Y + under}, Px: atlas.SmallPx}
	o.Objects = atlas.Column{X: x, Room: w}
	o.SectionsY, o.Pictures, o.Moment = 996, 316, 80
	if g.Wide() {
		const objects, between = 1180, 40
		o.SectionsY, o.Pictures, o.Moment = 716, 340, 113
		o.ObjectsWide = objects
		o.Moments = atlas.Column{X: x + objects + between, Room: w - objects - between}
		o.Beside.Foot = o.SectionsY - last
	}
	o.Leads = g.Leads(x, w)
}

func (g *Geometry) institution() {
	const founded, place, words, px = 50, 106, 186, atlas.LongPx
	x, w := g.Across()
	at := func(y int) atlas.Column { return atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + y} }
	i := &g.People.Institution
	i.Founded, i.Place, i.Words = at(founded), at(place), atlas.Passage{Column: at(words), Px: px}
	if i.Across, i.Down = 3, 4; g.Wide() {
		i.Across, i.Down = 6, 2
	}
	i.Leads = g.Leads(x, w)
}
