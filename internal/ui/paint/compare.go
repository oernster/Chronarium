package paint

import (
	"image"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"chronarium/internal/application"
)

// Compare draws the objects side by side (FR-029).
func (p *Painter) Compare(h words.Head, of application.ComparePage) atlas.Drawn {
	const (
		inside, aside   = 10, 12
		namePx, nameOne = 40, 46 // the size of a name and from line to line
		overRows        = 22     // the first rule over where a line more would stand
		signs           = 44     // what the table leaves beside a row's name for a sign that is not used
	)
	s, at := p.head(h), p.g.Object.Compare
	shown := make([]atlas.Shown, len(of.Of))
	names, deep := make([][]string, len(of.Of)), 0
	for i, o := range of.Of {
		r := at.Heads[i]
		r.Min.X, r.Max.X = r.Min.X+inside, r.Max.X-inside
		shown[i] = atlas.Shown{Key: o.ID, Held: o.Held, Box: r, Otherwise: s.objectWithout}
		names[i] = s.Broken(o.Name, r.Dx(), namePx, canvas.SansBold)
		if o.Notice != "" {
			names[i] = append(names[i], o.Notice)
		}
		deep = max(deep, len(names[i]))
	}
	s.Photographs(p.photographs, false, false, shown...)
	top := at.NameY + deep*nameOne - overRows
	for i, lines := range names {
		r := at.Heads[i]
		for n, l := range lines {
			st := canvas.SansBold
			if of.Of[i].Notice != "" && n == len(lines)-1 {
				st = canvas.SerifItalic
			}
			s.Shrunk(l, image.Pt(r.Min.X+aside, at.NameY+n*nameOne), r.Dx()-aside, st, canvas.Start, namePx, atlas.LeastPx)
		}
		r.Max.Y = top
		s.Spot(r, TapCompared, i)
	}
	if of.More && of.Asks == "" {
		r := at.Heads[len(of.Of)].Inset(inside)
		mid := r.Min.Y + r.Dy()/2
		r.Min.Y, r.Max.Y = mid-at.AddTall/2, mid+at.AddTall/2
		s.Choice(r, "Add an object", false, AddCompared, 0)
	}
	side := at.Side
	side.Max.X += signs
	s.Compared(of.Rows, atlas.Table{Names: side, Columns: at.Heads, Rows: image.Rect(side.Min.X, top, at.Heads[len(at.Heads)-1].Max.X, at.RowsTo)})
	change := atlas.Button{Label: "Change an object", Act: ChangeOne}
	switch {
	case of.Asks != "":
		s.compareAsks(of.Asks, at.Side)
		s.Pressed(s.g.Along(1), atlas.Button{Label: screens.BackLabel, Act: BackToCompare})
	case of.Fewer:
		s.Pressed(s.g.Along(2), change, atlas.Button{Label: "Take one out", Act: TakeOneOut})
	default:
		s.Pressed(s.g.Along(1), change)
	}
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// compareAsks draws the question a tap on one of the objects answers, beside them.
func (s *sheet) compareAsks(question string, r image.Rectangle) {
	const px, line = atlas.SmallPx, 50
	for i, l := range s.Broken(question, r.Dx(), px, canvas.SansBold) {
		s.Label(l, image.Pt(r.Min.X, r.Min.Y+(i+1)*line), r.Dx(), px, canvas.SansBold, canvas.Start)
	}
}

// Pick draws a page of the objects to pick one from, under the families to go to. page is that
// of the list; below 0 it is the one with the family of what is compared.
func (p *Painter) Pick(h words.Head, of application.PickPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Object.Compare.Pick
	s.Shrunk(of.Asks, image.Pt(at.Asks.X, at.Asks.TitleY), at.Asks.Room, canvas.SansBold, canvas.Start, atlas.LongPx, atlas.LeastPx)
	each := len(at.Cards)
	turn := atlas.PlaceIn(len(of.Of), each, page, of.First)
	for i, f := range of.Families {
		s.Choice(at.Families[i], f.Name, f.First/each == turn.Page, atlas.Turn, f.First/each)
	}
	shown := make([]atlas.Shown, 0, each)
	for i, c := range of.Of[turn.From:turn.To] {
		shown = append(shown, atlas.Shown{Key: c.ID, Held: c.Held, Box: s.pickCard(at.Cards[i], c), Otherwise: s.objectWithout})
		s.Spot(at.Cards[i], PickIt, turn.From+i)
	}
	s.Photographs(p.photographs, true, false, shown...)
	s.Turning(turn, atlas.Button{Label: screens.BackLabel, Act: BackToCompare})
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// pickCard draws an object to pick; it answers where its photograph goes.
func (s *sheet) pickCard(r image.Rectangle, c application.PickCard) image.Rectangle {
	const (
		inside, aside, namePx  = 8, 16, atlas.KeyPx
		nameDown, underUp      = 46, 52 // the middle of the name from the top, the first line under it from the foot
		underStep, most, shift = 36, 2, 18
	)
	s.Card(r)
	photo := r.Inset(inside)
	photo.Max.X = photo.Min.X + photo.Dy()
	x := photo.Max.X + aside
	room := r.Max.X - inside - x
	s.InTwo(c.Name, image.Pt(x, r.Min.Y+nameDown), room, namePx, canvas.SansBold, canvas.Start)
	lines := s.Broken(c.Under, room, atlas.LeastPx, canvas.Sans)
	if len(lines) > most {
		s.Cut = append(s.Cut, c.Under)
	}
	y := r.Max.Y - underUp + (most-len(lines))*shift
	for i, l := range lines {
		s.Label(l, image.Pt(x, y+i*underStep), room, atlas.LeastPx, canvas.Sans, canvas.Start)
	}
	return photo
}
