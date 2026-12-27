package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Principles is where the parts of the pages of this subject sit. Lists are the pages of the list,
// each with the cells of its groups.
type Principles struct {
	Lists [][]Cells
	Principle
	Accuracy
}

// Cells is the heading of a group with a place for each of its principles.
type Cells struct {
	Bar image.Rectangle
	Of  []image.Rectangle
}

// Principle is where the parts of the page of one sit: its drawing in Drawing with its words
// Beside it, then Under it. The pendulum has its own drawing in Swing, its formula at Formula,
// what its letters stand for in Letters, its words in Told and what is worked out in Worked.
type Principle struct {
	Drawing       image.Rectangle
	Beside, Under atlas.Column
	Turn, Foot    int // where words go on under the drawing; where they end
	Leads         atlas.Leads
	Swing         image.Rectangle
	Formula       Formula
	Letters       atlas.Column
	Told          atlas.Passage
	WorkedBar     image.Rectangle // empty where the heading is beside the figures
	Worked        []image.Rectangle
}

// Formula is where the pendulum's stands and how large it is; Under is the baseline of the words
// under it.
type Formula struct {
	At        image.Point
	Px, Under int
}

// Accuracy is where the parts of the chart sit. Each clock has one of Rows; its bar starts at
// Bar.X and is Bar.Room long at the top of the scale. In Words are NIST's own; in portrait they
// are under the name.
type Accuracy struct {
	Names, Bar, Words atlas.Column
	Rows              []image.Rectangle
	Told, Notes       atlas.Column
}

// clocks is how many the chart has room for.
const clocks = 17

func (g *Geometry) principles() {
	rows := [][][]int{{{4, 3}, {5, 4}}, {{5}, {4, 4}, {6}}} // of each group on each page
	if !g.Wide() {
		rows = [][][]int{{{3, 2, 2}, {3, 3, 3}}, {{3, 2}, {4, 4}, {3, 3}}}
	}
	var p Principles
	for _, page := range rows {
		p.Lists = append(p.Lists, g.groups(page))
	}
	p.Principle, p.Accuracy = g.principle(), g.accuracy()
	g.Principles = p
}

// groups are the places of a page of the list: rows of cells as tall as each other.
func (g *Geometry) groups(page [][]int) (out []Cells) {
	const gap = 20
	many := 0
	for _, group := range page {
		many += len(group)
	}
	x, w := g.Across()
	y := atlas.PageTop
	tall := (g.End() - y - len(page)*atlas.HeadBar - (len(page)-1)*gap) / many
	for _, group := range page {
		of := Cells{Bar: rect(x, y, w, atlas.HeadBar)}
		y += atlas.HeadBar
		for _, n := range group {
			of.Of = append(of.Of, atlas.Grid(rect(x, y, w, tall), n, 1, 0)...)
			y += tall
		}
		y += gap
		out = append(out, of)
	}
	return out
}

func (g *Geometry) principle() Principle {
	const (
		top, beside, first, px = atlas.PageTop, 50, 36, 40
		barTall, three         = atlas.HeadBar, 3
	)
	x, w := g.Across()
	p := Principle{Leads: g.Leads(x, w)}
	p.Leads.OneRow = true
	p.Foot = p.Leads.TitleY - overNext
	if g.Wide() {
		const lead, workedY, workedTall = 260, 1026, 72
		p.Drawing, p.Swing = rect(x, top, 900, 640), rect(x, top, 900, 640)
		at := p.Drawing.Max.X + beside
		p.Beside = atlas.Column{X: at, Room: x + w - at, TitleY: top + first}
		p.Under, p.Turn = atlas.Column{X: x, Room: w}, p.Drawing.Max.Y
		p.Formula, p.Letters = Formula{At: image.Pt(at+240, 300), Px: 100, Under: 410}, atlas.Column{X: at, Room: x + w - at, TitleY: 496}
		p.Told = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: 856}, Foot: workedY - barTall/2, Px: px}
		p.Worked = atlas.Grid(rect(x+lead, workedY, w-lead, workedTall), three, 1, 0)
		return p
	}
	const workedY, workedTall = 1446, 150
	p.Drawing, p.Swing = rect(x, top, w, 720), rect(x, top, 690, 700)
	p.Beside = atlas.Column{X: x, Room: w, TitleY: p.Drawing.Max.Y + beside + first}
	p.Turn = p.Foot
	at := p.Swing.Max.X + 40
	p.Formula, p.Letters = Formula{At: image.Pt(at+110, 290), Px: 96, Under: 400}, atlas.Column{X: at, Room: x + w - at, TitleY: 484}
	p.Told = atlas.Passage{Column: atlas.Column{X: x, Room: w, TitleY: 930}, Foot: workedY - barTall/2, Px: px}
	p.WorkedBar = rect(x, workedY, w, barTall)
	p.Worked = atlas.Grid(rect(x, workedY+barTall, w, workedTall), three, 1, 0)
	return p
}

func (g *Geometry) accuracy() Accuracy {
	const titleY = 194
	x, w := g.Across()
	bar, room, top, tall := 560, 470, 284, 44
	words, under, notes := atlas.Column{X: 1322, Room: x + w - 1322, TitleY: titleY}, 42, 48
	if !g.Wide() {
		bar, room, top, tall = 880, 424, 300, 73
		words, under, notes = atlas.Column{X: x, Room: bar - x - 16}, 52, 56
	}
	a := Accuracy{
		Names: atlas.Column{X: x, Room: bar - x - 16, TitleY: titleY}, Bar: atlas.Column{X: bar, Room: room}, Words: words,
		Told:  atlas.Column{X: x, Room: w, TitleY: top + tall*clocks + under},
		Notes: atlas.Column{X: x, Room: w, TitleY: g.End() - notes},
	}
	for i := range clocks {
		a.Rows = append(a.Rows, rect(x, top+tall*i, w, tall))
	}
	return a
}
