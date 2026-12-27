package application_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/outlines"

	. "chronarium/internal/application"
	"chronarium/internal/domain/mechanisms"
)

const (
	anchor = "anchor_escapement"
	verge  = "verge_and_foliot"
)

// at opens a mechanism at a stage, counted from 1.
func at(id string, stage int) desk {
	d := opened()
	d.SeeMechanism(id)
	d.Move(stage - 1)
	return d
}

// FR-030: every mechanism stands once under the job it does. They are in the order of the drawings; each
// says in plain words how it is drawn.
func TestMechanismsByTheirJobs(t *testing.T) {
	t.Parallel()
	d := opened()
	var said []string
	seen := map[int]bool{}
	for _, j := range d.TheMechanisms().Jobs {
		said = append(said, fmt.Sprintf("%s %d", j.Name, len(j.Of)))
		for _, c := range j.Of {
			m := d.Mechanisms.All()[c.At]
			seen[c.At] = true
			if m.ID != c.ID || m.Job.String() != j.Name || c.Name != m.Name {
				t.Errorf("%s stands under %s", c.ID, j.Name)
			}
			moves := d.Mechanisms.Drawing(c.ID) != nil
			if (c.How == ByStages) != moves || (c.Stages > 0) != moves || (len(c.Works.Stage.Parts) > 0) != moves {
				t.Errorf("%s: %d stages, drawn %d", c.ID, c.Stages, c.How)
			}
		}
	}
	same(t, "the jobs", strings.Join(said, "; "), "What drives 3; What lets go 6; What keeps time 7; What corrects 3; What counts and strikes 5")
	same(t, "all of them", len(seen), len(d.Mechanisms.All()))
	others := "The others have one drawing each."
	if n := len(Sketches()); n < 16 {
		others = fmt.Sprintf("%d have one drawing each.", n)
	}
	same(t, "the line under them", d.TheMechanisms().Note, "8 of the 24 move by stages, one tap apart. "+others)
}

// FR-030: a card shows the whole of the part its mechanism is known by.
func TestACardHoldsItsAnchor(t *testing.T) {
	t.Parallel()
	for _, j := range opened().TheMechanisms().Jobs {
		for _, c := range j.Of {
			if c.ID != anchor {
				continue
			}
			for _, s := range c.Works.Stage.Of("anchor").Shapes {
				for _, p := range s.Outline {
					if p[0] < c.Works.Box[0] || p[0] > c.Works.Box[2] || p[1] > c.Works.Box[3] {
						t.Errorf("%v leaves %v", p, c.Works.Box)
					}
				}
			}
		}
	}
}

// FR-033: the sketches are of mechanisms that do not move, one of each.
func TestTheSketchesAreOfThoseThatStandStill(t *testing.T) {
	t.Parallel()
	d, seen := opened(), map[string]bool{}
	for _, id := range Sketches() {
		if d.Mechanisms.One(id) == nil || d.Mechanisms.Drawing(id) != nil || seen[id] {
			t.Errorf("%s is no mechanism that stands still or is there twice", id)
		}
		seen[id] = true
	}
}

// FR-033: a sketch taken out of the list is out of its card and its page; the words are left and
// the count says so.
func TestASketchIsLeftOutInOnePlace(t *testing.T) {
	t.Parallel()
	id := Sketches()[0]
	d := at(id, 1)
	all, one := d.Without(id)
	same(t, "the line", all.Note, fmt.Sprintf("8 of the 24 move by stages, one tap apart. %d have one drawing each.", len(Sketches())-1))
	same(t, "its page", one.How, NotDrawn)
	same(t, "its parts are not named", len(one.Marks), 0)
	same(t, "its words are left", len(one.Told) > 0, true)
	same(t, "with it", d.TheMechanism().How, Sketched)
	same(t, "with it its parts are named", len(d.TheMechanism().Marks) > 1, true)
}

// FR-031, FR-032, FR-034: the page of the approved drawing.
func TestTheAnchorAtItsFifthStage(t *testing.T) {
	t.Parallel()
	d := at(anchor, 5)
	of := d.TheMechanism()
	same(t, "its stage", fmt.Sprintf("%d of %d", of.Stage, of.Stages), "5 of 8")
	same(t, "the stage's name", of.Title, "The end of the swing: the pallet has pushed the wheel back (right pallet)")
	same(t, "the wheel", of.Wheel, "turns back")
	same(t, "what it follows", of.Follows, "Proportions after Britten, 1896. Not a drawing of any one clock.")
	same(t, "a source's sentence", strings.HasPrefix(of.Said, "The momentum of the pendulum continues"), true)
	same(t, "what drives it", of.Facts[0].Label+": "+of.Facts[0].Value, "Driven by: a coiled spring or a suspended weight")
	same(t, "what it goes by", of.Facts[1].Label+": "+of.Facts[1].Value, "Keeps time: pendulum")
	same(t, "a tooth is held", *of.Touch, d.Mechanisms.Drawing(anchor).Stages[4].Contacts[0])
	same(t, "the credit", d.Head().Credit, "Drawing: after F. J. Britten, 1896, out of copyright. Words: Wikipedia, CC BY-SA 4.0.")
	names := slices.Sorted(slices.Values(of.Also))
	same(t, "the ways on", strings.Join(names, ", "), "Longcase clock, Pendulum clock, Robert Hooke")
	same(t, "the article", d.Article(), "Anchor escapement")
}

