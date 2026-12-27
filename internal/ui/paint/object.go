package paint

import (
	"image"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
)

// What a tap on an object's page or on the objects side by side asks for.
const (
	CompareIt     = ObjectActs + iota // the object showing
	LeadsOn                           // the place among the pages it leads to
	TapCompared                       // the one in this place
	AddCompared                       // one more
	ChangeOne                         // which one another takes the place of
	TakeOneOut                        // which one goes
	BackToCompare                     // out of a question
	PickIt                            // the place among those to pick from
)

// Object draws one object (FR-026).
func (p *Painter) Object(h words.Head, of application.ObjectPage) atlas.Drawn {
	const noticePx, noticeDown = 44, 66
	s, at := p.head(h), p.g.Object
	foot := s.Over(of.Also, at.Leads)
	record := at.Record
	if of.Notice != "" { // under its name (FR-027)
		s.Label(of.Notice, image.Pt(record.X, record.TitleY), record.Room, noticePx, canvas.SansBold, canvas.Start)
		record.TitleY += noticeDown
	}
	as, told, raised := s.recordSize(of, record, foot)
	at.Box.Max.Y -= raised
	at.Photo.Max.Y -= raised
	s.Card(at.Box)
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.ID, Held: of.Held, Box: at.Photo, Otherwise: s.objectWithout})
	s.recorded(of.Rows, record, at.Names, as, true)
	s.toldWhole(of.Words, 1, told, atlas.Passage{})
	s.LeadOn(of.Also, at.Leads, LeadsOn)
	s.Footed([]atlas.Button{{Label: "Compare", Act: CompareIt}}, false, "")
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

func (s *sheet) objectWithout(r image.Rectangle) { s.Without(application.NoPhotograph, "none", r) }

// recordSize is the largest size of a record that leaves room under it for the first of the
// words, with where they go and how much of its foot the box of the photograph gives up to them.
func (s *sheet) recordSize(of application.ObjectPage, record atlas.Column, foot int) (as layout.Recorded, told atlas.Passage, raised int) {
	const down = 30 // from where a row more would stand to the words
	at := s.g.Object
	for _, raised = range at.Raises {
		for _, least := range []int{layout.ToldPx, layout.LeastSay} {
			for _, as = range at.Sizes {
				last := s.recorded(of.Rows, record, at.Names, as, false)
				told = atlas.Passage{Column: at.Words, Foot: foot, Px: layout.ToldPx}
				told.TitleY = max(told.TitleY-raised, last+as.Step+as.Air+down)
				if len(of.Words) == 0 && last <= foot || len(of.Words) > 0 && s.toldTall(of.Words[0], told.Room, least) <= foot-told.TitleY {
					return as, told, raised
				}
			}
		}
	}
	s.Cut = append(s.Cut, "the record of "+of.ID)
	return as, told, raised
}

// recorded draws rows of a name with what the record says, which runs on over some lines; it
// answers the last baseline. Unless it draws it measures alone.
func (s *sheet) recorded(rows []words.Row, at atlas.Column, names int, as layout.Recorded, draws bool) int {
	const under, beside = 16, 10 // the rule from the last line; what a name leaves free
	y, last := at.TitleY, at.TitleY
	for _, r := range rows {
		lines := s.Parted(r.Value, at.Room-names, as.Px, canvas.Sans)
		last = y + as.Step*(len(lines)-1)
		if draws {
			s.Label(r.Label, image.Pt(at.X, y), names-beside, as.Px, canvas.SansBold, canvas.Start)
			for i, l := range lines {
				s.Label(l, image.Pt(at.X+names, y+as.Step*i), at.Room-names, as.Px, canvas.Sans, canvas.Start)
			}
			s.Ruled(at.X, at.X+at.Room, last+under)
		}
		y = last + as.Step + as.Air
	}
	return last
}

// toldStep is from one line of sentences of a size to the next; toldTall is from the first baseline of
// some to what the letters of the last reach below it.
func toldStep(px int) int { return px * 4 / 3 }

func (s *sheet) toldTall(words string, room, px int) int {
	const under = 12
	return (len(s.Broken(words, room, px, canvas.Sans))-1)*toldStep(px) + under
}
