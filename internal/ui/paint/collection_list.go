package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
)

// Objects draws a page of the objects by date, the one with the object last looked at where page
// is less than nought (FR-023, FR-025).
func (p *Painter) Objects(h worded.Head, of application.ObjectsPage, page int) atlas.Drawn {
	s := p.head(h)
	list := atlas.Collected{Many: len(of.Of), First: of.First, Said: of.Said, None: of.None}
	p.Collected(s.Sheet, list, page, atlas.CollectedActs{Choose: ToChoose, Clear: ClearChoices}, p.photographs, func(r image.Rectangle, i int) atlas.Shown {
		c := of.Of[i]
		s.Spot(r, CollectionObject, c.At)
		return atlas.Shown{Key: c.ID, Held: true, Box: s.objectCard(r, c)}
	})
	return s.Finish(h)
}

// objectCard draws the box of an object with its name, its date and its museum along the foot.
// It answers with the room they leave for its photograph.
func (s *sheet) objectCard(r image.Rectangle, of application.ObjectCard) image.Rectangle {
	const (
		aside, inside             = 9, 10 // from the edge to the words and to the photograph
		nameStep, step, wallStep  = 38, 36, 34
		noticeStep, apart         = 40, 12
		lastUp, over              = 26, 34 // under the last line; from the photograph to the first
		datePx, datedPx, museumPx = atlas.AxisPx, atlas.AppNamePx, atlas.AppNamePx
		largest, least            = 36, 32 // of a name on one or two lines
	)
	s.Card(r)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-aside-aside
	name, namePx := s.InLines(of.Name, room, largest, least, 1)
	if len(name) > 1 {
		if name, namePx = s.InLines(of.Name, room, largest, least, 2); len(name) > 2 {
			name, namePx = s.InLines(of.Name, room, atlas.LeastPx, atlas.LeastPx, 1)
		}
	}
	wallPx := s.Fitting(of.Museum, room, canvas.Sans, museumPx, atlas.LeastPx)
	walls := s.Broken(of.Museum, room, wallPx, canvas.Sans)
	wide := s.noticeWide(of.Notice)
	beside := wide > 0 && wide+apart+s.WidthOf(of.Date, datedPx, canvas.Sans) <= room
	sized := s.Fitting(of.Date, room, canvas.Sans, datePx, atlas.LeastPx)
	dates := s.Broken(of.Date, room, sized, canvas.Sans)

	tall := len(name)*nameStep + len(dates)*step + (len(walls)-1)*wallStep
	if wide > 0 && !beside {
		tall += noticeStep
	}
	y := r.Max.Y - lastUp - tall
	photo := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, y-over)
	for _, l := range name {
		s.Label(l, image.Pt(mid, y), room, namePx, canvas.SansBold, canvas.Middle)
		y += nameStep
	}
	if beside {
		left := mid - (wide+apart+s.WidthOf(of.Date, datedPx, canvas.Sans))/2
		s.notice(of.Notice, left, y)
		s.Label(of.Date, image.Pt(left+wide+apart, y), room, datedPx, canvas.Sans, canvas.Start)
		y += step
	} else {
		if wide > 0 {
			s.notice(of.Notice, mid-wide/2, y)
			y += noticeStep
		}
		for _, l := range dates {
			s.Label(l, image.Pt(mid, y), room, sized, canvas.Sans, canvas.Middle)
			y += step
		}
	}
	for _, l := range walls {
		s.Label(l, image.Pt(mid, y), room, wallPx, canvas.Sans, canvas.Middle)
		y += wallStep
	}
	return photo
}
