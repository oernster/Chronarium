package application

import (
	"slices"

	"remarkablepro-common/domain/outlines"
)

// Without are the pages of the mechanisms when the sketch of one is taken out of the list.
func (d *Desk) Without(id string) (MechanismsPage, MechanismPage) {
	left := slices.DeleteFunc(slices.Clone(sketches), func(s sketch) bool { return s.id == id })
	return d.mechanismsWith(left), d.mechanismWith(left)
}

// Sketches are the mechanisms on that list.
func Sketches() (of []string) {
	for _, s := range sketches {
		of = append(of, s.id)
	}
	return of
}

// StageTitle, TurnedBy and CreditOf are for tests.
var (
	StageTitle = stageTitle
	TurnedBy   = turnedBy
	CreditOf   = creditOf
)

// Marks is whether a part is named at a stage.
func Marks(part string, s outlines.Stage) bool {
	_, ok := partMark{part: part}.on(s)
	return ok
}
