package paint

import (
	"image"
	"math"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"chronarium/internal/application"
	"chronarium/internal/ui/layout"
	"chronarium/internal/ui/theme"
)

// The bob of a pendulum on a page and the way it takes, which is that much outside it.
const (
	labBob     = 44
	labOver    = 24 // from the bob to the way
	labPathOut = labBob + labOver
	labHead    = 22 // of an arrow at an end of the way
)

// swinging is a pendulum at the end of its swing, true to the angle.
type swinging struct {
	hang             labPoint
	long, swing, bob float64
}

// end is a place so far down the rod, the swing in degrees to the right.
func (p swinging) end(swing, far float64) labPoint { return labAt(p.hang, far, 180-swing) }

// pendulum draws it with where it hangs at rest, its other end and the way between.
func (s *sheet) pendulum(p swinging) {
	const (
		beam, up, tall, edge    = 130, 26, 22, 4
		on, off, thin, rod      = 14, 12, 4, 9
		way, over, pivot, round = 6, 9, 10, 5
	)
	x, y := int(p.hang[0]), int(p.hang[1])
	s.Panel(image.Rect(x-beam, y-up, x+beam, y-up+tall), 0, edge, theme.Quiet, theme.Black)
	dashes := atlas.Dashes{On: on, Off: off}
	for _, a := range []float64{0, -p.swing} {
		s.Dashed([]labPoint{p.hang, p.end(a, p.long-p.bob)}, thin, dashes, theme.Black)
		ghost := p.end(a, p.long)
		s.Disc(ghost[0], ghost[1], p.bob, theme.White)
		s.Dashed(labArc(ghost, p.bob, 0, 360), thin, dashes, theme.Black)
	}
	path := labArc(p.hang, p.long+p.bob+labOver, 180+p.swing, 180-p.swing)
	s.labLine(path, way, theme.Path)
	last := len(path) - 1
	for _, e := range [][2]labPoint{{path[last-1], path[last]}, {path[1], path[0]}} {
		long := math.Hypot(e[1][0]-e[0][0], e[1][1]-e[0][1])
		tip := labPoint{e[1][0] + (e[1][0]-e[0][0])/long*over, e[1][1] + (e[1][1]-e[0][1])/long*over}
		s.labTip(e[0], tip, labHead, theme.Path)
	}
	bob := p.end(p.swing, p.long)
	s.Line(p.hang[0], p.hang[1], bob[0], bob[1], rod, theme.Black)
	s.Disc(bob[0], bob[1], p.bob+round/2, theme.Black)
	s.Disc(bob[0], bob[1], p.bob-round/2, theme.Bob)
	s.Disc(p.hang[0], p.hang[1], pivot, theme.Black)
}

// Pendulum draws the page of that experiment (FR-073, FR-074).
func (p *Painter) Pendulum(h worded.Head, of application.PendulumPage) atlas.Drawn {
	const (
		earth, moon, mars = 8, 6, 6
		on, off, short    = 24, 12, 8
	)
	s, at := p.head(h), p.g.Laboratory.Pendulum
	s.Card(at.Drawing)
	s.pendulumDrawn(of, at)
	s.setting(at.Length, of.Long)
	s.setting(at.Swing, of.Wide)
	if at.Gravity.Room > 0 {
		s.Label("Gravity", image.Pt(at.Gravity.X, at.Gravity.TitleY), at.Gravity.Room, atlas.AppNamePx, canvas.Sans, canvas.Middle)
	}
	for i, w := range of.Worlds {
		s.Choice(at.Worlds[i], w, i == int(of.World), HangOn, i)
	}
	s.setting(at.Period, of.Wanted)
	s.labRows(of.Rows, at.Rows)
	s.grounds(of.Grounds, at.Grounds)
	s.chart(of.Chart, at.Chart, []labLook{
		{width: earth, col: theme.Black}, {width: moon, col: theme.Path, dashes: atlas.Dashes{On: on, Off: off}}, {width: mars, col: theme.Path, dashes: atlas.Dashes{On: short, Off: off}},
	})
	s.beside(application.Pendulum)
	return s.Finish(h)
}

