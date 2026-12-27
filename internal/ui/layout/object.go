package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
)

// Recorded is a size of the rows of a record: its letters, from line to line and from the last
// line of a row to the first of the next.
type Recorded struct{ Px, Step, Air int }

// Object is where the parts of an object's page sit: its photograph in a box, its record beside
// that and its words under it, beside the box too where the page is wide.
type Object struct {
	Box, Photo image.Rectangle
	Record     atlas.Column // the first baseline
	Names      int          // how much of the record its rows' names take
	Sizes      []Recorded   // the largest first
	Words      atlas.Column // no higher than TitleY
	Raises     []int        // how much the box may give up at its foot to long words
	Leads      atlas.Leads
	Compare    Compare
}

// The largest and the least of the words of an object.
const (
	ToldPx   = 42
	LeastSay = 34
)

func (g *Geometry) object() {
	const inside, first, names, wideNames = 14, 46, 280, 300
	o := &g.Object
	sizes := []Recorded{{42, 50, 14}, {40, 48, 14}, {38, 46, 14}, {36, 43, 14}, {34, 41, 14}, {32, 38, 14}, {30, 36, 12}}
	if g.Wide() {
		const wide, tall, x, room = 560, 1112, 640, 1480
		o.Box = rect(atlas.Margin, atlas.PageTop, wide, tall)
		o.Record = atlas.Column{X: x, Room: room, TitleY: atlas.PageTop + first}
		o.Names, o.Sizes = wideNames, append([]Recorded{{42, 50, 26}}, sizes...)
		o.Words, o.Raises = atlas.Column{X: x, Room: room}, []int{0}
		o.Leads = g.Leads(x, room)
	} else {
		const wide, tall, x, room, wordsY = 560, 1160, 660, 900, 1392
		o.Box = rect(atlas.Side, atlas.PageTop, wide, tall)
		o.Record = atlas.Column{X: x, Room: room, TitleY: atlas.PageTop + first}
		o.Names, o.Sizes = names, append([]Recorded{{42, 52, 46}, {42, 52, 26}}, sizes...)
		o.Words, o.Raises = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: wordsY}, []int{0, 100, 200, 300, 400}
		o.Leads = g.Leads(atlas.Side, atlas.SideRoom)
	}
	o.Photo = o.Box.Inset(inside)
	g.compare()
}

// Compare is where the objects side by side sit: a column for each, its photograph over its
// name; Side is what is left of them, over the names of the rows.
type Compare struct {
	Side    image.Rectangle
	Heads   []image.Rectangle // the photographs
	NameY   int               // the first baseline of the names
	RowsTo  int
	Pick    Pick
	AddTall int
}

// Pick is where another object is asked for: the question, the families to go to and a page of
// the objects.
type Pick struct {
	Asks            atlas.Column
	Families, Cards []image.Rectangle
}

func (g *Geometry) compare() {
	const left, wideTall, tall, nameDown, addTall = 220, 330, 430, 48, 130
	x, w := g.Across()
	c := &g.Object.Compare
	photo := tall
	if g.Wide() {
		photo = wideTall
	}
	c.Side = rect(x, atlas.PageTop, left, photo)
	c.Heads = atlas.Grid(rect(x+left, atlas.PageTop, w-left, photo), application.MostBeside, 1, 0)
	c.NameY, c.RowsTo, c.AddTall = atlas.PageTop+photo+nameDown, g.End(), addTall
	g.pick()
}

func (g *Geometry) pick() {
	const (
		askDown, familiesDown = 46, 72
		button, gap, under    = 96, 16, 20
		cards                 = 12 // on a page in either layout
	)
	x, w := g.Across()
	p := &g.Object.Compare.Pick
	p.Asks = atlas.Column{X: x, Room: w, TitleY: atlas.PageTop + askDown}
	familiesAcross, familiesTall, across := 4, 3, 2
	if g.Wide() {
		familiesAcross, across = 5, 3
	}
	families := rect(x, atlas.PageTop+familiesDown, w, familiesTall*(button+gap)-gap)
	p.Families = atlas.Grid(families, familiesAcross, familiesTall, gap)
	p.Cards = atlas.Grid(image.Rect(x, families.Max.Y+under, x+w, g.End()), across, cards/across, gap)
}