// FR-032: the arrows step through every stage in turn, the last leading to the first and the
// first back to the last; one drawn once has nowhere to go.
func TestTheStagesGoRound(t *testing.T) {
	t.Parallel()
	d := at(anchor, 1)
	for n := range 8 {
		same(t, "the stage", d.TheMechanism().Stage, n+1)
		d.Move(1)
	}
	same(t, "after the last", d.TheMechanism().Stage, 1)
	d.Move(-1)
	same(t, "before the first", d.TheMechanism().Stage, 8)
	d = at("fusee", 2)
	same(t, "one drawn once", d.TheMechanism().Stages, 0)
	d = opened()
	d.Show(Mechanisms)
	d.Move(1)
	same(t, "all of them", d.Page().Mechanisms.Stage, 0)
}

// FR-032: a stage shows which way the wheel goes, as the proved cycle has it, with a way beside
// each part that moves and none beside one that rests.
func TestTheWaysAreThoseOfTheCycle(t *testing.T) {
	t.Parallel()
	d := opened()
	words := map[mechanisms.Way]string{mechanisms.Anticlockwise: "turns back", mechanisms.Still: "stands still", mechanisms.Clockwise: "turns forward"}
	for _, m := range d.Mechanisms.All() {
		drawing := d.Mechanisms.Drawing(m.ID)
		if drawing == nil {
			continue
		}
		d.SeeMechanism(m.ID)
		for i, s := range drawing.Stages {
			of := d.TheMechanism()
			if len(s.Contacts) > 0 {
				same(t, fmt.Sprint(m.ID, " ", i+1), of.Wheel, words[s.Wheel])
			}
			if s.Wheel == mechanisms.Still && len(s.Contacts) > 0 && len(of.Turns) > 2 {
				t.Errorf("%s, stage %d: %d ways while the wheel rests", m.ID, i+1, len(of.Turns))
			}
			for _, way := range of.Turns {
				if way[0] == way[len(way)-1] {
					t.Errorf("%s, stage %d: a way goes nowhere", m.ID, i+1)
				}
			}
			d.Move(1)
		}
	}
	// The near teeth of the crown wheel go to the right when it turns forward.
	for _, stage := range []int{1, 2} {
		of := at(verge, stage).TheMechanism()
		way := of.Turns[len(of.Turns)-1]
		same(t, "the crown wheel "+of.Wheel, way[0][0] < way[1][0], of.Wheel == "turns forward")
	}
}

// FR-031: at every stage each part is named once, at a place on it.
func TestEveryPartIsNamedWhereItIs(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Mechanisms.All() {
		drawing := d.Mechanisms.Drawing(m.ID)
		d.SeeMechanism(m.ID)
		names := map[string]bool{}
		for _, k := range d.TheMechanism().Marks {
			names[k.Name] = true
		}
		if len(names) < 2 && d.TheMechanism().How != NotDrawn {
			t.Errorf("%s has %d names", m.ID, len(names))
		}
		if drawing == nil {
			continue
		}
		for i := range drawing.Stages {
			of := d.TheMechanism()
			same(t, fmt.Sprintf("%s, stage %d: its names", m.ID, i+1), len(of.Marks), len(names))
			for _, k := range of.Marks {
				near := math.Inf(1)
				for _, p := range of.Works.Stage.Parts {
					q := p.Nearest(k.At)
					near = min(near, math.Hypot(q[0]-k.At[0], q[1]-k.At[1]))
				}
				if near > outlines.Line {
					t.Errorf("%s, stage %d: %s is marked %.1f beside the drawing", m.ID, i+1, k.Name, near)
				}
			}
			d.Move(1)
		}
	}
}

// FR-031: a part that is not in a stage is not named there.
func TestAPartThatIsNotThereIsNotNamed(t *testing.T) {
	t.Parallel()
	stage := opened().Mechanisms.Drawing(anchor).Stages[0].Stage
	same(t, "the anchor", Marks("anchor", stage), true)
	same(t, "a part of another", Marks("detent", stage), false)
}

// FR-032: no source has words for the stages of a train, which say how far its driver has turned.
func TestATrainSaysHowFarItHasTurned(t *testing.T) {
	t.Parallel()
	same(t, "at first", at("gear_train", 1).TheMechanism().Title, "The wheel of 80 has not turned yet")
	then := at("gear_train", 2)
	turned := then.Mechanisms.Drawing("gear_train").Stages[1].Turned[0]
	same(t, "then", then.TheMechanism().Title, "The wheel of 80 has turned "+TurnedBy(turned)+"°")
	same(t, "either way", TurnedBy(-0.75), "0.75")
	same(t, "to a thousandth", TurnedBy(1.0/3), "0.333")
	same(t, "a stage with no name", StageTitle(""), "")
}

