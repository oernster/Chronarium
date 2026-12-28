package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// LabWords are where some sentences stand, down to WordsFoot.
type LabWords struct {
	Words                         atlas.Column
	WordsPx, WordsStep, WordsFoot int
}

// SteadinessPlaces is the page of how evenly a clock runs. Nothing is the place of the chart with
// its scale, for when there is no chart.
type SteadinessPlaces struct {
	Track   LabChart
	Series  []image.Rectangle
	Over    image.Rectangle
	Rows    LabRows
	Grounds LabGrounds
	Chart   LabChart
	Nothing image.Rectangle
	LabWords
}

func (g *Geometry) steadiness() {
	const series, foot, over, up, under = 4, 24, 22, 26, 10
	at := &g.Laboratory.Steadiness
	if g.Wide() {
		const x, w, gap, tall, rows, step, words, last = 1080, 1040, 16, 84, 490, 56, 716, 4
		at.Track = LabChart{Title: atlas.Column{X: atlas.Margin, Room: 960, TitleY: 206 - over}, Box: rect(150, 206, 850, 400)}
		at.Series = atlas.Grid(rect(x, atlas.PageTop, w, tall+gap+tall), 2, series/2, gap)
		at.Over = rect(x, 354, w, stepLow)
		at.Rows = LabRows{Column: atlas.Column{X: x, Room: w, TitleY: rows}, Step: step, Foot: rows + 3*step + foot, Px: atlas.KeyPx}
		at.LabWords = LabWords{Words: atlas.Column{X: x, Room: w, TitleY: words}, WordsPx: atlas.AxisPx, WordsStep: 42, WordsFoot: words + last*42 + under}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: 894}, Foot: g.End(), Px: atlas.AsidePx}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Margin, Room: 960, TitleY: 752 - up}, Box: rect(170, 752, 830, 460)}
	} else {
		const x, w, gap, tall, rows, step, words, last, chart = 820, 740, 12, 92, 936, 60, 1178, 3, 1376
		at.Track = LabChart{Title: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 206 - over}, Box: rect(170, 206, 1390, 380)}
		at.Series = atlas.Grid(rect(atlas.Side, 664, atlas.SideRoom, tall), series, 1, gap)
		at.Over = rect(atlas.Side, 776, atlas.SideRoom, stepHigh)
		at.Rows = LabRows{Column: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: rows}, Step: step, Foot: rows + 3*step + foot, Px: atlas.SmallPx}
		at.LabWords = LabWords{Words: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: words}, WordsPx: atlas.AsidePx, WordsStep: 44, WordsFoot: words + last*44 + under}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: chart - 44}, Foot: g.End(), Px: atlas.AsidePx}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Side, Room: 720, TitleY: chart - up}, Box: rect(200, chart, 570, 396)}
	}
	box := at.Chart.Box
	at.Nothing = image.Rect(at.Chart.Title.X, box.Min.Y, box.Max.X, box.Max.Y)
}

// TimeScalesPlaces is the page of an instant on four scales. Sets are the day, the month, the year,
// the hour, the minute and the second.
type TimeScalesPlaces struct {
	Table             image.Rectangle
	NameWide, ClockPx int // of the table: its first column and the size of a time
	Sets              []image.Rectangle
	Leap, Now         image.Rectangle
	Rows              LabRows
	Grounds           LabGrounds
	Chart             LabChart
	LabWords
}

func (g *Geometry) timeScales() {
	const sets, foot, up, under = 6, 24, 26, 10
	at := &g.Laboratory.TimeScales
	if g.Wide() {
		const x, w, gap, rows, step, words = 1080, 1040, 11, 569, 54, 783
		at.Table, at.NameWide, at.ClockPx = rect(atlas.Margin, atlas.PageTop, 1000, 480), 130, 37
		at.Sets = atlas.Grid(rect(x, atlas.PageTop, w, 3*(stepLow+gap)-gap), 2, sets/2, gap)
		at.Leap, at.Now = halves(rect(x, 435, w, stepLow))
		at.Rows = LabRows{Column: atlas.Column{X: x, Room: w, TitleY: rows}, Step: step, Foot: rows + 3*step + foot, Px: atlas.KeyPx}
		at.LabWords = LabWords{Words: atlas.Column{X: x, Room: w, TitleY: words}, WordsPx: atlas.AxisPx, WordsStep: 42, WordsFoot: words + 3*42 + under}
		at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: 961}, Foot: g.End(), Px: atlas.AsidePx, Along: true}
		at.Chart = LabChart{Title: atlas.Column{X: atlas.Margin, Room: 970, TitleY: 740 - up}, Box: rect(110, 740, 900, 460)}
		return
	}
	const x, w, gap, rows, step, words, chart = 820, 740, 16, 992, 58, 1226, 1390
	at.Table, at.NameWide, at.ClockPx = rect(atlas.Side, atlas.PageTop, atlas.SideRoom, 440), 220, 48
	at.Sets = atlas.Grid(rect(atlas.Side, 610, atlas.SideRoom, 2*(stepHigh+gap)-gap), 3, sets/3, gap)
	at.Leap, at.Now = halves(rect(atlas.Side, 834, atlas.SideRoom, stepHigh))
	at.Rows = LabRows{Column: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: rows}, Step: step, Foot: rows + 3*step + foot, Px: atlas.SmallPx}
	at.LabWords = LabWords{Words: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: words}, WordsPx: atlas.AxisPx, WordsStep: 42, WordsFoot: words + 2*42 + under}
	at.Grounds = LabGrounds{Column: atlas.Column{X: x, Room: w, TitleY: chart - 44}, Foot: g.End(), Px: atlas.AsidePx}
	at.Chart = LabChart{Title: atlas.Column{X: atlas.Side, Room: 710, TitleY: chart - up}, Box: rect(130, chart, 640, 384)}
}
