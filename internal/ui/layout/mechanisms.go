package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Mechanisms is where the parts of the pages of this subject sit.
type Mechanisms struct {
	// List is where the groups of the first page go; NoteY the line under them.
	List  image.Rectangle
	NoteY int

	// Frame is round the drawing of one that moves and Still round one that does not, which has
	// no stages under it.
	Frame, Still image.Rectangle
	// Inset is the middle of the circle that shows larger where a tooth is held; nought where
	// there is no room for one.
	Inset          image.Point
	Words          atlas.Column // its words, from the first line's foot
	Leads          atlas.Leads
	TitlePx        int
	Earlier, Later image.Rectangle
	Stage          atlas.Column // X is its middle
	Read, ReadOnce image.Rectangle
}

// InsetReach is how far that circle's edge is from its middle.
const InsetReach = 218

// MechanismCard is the place of one on the first page: its drawing with its name over or beside
// how it is drawn. The lines of the name stand about the height Name.TitleY.
type MechanismCard struct {
	Box, Art image.Rectangle
	Name     atlas.Column
	Middle   bool // the name stands under the drawing, about X
	Px, Step int
	Under    int // from the last line of the name to how it is drawn
	UnderY   int // where that stands for all of a row; 0 for under the name
}

// MechanismJob is the place of a group: its heading over its cards.
type MechanismJob struct {
	Bar   image.Rectangle
	Cards []MechanismCard
}

func (g *Geometry) mechanisms() {
	const (
		foot, note        = 74, 42 // how far under the pager's list they end; the line under them
		wide, tall        = 1040, 860
		apart, gap        = 40, 16
		arrow, stageDown  = 110, 64
		titleWide, inside = 194, 34
		insetDown         = 226
		tallSplit, title  = 960, 1070
		titlePx, smallPx  = 42, 36
	)
	x, room := g.Across()
	strip := g.Along(1)[0]
	m := Mechanisms{List: image.Rect(x, atlas.PageTop, x+room, g.End()+foot)}
	m.NoteY = m.List.Max.Y + note
	split := x + wide
	if g.Wide() {
		m.Frame = image.Rect(x, atlas.PageTop, split, g.End())
		m.Still = image.Rect(x, atlas.PageTop, split, strip.Max.Y)
		m.Words = atlas.Column{X: split + apart, Room: room - wide - apart, TitleY: titleWide}
		m.TitlePx = titlePx
		m.Read = image.Rect(split+apart, strip.Min.Y, strip.Max.X, strip.Max.Y)
		m.ReadOnce = m.Read
	} else {
		split = tallSplit
		m.Frame = rect(x, atlas.PageTop, room, tall)
		m.Still = m.Frame
		m.Inset = image.Pt(m.Frame.Max.X-InsetReach-inside, m.Frame.Min.Y+InsetReach+insetDown)
		m.Words = atlas.Column{X: x, Room: room, TitleY: title}
		m.TitlePx = smallPx
		m.Read = image.Rect(split+gap, strip.Min.Y, strip.Max.X, strip.Max.Y)
		m.ReadOnce = strip
	}
	m.Leads = g.Leads(m.Words.X, m.Words.Room)
	m.Earlier, m.Later = atlas.Ends(image.Rect(x, strip.Min.Y, split, strip.Max.Y), arrow)
	m.Stage = atlas.Column{X: (x + split) / 2, Room: m.Later.Min.X - m.Earlier.Max.X, TitleY: strip.Min.Y + stageDown}
	g.Mechanisms = m
}

// betweenJobs is what is left free under a group.
const betweenJobs = 18

// MechanismJobs are the places of groups with so many cards each.
func (g Geometry) MechanismJobs(counts []int) []MechanismJob {
	if g.Wide() {
		return g.jobsAcross(counts)
	}
	return g.jobsDown(counts)
}

