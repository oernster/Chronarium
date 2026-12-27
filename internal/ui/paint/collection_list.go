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
	const (
		noneLines       = 8
		saidPx, step    = atlas.AxisPx, 42
		saidLines, over = 3, 14
	)
	s := p.head(h)
	if of.None != "" {
		at := s.g.Collection.None
		s.Para(of.None, image.Pt(at.X, at.TitleY), at.Room, noneLines, atlas.ReadPx, atlas.TitlePx)
		s.Pressed(s.g.Along(2), atlas.Button{Label: "Change the choices", Act: ToChoose}, atlas.Button{Label: clearAll, Act: ClearChoices})
		return s.Finish(h)
	}
	foot := 0
	if of.Said != "" {
		x, room := s.g.Across()
		foot = over + step*len(s.Broken(of.Said, room, saidPx, canvas.Sans))
		s.Para(of.Said, image.Pt(x, s.g.End()-foot+over+saidPx), room, saidLines, saidPx, step)
	}
	at := s.g.ObjectCards(foot)
	turn := atlas.PlaceIn(len(of.Of), len(at), page, of.First)
	var photos []atlas.Shown
	for i, c := range of.Of[turn.From:turn.To] {
		photos = append(photos, atlas.Shown{Key: c.ID, Held: true, Box: s.objectCard(at[i], c)})
		s.Spot(at[i], CollectionObject, c.At)
	}
	s.Photographs(p.photographs, true, false, photos...)
	s.Turning(turn, atlas.Button{Label: chooseLabel, Act: ToChoose})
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
	name, namePx := s.inLines(of.Name, room, largest, least, 1)
	if len(name) > 1 {
		if name, namePx = s.inLines(of.Name, room, largest, least, 2); len(name) > 2 {
			name, namePx = s.inLines(of.Name, room, atlas.LeastPx, atlas.LeastPx, 1)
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