// FR-031, FR-053: what is disputed is told first and all of it must stand; what is said of a
// stage stands with that stage alone; nothing is told twice.
func TestWhatIsTold(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, m := range d.Mechanisms.All() {
		d.SeeMechanism(m.ID)
		of := d.TheMechanism()
		disputed := 0
		for _, w := range m.Disputed {
			for _, s := range w.Sentences {
				same(t, m.ID+": what is disputed", of.Told[disputed], s)
				disputed++
			}
		}
		if of.Least < disputed || of.Least < min(1, len(of.Told)) {
			t.Errorf("%s: only %d must stand", m.ID, of.Least)
		}
		once := slices.Clone(of.Told)
		slices.Sort(once)
		same(t, m.ID+": each once", len(slices.Compact(once)), len(of.Told))
		for i := range max(1, of.Stages) {
			if w := m.Said(i + 1); w != nil && slices.Contains(of.Told, w.Sentences[0]) {
				t.Errorf("%s tells the words of stage %d apart from it", m.ID, i+1)
			}
		}
	}
}

// FR-031: what drives and what counts keeps no time: it is regulated.
func TestWhatKeepsNoTimeIsNotSaidToKeepIt(t *testing.T) {
	t.Parallel()
	of := at("fusee", 1).TheMechanism().Facts
	same(t, "the fusee", of[len(of)-1].Label, "Regulated by")
}

// FR-031: a way on leads to the kind of clock or to the person it names.
func TestFollowingAMechanism(t *testing.T) {
	t.Parallel()
	for i, name := range at(anchor, 1).TheMechanism().Also {
		d := at(anchor, 1)
		d.FollowMechanism(i)
		want := Collection
		if name == "Robert Hooke" {
			want = People
		}
		same(t, name, d.Page().Subject, want)
	}
}

// FR-030: a tap on a card opens it at its first stage; the subject opens on all of them.
func TestOpeningAMechanism(t *testing.T) {
	t.Parallel()
	d := at(verge, 3)
	d.Show(Mechanisms)
	same(t, "all of them", d.Page().Mechanisms.View, AllMechanisms)
	same(t, "its title", d.Head().Title, "Mechanisms")
	same(t, "no article", d.Article(), "")
	i := slices.IndexFunc(d.Mechanisms.All(), func(m mechanisms.Mechanism) bool { return m.ID == anchor })
	d.OpenMechanism(i)
	same(t, "the one tapped", d.Head().Title, "Anchor escapement")
	same(t, "its first stage", d.TheMechanism().Stage, 1)
}

// FR-006: a bookmark is called by its mechanism and stage; one kept from another build that names
// a stage there is not leads to the first and one that names no mechanism to all of them.
func TestABookmarkOfAMechanism(t *testing.T) {
	t.Parallel()
	d := opened(
		Page{Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: anchor, Stage: 4}},
		Page{Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: anchor, Stage: 80}},
		Page{Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: "fusee"}},
		Page{Subject: Mechanisms, Mechanisms: MechanismsAt{View: OneMechanism, Mechanism: "none"}},
	)
	var names []string
	rows, _ := d.Bookmarks()
	for _, b := range rows {
		names = append(names, b.Name)
	}
	same(t, "the bookmarks", strings.Join(names, "; "), "Anchor escapement, stage 5; Anchor escapement, stage 1; Fusee; Mechanisms")
}

// FR-031, FR-034: a credit names the author whose construction is drawn, once.
func TestTheCreditOfAMechanism(t *testing.T) {
	t.Parallel()
	britten := cited.Source{Name: "F. J. Britten: The Watch and Clock Makers' Handbook"}
	m := mechanisms.Mechanism{Drawn: "F. J. Britten, The Watch and Clock Makers' Handbook, 9th edition, 1896", Explains: []cited.Words{{Sentences: []string{"One."}, From: britten}}}
	same(t, "his words and his drawing", strings.HasPrefix(CreditOf(&m), "Drawing: after F. J. Britten, 1896, out of copyright. Words: his book; "), true)
	m.Drawn = ""
	same(t, "his words alone", strings.HasPrefix(CreditOf(&m), "Drawn for Chronarium. Words: F. J. Britten"), true)
}

// FR-007, FR-010: Find knows a mechanism by the names of its forms; what stands behind the subject
// names the book each drawing follows.
func TestFindingAMechanism(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Mechanisms)
	all := ""
	for _, b := range d.Figures().Body {
		all += b.Text + "\n"
	}
	for typed, name := range map[string]string{"gridiron": "Compensated pendulum", "count wheel": "Striking", "anchor esc": "Anchor escapement"} {
		found := slices.ContainsFunc(d.Find(typed).Rows, func(l atlas.Listed) bool { return l.Name == name })
		same(t, typed+" finds "+name, found, true)
	}
	for _, m := range d.Mechanisms.All() {
		if !strings.Contains(all, m.Drawn) {
			t.Errorf("%s: its book is not named", m.ID)
		}
		if m.Drawn == "" && (!strings.Contains(all, m.Name+": compared with ") || !strings.Contains(CreditOf(&m), "compared with ")) {
			t.Errorf("%s: the figure its sketch was compared with is not named", m.ID)
		}
	}
}