// jobsAcross gives each group a line of its own; the last two share one. The first has fewer in
// it, whose names stand beside their drawings.
func (g Geometry) jobsAcross(counts []int) (out []MechanismJob) {
	const (
		first, apart                            = 176, 16
		art, artRoom, artIn, nameIn             = 20, 210, 12, 256
		nameDown, namePx, nameStep, nameUnder   = 72, 42, 48, 52
		inside, artDown, words                  = 12, 10, 142
		smallPx, smallStep, middleUp, stagesOff = 36, 38, 79, 16
		nameAir, nameSide                       = 14, 14
	)
	lines := [][]int{}
	for i := range counts {
		if i > 0 && i == len(counts)-1 {
			lines[len(lines)-1] = append(lines[len(lines)-1], i)
			continue
		}
		lines = append(lines, []int{i})
	}
	list := g.Mechanisms.List
	rest := (list.Dy() - atlas.HeadBar*len(lines) - betweenJobs*(len(lines)-1) - first) / max(1, len(lines)-1)
	y := list.Min.Y
	for row, line := range lines {
		high, all := rest, 0
		if row == 0 {
			high = first
		}
		for _, i := range line {
			all += counts[i]
		}
		each := float64(list.Dx()-apart*(len(line)-1)) / float64(max(1, all))
		x := float64(list.Min.X)
		for _, i := range line {
			job := MechanismJob{Bar: image.Rect(int(x), y, int(x+each*float64(counts[i])), y+atlas.HeadBar)}
			top := job.Bar.Max.Y
			for n := range counts[i] {
				box := image.Rect(int(x+each*float64(n)), top, int(x+each*float64(n+1)), top+high)
				c := MechanismCard{
					Box: box, Art: image.Rect(box.Min.X+inside, top+artDown, box.Max.X-inside, box.Max.Y-words),
					Name: atlas.Column{X: box.Min.X + box.Dx()/2, Room: box.Dx() - nameAir, TitleY: box.Max.Y - middleUp}, Middle: true,
					Px: smallPx, Step: smallStep, UnderY: box.Max.Y - stagesOff,
				}
				if row == 0 {
					c = MechanismCard{
						Box: box, Art: rect(box.Min.X+art, top+artIn, artRoom, high-artIn-artIn),
						Name: atlas.Column{X: box.Min.X + nameIn, Room: box.Dx() - nameIn - nameSide, TitleY: top + nameDown},
						Px:   namePx, Step: nameStep, Under: nameUnder,
					}
				}
				job.Cards = append(job.Cards, c)
			}
			out = append(out, job)
			x += each*float64(counts[i]) + apart
		}
		y += atlas.HeadBar + high + betweenJobs
	}
	return out
}

// jobsDown gives each group its rows under another's: three in a row while more than four are
// left, then the rest. The names stand beside their drawings.
func (g Geometry) jobsDown(counts []int) (out []MechanismJob) {
	const (
		most, less                       = 4, 3
		inside, after, side              = 12, 26, 34
		px, smallPx, step, under, higher = 36, 34, 40, 48, 10
	)
	art := [most + 1]int{1: 280, 2: 280, 3: 196, 4: 140}
	rowsOf := func(n int) (rows []int) {
		for ; n > most; n -= less {
			rows = append(rows, less)
		}
		return append(rows, n)
	}
	all := 0
	for _, n := range counts {
		all += len(rowsOf(n))
	}
	list := g.Mechanisms.List
	high := (list.Dy() - atlas.HeadBar*len(counts) - betweenJobs*(len(counts)-1)) / max(1, all)
	y := list.Min.Y
	for _, n := range counts {
		job := MechanismJob{Bar: image.Rect(list.Min.X, y, list.Max.X, y+atlas.HeadBar)}
		y = job.Bar.Max.Y
		for _, k := range rowsOf(n) {
			for i := range k {
				box := image.Rect(list.Min.X+list.Dx()*i/k, y, list.Min.X+list.Dx()*(i+1)/k, y+high)
				c := MechanismCard{
					Box: box, Art: rect(box.Min.X+inside, y+inside, art[k], high-inside-inside),
					Name: atlas.Column{X: box.Min.X + art[k] + after, Room: box.Dx() - art[k] - side, TitleY: y + high/2 - higher},
					Px:   smallPx, Step: step, Under: under,
				}
				if k == less {
					c.Px = px
				}
				job.Cards = append(job.Cards, c)
			}
			y += high
		}
		y += betweenJobs
		out = append(out, job)
	}
	return out
}
