package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/credits"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/outlines"

	"chronarium/internal/domain/mechanisms"
)

// MechanismsView is a page of this subject. What is kept has its number, so a new one goes at the end.
type MechanismsView int

const (
	AllMechanisms MechanismsView = iota
	OneMechanism
	mechanismsViews
)

// MechanismsAt is where the reader is among the mechanisms. Mechanism is the ID of the one last
// looked at, Stage the one of its stages showing, from 0.
type MechanismsAt struct {
	View      MechanismsView
	Mechanism string
	Stage     int
}

const (
	mechanismsDrawn = "Drawn for Chronarium. Each mechanism's page names the sources of its words and of its drawing."
	aMechanism      = "Mechanism"
	keyOfMechanisms = "mechanism-"
)

// mechanismsTopic is the desk as this subject uses it.
type mechanismsTopic struct{ plainTopic }

// one is the mechanism whose page shows; nil on the list.
func (t mechanismsTopic) one() *mechanisms.Mechanism {
	if t.page.Mechanisms.View == AllMechanisms {
		return nil
	}
	return t.Mechanisms.One(t.page.Mechanisms.Mechanism)
}

func (t mechanismsTopic) Heading() string {
	if m := t.one(); m != nil {
		return m.Name
	}
	return t.of.String()
}

// Called tells the stages of one mechanism apart among the bookmarks.
func (t mechanismsTopic) Called() string {
	if m := t.one(); m != nil && t.Mechanisms.Drawing(m.ID) != nil {
		return fmt.Sprintf("%s, stage %d", m.Name, t.page.Mechanisms.Stage+1)
	}
	return t.Heading()
}

func (t mechanismsTopic) Basis() string { return schematic }

func (t mechanismsTopic) Credits() string {
	if m := t.one(); m != nil {
		return creditOf(m)
	}
	return mechanismsDrawn
}

func (t mechanismsTopic) Reading() string {
	if m := t.one(); m != nil {
		return articleOf(m)
	}
	return ""
}

func (t mechanismsTopic) Mend(p *Page) {
	at := &p.Mechanisms
	bad := at.View < 0 || at.View >= mechanismsViews
	if bad || at.View == OneMechanism && t.Mechanisms.One(at.Mechanism) == nil {
		at.View = AllMechanisms
	}
	if at.Stage < 0 || at.Stage >= t.stages(at.Mechanism) {
		at.Stage = 0
	}
}

func (t mechanismsTopic) Enter() { t.page.Mechanisms.View = AllMechanisms }
func (t mechanismsTopic) Lead()  { t.Enter() }

// Step goes to the stage so many on; the last leads to the first (FR-032). What is drawn once
// has nowhere to go.
func (t mechanismsTopic) Step(n int) {
	at := &t.page.Mechanisms
	if all := t.stages(at.Mechanism); at.View == OneMechanism && all > 0 {
		at.Stage = (at.Stage + n + all) % all
	}
}

func (t mechanismsTopic) Matter() (atlas.Thing, bool) {
	m := t.one()
	if m == nil {
		return atlas.Thing{}, false
	}
	return atlas.Thing{Key: keyOfMechanisms + m.ID, Name: m.Name, Sort: aMechanism}, true
}

func (t mechanismsTopic) Entries() (out []atlas.Findable[Page]) {
	for _, m := range t.Mechanisms.All() {
		also := []string{articleOf(&m)}
		for _, f := range m.Forms {
			also = append(also, f.Name)
		}
		out = append(out, atlas.Findable[Page]{
			Name: m.Name, Under: t.of.String(), Also: also,
			Page: Page{Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: m.ID}},
		})
	}
	return out
}

func (t mechanismsTopic) Behind() (heading string, words []string) {
	words = []string{
		"Each mechanism is drawn for Chronarium. Those that move by stages follow the construction a book gives; their stages were worked out from it. None is a drawing of any one clock.",
		"The others have a plain sketch, which is not to scale. No motion is claimed for them.",
	}
	var said []cited.Words
	for _, m := range t.Mechanisms.All() {
		said = append(said, wordsOf(&m)...)
		if m.Drawn != "" {
			words = append(words, m.Name+": the proportions of "+m.Drawn+".")
		}
		if of := sketchOf(sketches, m.ID); of.where != "" {
			words = append(words, m.Name+": compared with "+of.checked()+".")
		}
	}
	return t.of.String(), append(words, credits.Sources(said)...)
}

// stages is how many a mechanism was worked out in; 0 for one drawn once.
func (d *Desk) stages(id string) int {
	if of := d.Mechanisms.Drawing(id); of != nil {
		return len(of.Stages)
	}
	return 0
}

// HowDrawn is what a mechanism has of a drawing.
type HowDrawn int

const (
	NotDrawn HowDrawn = iota // its words alone
	Sketched                 // one still drawing (FR-033)
	ByStages                 // worked out from a published construction (FR-032)
)

// how is what a mechanism has; from are the sketches there are.
func (d *Desk) how(id string, from []sketch) HowDrawn {
	switch {
	case d.stages(id) > 0:
		return ByStages
	case slices.ContainsFunc(from, func(s sketch) bool { return s.id == id }):
		return Sketched
	}
	return NotDrawn
}

// What a card says of one that does not move.
const (
	OneDrawing = "one drawing"
	NoDrawing  = "no drawing"
)

