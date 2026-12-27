package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Where is the page of where the objects were made: the two maps, their key and the words with
// the list under them, in columns down to Foot.
type Where struct {
	World, Europe image.Rectangle
	Key           image.Point // the baseline of its first word's colour
	Words         atlas.Column
	Columns       []atlas.Column // TitleY is not used: the list starts under the words
	Foot          int
	// Turns is where the arrows of a long list are at the foot; empty where they are beside its title.
	Turns image.Rectangle
}

func (c *Where) place(g *Geometry) {
	const (
		apart, keyDown, wordsDown = 16, 32, 88
		turnTall, turnOver        = 90, 20
	)
	maps := func(x, y, w, world, europe int) {
		c.World = rect(x, y, w, world)
		c.Europe = rect(x, c.World.Max.Y+apart, w, europe)
	}
	list := func(x, y, w int) {
		c.Key, c.Words = image.Pt(x, y+keyDown), atlas.Column{X: x, Room: w, TitleY: y + wordsDown}
	}
	if g.Wide() {
		const x, w = 1380, 740
		maps(atlas.Margin, atlas.PageTop, 1300, 486, 610)
		list(x, atlas.PageTop, w)
		c.Columns = []atlas.Column{{X: x, Room: w}}
		c.Turns = rect(x, g.End()-turnTall, w, turnTall)
		c.Foot = c.Turns.Min.Y - turnOver
		return
	}
	const between = 40
	maps(atlas.Side, atlas.PageTop, atlas.SideRoom, 540, 456)
	list(atlas.Side, 1188, atlas.SideRoom)
	w := (atlas.SideRoom - between) / 2
	c.Columns = []atlas.Column{{X: atlas.Side, Room: w}, {X: atlas.Side + w + between, Room: w}}
	c.Foot = g.End()
}
