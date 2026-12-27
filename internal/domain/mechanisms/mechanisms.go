// Package mechanisms is the parts of a clock that do one job each, with the drawings of those
// whose motion was worked out from a published construction.
package mechanisms

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Job is what a mechanism does (FR-030).
type Job int

// The jobs, in the order they are listed.
const (
	Drives Job = iota
	LetsGo
	KeepsTime
	Corrects
	Counts
	Jobs // how many there are
)

// String is the job's name.
func (j Job) String() string {
	return [Jobs]string{"What drives", "What lets go", "What keeps time", "What corrects", "What counts and strikes"}[j]
}

// Told is a few words of a source with the sentence they stand in.
type Told struct {
	Short string
	Words cited.Words
}

// Step is a sentence about the motion with the numbers of the drawn stages it is about, from 1;
// none where nothing is drawn.
type Step struct {
	Words  cited.Words
	Stages []int
}

// Form is a kind of a mechanism, as the mercury pendulum is of the compensated.
type Form struct {
	Name     string
	Explains []cited.Words
}

// Mechanism is one of them. Drives, Keeps and Counts are nil where no source says; Drawn names
// the construction its stages follow and is empty where it has none (FR-033).
type Mechanism struct {
	ID, Name              string
	Job                   Job
	Explains, Parts       []cited.Words
	Steps                 []Step
	Drives, Keeps, Counts *Told
	Disputed              []cited.Words // where sources differ on who made it or when (FR-053)
	Forms                 []Form
	Drawn                 string
}

// Said is the sentence for a drawn stage, counted from 1; nil where no source has one (FR-032).
func (m *Mechanism) Said(stage int) *cited.Words {
	for i := range m.Steps {
		for _, n := range m.Steps[i].Stages {
			if n == stage {
				return &m.Steps[i].Words
			}
		}
	}
	return nil
}

// List is the mechanisms, job by job.
type List struct {
	*keyed.List[Mechanism]
	drawings map[string]*Drawing
}

// New is a list of mechanisms with the drawings of some, by their IDs.
func New(all []Mechanism, drawings map[string]*Drawing) *List {
	return &List{keyed.New(all, func(m *Mechanism) string { return m.ID }), drawings}
}

// Drawing is that of a mechanism; nil where no motion is held.
func (l *List) Drawing(id string) *Drawing { return l.drawings[id] }

// Doing are the mechanisms that do a job.
func (l *List) Doing(j Job) []*Mechanism {
	return l.Where(func(m *Mechanism) bool { return m.Job == j })
}
