package paint

import (
	"image"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/ui/layout"
)

// toldWhole draws whole sentences, as large as those that must be there may be: as many as fit
// beside a picture, then as many more as fit under it. It answers the last baseline. A passage
// with no room for a line takes none.
func (s *sheet) toldWhole(of []string, must int, beside, under atlas.Passage) int {
	last := beside.TitleY
	if len(of) == 0 {
		return last
	}
	fit := func(some []string, at atlas.Passage, px int) (n int) {
		for n < len(some) && at.Room > 0 && s.toldTall(strings.Join(some[:n+1], " "), at.Room, px) <= at.Foot-at.TitleY {
			n++
		}
		return n
	}
	px, first, second := beside.Px, 0, 0
	for ; ; px-- {
		first = fit(of, beside, px)
		if second = fit(of[first:], under, px); first+second >= must || px == layout.LeastSay {
			break
		}
	}
	if first+second < must {
		s.Cut = append(s.Cut, of[first+second])
	}
	draw := func(some []string, at atlas.Passage) {
		if len(some) == 0 {
			return
		}
		for i, l := range s.Broken(strings.Join(some, " "), at.Room, px, canvas.Sans) {
			last = at.TitleY + i*toldStep(px)
			s.Label(l, image.Pt(at.X, last), at.Room, px, canvas.Sans, canvas.Start)
		}
	}
	draw(of[:first], beside)
	draw(of[first:first+second], under)
	return last
}
