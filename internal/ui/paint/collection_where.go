package paint

import (
	"fmt"
	"image"
	"image/color"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// The maps of the page of where the objects were made, the At of a CollectionMap.
const (
	TheWorld = iota
	TheEurope
)

// Where draws where the objects were made: the maps with a list beside them (FR-083).
func (p *Painter) Where(h worded.Head, of application.WherePage, page int) atlas.Drawn {
	const (
		px, step, most         = atlas.AxisPx, 43, 6
		titlePx                = atlas.LabelPx
		titleDown, noteDown    = 34, 84 // under the last line of the words
		listDown, turnUp, tall = 62, 54, 70
	)
	s, at := p.head(h), p.g.Collection.Where
	s.whereMap(at.World, of.World, atlas.FarBorder, TheWorld, &of.Part)
	s.whereMap(at.Europe, of.Europe, atlas.NearBorder, TheEurope, nil)
	s.TintKey(theme.Tints, at.Key.X, at.Key.Y, at.Words.Room)
	y := s.Para(of.Words, image.Pt(at.Words.X, at.Words.TitleY), at.Words.Room, most, px, step)
	title := y + titleDown
	top := y + listDown
	if of.Note != "" {
		top += s.Para(of.Note, image.Pt(at.Words.X, y+noteDown), at.Words.Room, most, px, step) - y - noteDown
	}
	pages, first := s.inColumns(of, at, top)
	if page < 0 {
		page = first
	}
	page = min(page, len(pages)-1)
	room := at.Words.Room
	if len(pages) > 1 {
		turns := at.Turns
		if turns.Empty() { // beside the title
			last := at.Columns[len(at.Columns)-1]
			turns = image.Rect(last.X, title-turnUp, last.X+last.Room, title-turnUp+tall)
			room = last.X - at.Words.X
		}
		s.whereTurns(turns, page, len(pages))
	}
	s.Label(of.Title, image.Pt(at.Words.X, title), room, titlePx, canvas.SansBold, canvas.Start)
	act := CollectionMade
	if of.Countries {
		act = CollectionLand
	}
	for i, rows := range pages[page] {
		c := at.Columns[i]
		c.TitleY = top
		for _, r := range rows {
			c.TitleY = s.whereRow(c, r, act)
		}
	}
	s.Pressed(s.g.Along(2), atlas.Button{Label: "Countries", On: of.Countries, Act: ToWhere}, atlas.Button{Label: "Not on the map", On: of.OffMap, Act: ToWhere, At: 1})
	return s.Finish(h)
}

// whereMap draws one of the maps, its countries filled by how many of the objects were made
// there, the one that is listed with a thick border.
func (s *sheet) whereMap(r image.Rectangle, of application.WhereMap, border float32, which int, part *worded.MapPart) {
	lands := s.Mapped(r, of.Chart, border, func(code string) color.RGBA { return theme.Tints.Counted(of.Chart.Counts[code]) })
	for _, l := range lands {
		if l.Code == of.Chart.Here && of.Numbered.Counts[l.Code] > 0 {
			s.Encircled(r, l)
		}
	}
	if part != nil {
		s.Part(r, of.Chart, *part)
	}
	const least = 1 // every one of the countries has its number, however narrow
	for _, code := range s.MapNumbers(r, of.Numbered, lands, least) {
		s.Cut = append(s.Cut, "the number of "+code)
	}
	s.Spot(r, CollectionMap, which)
}

// whereTurns draws the arrows of a long list with the page between them; before the first comes
// the last.
func (s *sheet) whereTurns(r image.Rectangle, page, pages int) {
	const wide, down = 110, 13
	earlier, later := atlas.Ends(r, wide)
	s.Arrow(earlier, -1, true, atlas.Turn, (page+pages-1)%pages)
	s.Arrow(later, 1, true, atlas.Turn, (page+1)%pages)
	s.Label(fmt.Sprintf("Page %d of %d", page+1, pages), image.Pt((earlier.Max.X+later.Min.X)/2, r.Min.Y+r.Dy()/2+down), later.Min.X-earlier.Max.X, atlas.KeyPx, canvas.Sans, canvas.Middle)
}

// The sizes of a line of the list. Aside is what the sign that it opens takes of its room.
const (
	goesOn                      = " \u2026" // after words that are cut
	wherePx, whereSmall         = 36, atlas.LeastPx + 2
	whereNameStep, whereStep    = 40, 38
	whereAside                  = 44
	whereDown, whereGap         = 34, 22
	whereLeast, whereUnderLines = 72, 2
)

// whereWords are a row's lines: its name in one line, else in two smaller ones, cut where it needs more.
func (s *sheet) whereWords(r application.WhereRow, w int) (name []string, px int, under []string, tall int) {
	room := w - whereAside
	short := room - s.WidthOf(goesOn, whereSmall, canvas.SansBold)
	name, px = []string{r.Name}, wherePx
	if s.WidthOf(r.Name, px, canvas.SansBold) > room {
		name, px = s.Broken(r.Name, room, whereSmall, canvas.SansBold), whereSmall
		if len(name) > 2 {
			name = s.Broken(r.Name, short, whereSmall, canvas.SansBold)
			name = []string{name[0], name[1] + goesOn}
		}
	}
	if r.Under != "" {
		under = s.Broken(r.Under, room, whereSmall, canvas.Sans)
		if len(under) > whereUnderLines {
			under = s.Broken(r.Under, short, whereSmall, canvas.Sans)
			under = append(under[:whereUnderLines-1], under[whereUnderLines-1]+goesOn)
		}
	}
	return name, px, under, max(whereLeast, whereNameStep*len(name)+whereStep*len(under)+whereGap)
}

// inColumns are the rows on each page, a page a list of columns, with the page of the first to show.
func (s *sheet) inColumns(of application.WherePage, at layout.Where, top int) (pages [][][]application.WhereRow, first int) {
	y := at.Foot
	for i, r := range of.Rows {
		col := len(pages) - 1
		w := at.Columns[0].Room
		_, _, _, tall := s.whereWords(r, w)
		if y+tall > at.Foot+whereGap/2 {
			if col < 0 || len(pages[col]) == len(at.Columns) {
				pages, col = append(pages, nil), col+1
			}
			pages[col], y = append(pages[col], nil), top
		}
		here := pages[col]
		here[len(here)-1] = append(here[len(here)-1], r)
		if i == of.First {
			first = col
		}
		y += tall
	}
	return pages, first
}

// whereRow draws a line of the list, which opens what it is of; it answers where the next starts.
func (s *sheet) whereRow(c atlas.Column, r application.WhereRow, act atlas.Act) int {
	const (
		alone, up, over   = 6, 10, 2
		tip, reach, thick = 10, 14, 5
	)
	name, px, under, tall := s.whereWords(r, c.Room)
	room, end := c.Room-whereAside, c.TitleY+tall-up
	y := c.TitleY + whereDown
	if len(under) == 0 {
		y += alone
	}
	if r.Count != "" {
		s.Label(r.Count, image.Pt(c.X+room, y), room, atlas.KeyPx, canvas.SansBold, canvas.End)
	}
	for _, l := range name {
		s.Label(l, image.Pt(c.X, y), room, px, canvas.SansBold, canvas.Start)
		y += whereNameStep
	}
	for _, l := range under {
		s.Label(l, image.Pt(c.X, y-over), room, whereSmall, canvas.Sans, canvas.Start)
		y += whereStep
	}
	x, mid := float64(c.X+c.Room-tip), float64(c.TitleY+end)/2
	s.labLine([]labPoint{{x - reach, mid - reach}, {x, mid}, {x - reach, mid + reach}}, thick, theme.Black)
	s.Ruled(c.X, c.X+c.Room, end)
	s.Spot(image.Rect(c.X, c.TitleY, c.X+c.Room, end), act, r.At)
	return c.TitleY + tall
}
