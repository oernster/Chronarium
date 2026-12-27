package application

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/outlines"

	"chronarium/internal/domain/mechanisms"
)

// MechanismPage is one mechanism (FR-031). Marks are its parts by their numbers, from 1; Turns the
// ways along which its parts are going. Stage counts from 1 of Stages, which is 0 where no motion
// is held (FR-033).
type MechanismPage struct {
	ID    string
	How   HowDrawn
	Works outlines.Works
	Marks []PartMark
	Turns [][]outlines.Point
	// Wheel says which way the escape wheel goes and Touch where a tooth of it is held; empty and
	// nil where there is none.
	Wheel string
	Touch *outlines.Point

	Stage, Stages int
	Title, Said   string   // of the stage; Said is empty where no source has a sentence for it
	Told          []string // of the mechanism; Least of them must stand there
	Least         int
	Facts         []atlas.Row
	Also          []string // what it leads to
	Follows       string   // what its proportions are after (FR-034)
}

// PartMark is a part by its name with a place on it, in the units of the drawing.
type PartMark struct {
	Name string
	At   outlines.Point
}

const (
	notOneClock = " Not a drawing of any one clock."
	sketchSays  = "A plain sketch, not to scale."
)

// TheMechanism is that page.
func (d *Desk) TheMechanism() MechanismPage { return d.mechanismWith(sketches) }

func (d *Desk) mechanismWith(from []sketch) MechanismPage {
	m, stage := d.Mechanisms.One(d.page.Mechanisms.Mechanism), d.page.Mechanisms.Stage
	of := MechanismPage{ID: m.ID, How: d.how(m.ID, from), Facts: factsOf(m), Also: namesOf(d.waysFromMechanism(m)), Follows: sketchSays + notOneClock}
	switch of.How {
	case ByStages:
		drawing := d.Mechanisms.Drawing(m.ID)
		author, year := constructionOf(m.Drawn)
		of.Follows = "Proportions after " + author[strings.LastIndex(author, " ")+1:] + ", " + year + "." + notOneClock
		of.Stage, of.Stages = stage+1, len(drawing.Stages)
		of.drawn(movingFigures[m.ID], drawing, stage)
		if w := m.Said(stage + 1); w != nil {
			of.Said = strings.Join(w.Sentences, " ")
		}
	case Sketched:
		of.Works.Box = sketchBox
		of.Marks = sketchOf(from, m.ID).marks
	}
	of.Told, of.Least = toldOfMechanism(m)
	return of
}

// drawn sets what a stage of a drawing shows.
func (of *MechanismPage) drawn(fig movingFigure, d *mechanisms.Drawing, stage int) {
	view, now := d.Views[whole], d.Stages[stage]
	of.Works = outlines.Works{Stage: view.Set(now.Stage), Box: view.Box}
	if fig.box != ([4]float64{}) {
		of.Works.Box = fig.box
	}
	for _, m := range fig.marks {
		if arbor, ok := fig.hands[m.part]; ok {
			m = m.handed(now.Turned[arbor])
		}
		if at, ok := m.on(of.Works.Stage); ok {
			of.Marks = append(of.Marks, PartMark{Name: m.name, At: at})
		}
	}
	for _, t := range fig.turns {
		if way := t.way(d, stage); way != mechanisms.Still {
			of.Turns = append(of.Turns, t.along(way))
		}
	}
	of.Title = stageTitle(now.Name)
	if len(now.Contacts) > 0 {
		of.Touch = &now.Contacts[0]
		of.Wheel = [...]string{"turns back", "stands still", "turns forward"}[now.Wheel-mechanisms.Anticlockwise]
	}
	if len(now.Turned) > 0 { // no source has a word for the stages of a train
		of.Title = "The " + fig.driver + " has not turned yet"
		if turned := turnedBy(now.Turned[0]); turned != "0" {
			of.Title = "The " + fig.driver + " has turned " + turned + "°"
		}
	}
}

// turnedBy is how far something has turned, whichever way, to a thousandth.
func turnedBy(v float64) string {
	const thousand = 1000
	return strconv.FormatFloat(math.Round(math.Abs(v)*thousand)/thousand, 'f', -1, 64)
}

// stageTitle is words with a capital first.
func stageTitle(words string) string {
	first, n := utf8.DecodeRuneInString(words)
	if n == 0 {
		return ""
	}
	return string(unicode.ToUpper(first)) + words[n:]
}

// toldOfMechanism are the sentences told of a mechanism, each once, with how many must stand on its page:
// all of what is disputed (FR-053), else one. What is said of a stage stands with that stage alone.
func toldOfMechanism(m *mechanisms.Mechanism) (of []string, least int) {
	staged := map[string]bool{}
	for _, s := range m.Steps {
		if len(s.Stages) > 0 {
			for _, w := range s.Words.Sentences {
				staged[w] = true
			}
		}
	}
	for _, w := range wordsOf(m) {
		for _, s := range w.Sentences {
			if !staged[s] && !slices.Contains(of, s) {
				of = append(of, s)
			}
		}
	}
	for _, w := range m.Disputed {
		least += len(w.Sentences)
	}
	return of, min(max(1, least), len(of))
}

// factsOf are what drives a mechanism and what it goes by. In what drives and in what counts
// that is no keeper of time.
func factsOf(m *mechanisms.Mechanism) (of []atlas.Row) {
	keeps := "Keeps time"
	if m.Job == mechanisms.Drives || m.Job == mechanisms.Counts {
		keeps = "Regulated by"
	}
	if m.Drives != nil {
		of = append(of, atlas.Plain("Driven by", m.Drives.Short))
	}
	if m.Keeps != nil {
		of = append(of, atlas.Plain(keeps, m.Keeps.Short))
	}
	return of
}

// waysFromMechanism are the kinds of clock that have a mechanism, then the people joined to it.
func (d *Desk) waysFromMechanism(m *mechanisms.Mechanism) (out []onward) {
	for _, k := range d.Collection.With(m.ID) {
		out = append(out, d.toKinds(k.ID)...)
	}
	for _, p := range d.People.With(m.ID) {
		out = append(out, d.toPeople(p.ID)...)
	}
	return out
}

// FollowMechanism opens the page of that place among those the mechanism showing leads to.
func (d *Desk) FollowMechanism(i int) {
	d.waysFromMechanism(d.Mechanisms.One(d.page.Mechanisms.Mechanism))[i].see()
}