// pendulumDrawn draws the pendulum that is set in its place with its angle, its length and the
// gravity it hangs in. The rod is shorter where a wide swing would leave the drawing.
func (s *sheet) pendulumDrawn(of application.PendulumPage, at layout.PendulumPlaces) {
	const (
		edge              = 14 // from the way to the edge of the drawing
		small, wide       = 20, 60
		third             = 3
		px                = atlas.SmallPx
		arc, line, out    = .42, 6, 46
		aside, drop       = 28, 14
		along, low, rise  = .62, .74, 6
		under, back       = labBob + 52, 16
		words, room, step = 24, 260, 52
		top, pullPx       = 60, atlas.AxisPx
		pullX, from, to   = 70, 190, 330
		thick, head       = 9, 30
	)
	p := swinging{hang: labPoint{float64(at.Hangs.X), float64(at.Hangs.Y)}, long: float64(at.Long), swing: float64(of.Swing), bob: labBob}
	free := float64(min(at.Hangs.X-at.Drawing.Min.X, at.Drawing.Max.X-at.Hangs.X) - edge)
	p.long = min(p.long, free/math.Sin(p.swing*math.Pi/180)-labPathOut)
	s.pendulum(p)

	say := func(words string, at labPoint, dx, dy int, a canvas.Anchor) {
		s.Haloed(words, image.Pt(int(at[0])+dx, int(at[1])+dy), px, canvas.SansBold, a)
	}
	s.labLine(labArc(p.hang, p.long*arc, 180, 180-p.swing), line, theme.Marked)
	if p.swing < small {
		say(of.Angle, p.end(p.swing, p.long*arc), aside, drop, canvas.Start)
		say(of.Length, p.end(p.swing, p.long*low), aside, -rise, canvas.Start)
	} else if p.swing <= wide {
		say(of.Angle, p.end(p.swing/2, p.long*arc+out), 0, drop, canvas.Middle)
		say(of.Length, p.end(p.swing, p.long*along), aside, -rise, canvas.Start)
	} else {
		// The length is under the bob, its end just inside the way; the angle keeps clear of it.
		say(of.Angle, p.end(p.swing/third, p.long*arc+out), 0, drop, canvas.Middle)
		low, way := p.end(p.swing, p.long)[1]+under-p.hang[1], p.long+labPathOut
		say(of.Length, labPoint{p.hang[0] + math.Sqrt(way*way-low*low), p.hang[1] + low}, -back, 0, canvas.End)
	}

	// The world and its pull stand at the top left; at the foot where the bob comes by there.
	d := at.Drawing
	x, y, pull := d.Min.X+words, d.Min.Y+top, image.Rect(d.Min.X+pullX, d.Min.Y+from, d.Min.X+pullX, d.Min.Y+to)
	taken := image.Rect(d.Min.X, d.Min.Y, d.Min.X+room, d.Min.Y+top+step+drop).Inset(-drop)
	for _, q := range append(labArc(p.hang, p.long+labPathOut, 180, 180+p.swing), labArc(p.end(-p.swing, p.long), labBob, 0, 360)...) {
		at := image.Pt(int(q[0]), int(q[1]))
		if at.In(taken) || at.In(pull.Inset(-head)) {
			y = d.Max.Y - words - step
			pull = image.Rect(d.Max.X-pullX, d.Max.Y-words-(to-from), d.Max.X-pullX, d.Max.Y-words)
			break
		}
	}
	s.Label(of.Worlds[of.World], image.Pt(x, y), room, px, canvas.SansBold, canvas.Start)
	s.Label(of.Pull, image.Pt(x, y+step), room, pullPx, canvas.Sans, canvas.Start)
	s.labArrow(labPoint{float64(pull.Min.X), float64(pull.Min.Y)}, labPoint{float64(pull.Max.X), float64(pull.Max.Y)}, thick, head, theme.Marked)
}
