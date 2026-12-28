package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Collection is where the parts of the pages of this subject sit.
type Collection struct {
	Families ClockCards
	// Keeps is the line over a family's kinds.
	Keeps  atlas.Column
	Kind   OneKind
	Choose Choose
	Where  atlas.MadePlaces
}

// ClockCard is a family's or a kind's: its photograph over the middle of its name and the
// baselines of the lines under that.
type ClockCard struct {
	Box, Photo          image.Rectangle
	NameY, KeepsY, EndY int
}

// ClockCards are some of them; Beside is the empty place after the last, over the rest of the page.
type ClockCards struct {
	Of     []ClockCard
	Beside image.Rectangle
}

// cardsIn are n cards in a grid over r with words under each photograph.
func cardsIn(r image.Rectangle, n, across, down, words int) (out ClockCards) {
	const inside, nameUp, keepsUp, endUp = 10, 104, 62, 20
	all := atlas.Grid(r, across, down, atlas.CardGap)
	for _, box := range all[:n] {
		photo := box.Inset(inside)
		photo.Max.Y = box.Max.Y - words
		out.Of = append(out.Of, ClockCard{Box: box, Photo: photo, NameY: box.Max.Y - nameUp, KeepsY: box.Max.Y - keepsUp, EndY: box.Max.Y - endUp})
	}
	if n < len(all) {
		out.Beside = image.Rect(all[n].Min.X, all[n].Min.Y, r.Max.X, all[n].Max.Y)
	}
	return out
}

func (g *Geometry) collection() {
	const (
		families         = 14 // the most there is room for, with the words beside the last
		across, down     = 5, 3
		words            = 148 // under a photograph
		noneDown, keepsY = 300, 194
	)
	c := &g.Collection
	c.Families = cardsIn(g.Page(atlas.PageTop), families, across, down, words)
	if !g.Wide() {
		c.Families = cardsIn(g.Page(atlas.PageTop), families, down, across, words)
	}
	x, w := g.Across()
	c.Keeps = atlas.Column{X: x, Room: w, TitleY: keepsY}
	c.Kind.place(g)
	c.Choose.place(g)
	c.Where = g.Made()
}

// FamilyCards are the places of the families, of which there are n.
func (c Collection) FamilyCards(n int) (out ClockCards) {
	out.Of = c.Families.Of[:n]
	last := c.Families.Of[n:][0].Box
	out.Beside = image.Rect(last.Min.X, last.Min.Y, c.Families.Beside.Max.X, last.Max.Y)
	return out
}

// KindCards are the places of the n kinds of a family, with room for words after the last.
func (g Geometry) KindCards(n int) ClockCards {
	const top, words = 222, 162
	across, least := 4, 2 // least keeps the cards of few kinds from growing tall
	if !g.Wide() {
		across, least = 3, 3
	}
	return cardsIn(g.Page(top), n, across, max(least, n/across+1), words)
}

// OneKind is where the parts of a kind's page sit: its photograph, what is told of it beside
// that, then under it down to Foot in portrait.
type OneKind struct {
	Photo image.Rectangle
	Facts atlas.Column
	Label int // how much of the Facts their labels take
	Step  int // from one fact to the next
	Under atlas.Column
	Most  int // of the small photographs in their row
	Least int // how much of the page they need with their heading
	Leads atlas.Leads
}

func (k *OneKind) place(g *Geometry) {
	const top, label, small = atlas.PageTop + 44, 340, 9
	k.Label, k.Most, k.Leads = label, small, g.Leads(g.Across())
	if g.Wide() {
		k.Photo = image.Rect(atlas.Margin, atlas.PageTop, 560, g.End())
		k.Facts, k.Step = atlas.Column{X: 600, Room: 1520, TitleY: top}, 72
		k.Least = 300
		return
	}
	k.Photo = rect(atlas.Side, atlas.PageTop, 520, 880)
	k.Facts, k.Step = atlas.Column{X: 620, Room: 940, TitleY: top}, 78
	k.Under = atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1092}
	k.Least = 330
}

// Choose is where what the objects are chosen by sits: a set of places for each heading, in the
// order of application.Part. Every is a page of the last of them, the museums.
type Choose struct {
	Of    []atlas.Options
	Words atlas.Column
	Every atlas.Options
}

func (c *Choose) place(g *Geometry) {
	const top = atlas.PageTop
	x, w := g.Across()
	every := 2
	if g.Wide() {
		const apart, wordsDown = 4, 46
		c.Of = []atlas.Options{atlas.OptionsOf(x, top, 440, 1, 12, atlas.OptionTall, apart), atlas.OptionsOf(500, top, 440, 1, 12, atlas.OptionTall, apart), atlas.OptionsOf(960, top, 480, 2, 6, atlas.OptionTall, apart), atlas.OptionsOf(1460, top, 660, 1, 12, atlas.OptionTall, apart)}
		years := c.Of[2].Of
		c.Words = atlas.Column{X: 960, Room: 480, TitleY: years[len(years)-1].Max.Y + wordsDown}
		every++
	} else {
		const apart, next, wordsDown = 6, 10, 40
		y := top
		for _, h := range []struct{ across, rows int }{{3, 4}, {3, 4}, {5, 3}, {2, 4}} {
			at := atlas.OptionsOf(x, y, w, h.across, h.rows, atlas.OptionTall, apart)
			c.Of, y = append(c.Of, at), at.Of[len(at.Of)-1].Max.Y+next
		}
		c.Words = atlas.Column{X: x, Room: w, TitleY: y - next + wordsDown}
	}
	room := g.End() - top - atlas.HeadBar
	c.Every = atlas.OptionsFrom(x, top, w, every, room/(atlas.OptionTall+atlas.OptionGap))
}
