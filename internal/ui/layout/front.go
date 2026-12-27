package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Tile is a subject's on the front page, with a line under its name.
type Tile struct {
	atlas.Tile
	UnderY int
}

// Day is the object of the day: its photograph, with what is told of it beside that or under it.
type Day struct {
	Box, Photo image.Rectangle
	// The lines over the sentences: X is where each starts; where they stand in the Middle it
	// is its middle. Museum has no room where it follows the date on its line.
	Heading, Name, Under, Date, Museum atlas.Column
	Middle                             bool
	Told                               atlas.Passage
}

func (g *Geometry) front() {
	const (
		top, apart         = 152, 24
		aside, over, words = 20, 18, 134 // what is round a drawing; words is under it
		nameUp, underUp    = 68, 22
		across, down       = 2, 3 // how many tiles stand along each side
		wideX, wideTall    = 704, 1290
		tallTop, tallTall  = 736, 1244
	)
	g.day(top, wideTall)
	area := rect(wideX, top, g.Width-atlas.Margin-wideX, wideTall)
	if !g.Wide() {
		area = rect(atlas.Side, tallTop, atlas.SideRoom, tallTall)
	}
	for _, t := range atlas.Tiles(atlas.Grid(area, across, down, apart), aside, words, nameUp) {
		t.Art.Min.Y = t.Box.Min.Y + over
		g.Front = append(g.Front, Tile{Tile: t, UnderY: t.Box.Max.Y - underUp})
	}
}

// day places the object of the day: over its words where the page is wide, beside them where it
// is tall.
func (g *Geometry) day(top, tall int) {
	const edge, foot = 20, 16 // what is round the photograph; what is under the last line
	column := func(x, room, y int) atlas.Column { return atlas.Column{X: x, Room: room, TitleY: top + y} }
	if g.Wide() {
		const w, photoDown, photoTall, inside = 640, 80, 590, 30
		box := rect(atlas.Margin, top, w, tall)
		mid, room := box.Min.X+w/2, w-edge-edge
		g.Day = Day{
			Box: box, Photo: rect(box.Min.X+edge, top+photoDown, room, photoTall), Middle: true,
			Heading: column(mid, room, 56), Name: column(mid, room, 742), Under: column(mid, room, 796), Date: column(mid, room, 846), Museum: column(mid, room, 896),
			Told: atlas.Passage{Column: column(box.Min.X+inside, w-inside-inside, 970), Foot: box.Max.Y - foot, Px: atlas.SmallPx},
		}
		return
	}
	const boxTall, photoWide, wordsIn, inside = 560, 560, 610, 30
	box := rect(atlas.Side, top, atlas.SideRoom, boxTall)
	x, room := box.Min.X+wordsIn, box.Dx()-wordsIn-inside
	g.Day = Day{
		Box: box, Photo: rect(box.Min.X+edge, top+edge, photoWide, boxTall-edge-edge),
		Heading: column(x, room, 60), Name: column(x, room, 134), Under: column(x, room, 186), Date: column(x, room, 234),
		Told: atlas.Passage{Column: column(x, room, 304), Foot: box.Max.Y - foot, Px: atlas.KeyPx},
	}
}
