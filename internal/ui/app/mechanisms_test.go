package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"chronarium/internal/application"
	"chronarium/internal/ui/paint"
)

func (p drawn) Mechanisms(h worded.Head, of application.MechanismsPage) atlas.Drawn {
	return p.Said(p.Painter.Mechanisms(h, of), "mechanisms: %d jobs", len(of.Jobs))
}

func (p drawn) Mechanism(h worded.Head, of application.MechanismPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Mechanism(h, of, says), "mechanism: %s, stage %d of %d", of.ID, of.Stage, of.Stages)
}

// The places of the anchor escapement and of the fusee among all.
const (
	anchorAt = 4
	fuseeAt  = 1
)

// FR-001, FR-008, FR-030: the subject opens from its tile, turns with the tablet and leads back
// to the front page; a tap on a card opens its mechanism and the list is one tap back.
func TestMechanismsOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Mechanisms)
	r.Sees("mechanisms: 5 jobs")
	r.Does(paint.OpenMechanism, fuseeAt)
	r.Sees("mechanism: fusee, stage 0 of 0")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("mechanisms: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("mechanisms: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-031, FR-032: the arrows step through the stages, the last leading to the first; a stage is
// kept when the tablet turns and a link leads to a kind of clock.
func TestAMechanismMoves(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Mechanisms)
	r.Sees("mechanisms: ")
	r.Does(paint.OpenMechanism, anchorAt)
	r.Sees("mechanism: anchor_escapement, stage 1 of 8")
	r.Does(atlas.Move, -1)
	r.Sees("mechanism: anchor_escapement, stage 8 of 8")
	r.Does(atlas.Move, 1)
	r.Sees("mechanism: anchor_escapement, stage 1 of 8")
	r.Does(atlas.Move, 1)
	r.Sees("mechanism: anchor_escapement, stage 2 of 8")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("mechanism: anchor_escapement, stage 2 of 8")
	r.Does(paint.FollowMechanism, 0)
	r.Sees("kind: pendulum")
}