// MechanismsPage is all of them by the job they do (FR-030). Note says how many move.
type MechanismsPage struct {
	Jobs []JobGroup
	Note string
}

// JobGroup are those that do one job.
type JobGroup struct {
	Name string
	Of   []MechanismCard
}

// MechanismCard is one of them: At is its place among all; Works are the stage its card shows, of
// none for one that does not move.
type MechanismCard struct {
	ID, Name   string
	At, Stages int
	How        HowDrawn
	Works      outlines.Works
}

// TheMechanisms is that page.
func (d *Desk) TheMechanisms() MechanismsPage { return d.mechanismsWith(sketches) }

func (d *Desk) mechanismsWith(from []sketch) MechanismsPage {
	of, all, how := MechanismsPage{Jobs: make([]JobGroup, mechanisms.Jobs)}, d.Mechanisms.All(), map[HowDrawn]int{}
	for j := range of.Jobs {
		of.Jobs[j].Name = mechanisms.Job(j).String()
	}
	for i, m := range all {
		card := MechanismCard{ID: m.ID, Name: m.Name, At: i, Stages: d.stages(m.ID), How: d.how(m.ID, from), Works: d.small(m.ID)}
		how[card.How]++
		of.Jobs[m.Job].Of = append(of.Jobs[m.Job].Of, card)
	}
	of.Note = fmt.Sprintf("%d of the %d move by stages, one tap apart. ", how[ByStages], len(all))
	if how[NotDrawn] == 0 {
		of.Note += "The others have one drawing each."
	} else {
		of.Note += fmt.Sprintf("%d have one drawing each.", how[Sketched])
	}
	return of
}

// small is a mechanism half way through its stages, in the part of it that its card has room
// for; nothing for one that does not move.
func (d *Desk) small(id string) outlines.Works {
	of := d.Mechanisms.Drawing(id)
	if of == nil {
		return outlines.Works{}
	}
	const near, around = "near", 2
	view, ok := of.Views[near]
	fig := movingFigures[id]
	if !ok || fig.small == whole {
		view = of.Views[whole]
	}
	at := outlines.Works{Stage: view.Set(of.Stages[len(of.Stages)/2].Stage), Box: view.Box}
	if p := at.Stage.Of(fig.holds); p != nil { // the whole of that part shows, however wide
		at.Box[boxHead] = p.Shapes[0].Outline[0][1]
		for _, s := range p.Shapes {
			for _, q := range s.Outline {
				at.Box[boxLeft], at.Box[boxRight], at.Box[boxHead] = min(at.Box[boxLeft], q[0]-around), max(at.Box[boxRight], q[0]+around), max(at.Box[boxHead], q[1]+around)
			}
		}
	}
	return at
}

// The sides of a box.
const (
	boxLeft = iota
	boxFoot
	boxRight
	boxHead
)

// OpenMechanism shows the one at a place among all.
func (d *Desk) OpenMechanism(at int) { d.SeeMechanism(d.Mechanisms.All()[at].ID) }

// wordsOf are all that is told of a mechanism, what is disputed first (FR-053), then what it is,
// its parts, its forms and what it does that is of no one stage.
func wordsOf(m *mechanisms.Mechanism) []cited.Words {
	of := slices.Concat(m.Disputed, m.Explains, m.Parts)
	for _, s := range m.Steps {
		of = append(of, s.Words)
	}
	for _, f := range m.Forms {
		of = append(of, f.Explains...)
	}
	return of
}

// articleOf is the title of the article about a mechanism: of those its words are from, the one
// whose title has the most words of its name, the first of them where some have as many.
func articleOf(m *mechanisms.Mechanism) (title string) {
	most := -1
	for _, s := range cited.Sources(wordsOf(m)) {
		of, ok := strings.CutPrefix(s.Name, cited.FromWiki)
		if !ok {
			continue
		}
		same := 0
		for _, w := range strings.Fields(strings.ToLower(of)) {
			if slices.Contains(strings.Fields(strings.ToLower(m.Name)), w) {
				same++
			}
		}
		if same > most {
			most, title = same, of
		}
	}
	return title
}

// constructionOf is whose construction a drawing follows and the year of the book, as "F. J. Britten"
// and "1896".
func constructionOf(drawn string) (author, year string) {
	author, _, _ = strings.Cut(drawn, ",")
	return author, aYear.FindString(drawn)
}

// creditOf is the line that names the sources of a mechanism's page.
func creditOf(m *mechanisms.Mechanism) string {
	of := wordsOf(m)
	author, year := constructionOf(m.Drawn)
	line, same := "Drawn for Chronarium. Words: ", false
	if of := sketchOf(sketches, m.ID); of.where != "" {
		line = "Drawn for Chronarium, compared with " + of.where + ". Words: "
	}
	if m.Drawn != "" {
		line = "Drawing: after " + author + ", " + year + ", out of copyright. Words: "
	}
	var others []cited.Words
	for _, w := range of {
		if name, _, _ := strings.Cut(w.From.Name, ": "); !strings.HasPrefix(w.From.Name, cited.FromWiki) {
			if m.Drawn != "" && name == author {
				same = true
				continue
			}
			w.From.Name = name // the whole of it is among About these figures
		}
		others = append(others, w)
	}
	if same {
		line += "his book; "
	}
	return line + credits.Line(others) + "."
}
