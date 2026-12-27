package laboratory

import (
	"fmt"
	"math"
	"testing"

	"remarkablepro-common/domain/outlines"
)

// staged are the wheels of a train as the parts of a drawing.
func staged(wheels []Wheel) (s outlines.Stage) {
	for i, w := range wheels {
		s.Parts = append(s.Parts, outlines.Part{Name: fmt.Sprint(i + 1), Body: fmt.Sprint(w.Arbor), Plane: fmt.Sprint(w.Plane), Shapes: []outlines.Shape{w.Shape}})
	}
	return s
}

// NFR-GEOMETRY-001, FR-077: whatever the teeth, no wheel lies in the next at any point of a turn
// from one tooth to the next.
func TestTheTeethMeshWithoutClash(t *testing.T) {
	t.Parallel()
	const steps, most = 6, .01 // of a unit: a tooth is more than one across
	sizes := []int{6, 7, 8, 12, 25, 40, 120}
	for _, a := range sizes {
		for _, b := range sizes {
			train := Train{Teeth: [MostWheels]int{a, b, 10, 36}, Wheels: 4, Shared: true}
			for i := range steps {
				turned := Degrees(360 / float64(a) * float64(i) / steps)
				if deep, x, y := staged(train.Set(turned)).Clash(); deep > most {
					t.Errorf("%d into %d turned %.2f: %s lies %.3f in %s", a, b, turned, x, deep, y)
				}
			}
		}
	}
	bad := Train{Teeth: [MostWheels]int{12, 36}, Wheels: 2}.Set(0)
	bad[1].Shape = cutWheel(36, pitch, right, bad[1].At).Shape // a tooth where the first has one
	if deep, _, _ := staged(bad).Clash(); deep <= most {
		t.Errorf("a wheel out of step lies only %.3f in the other", deep)
	}
}

// FR-077: each wheel has as many teeth as it is given, stands where its pitch circle meets that
// of the wheel before it and is on the arbor and at the depth the train says.
func TestTheWheelsStandInARow(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		train  Train
		across []float64
		arbors []int
		planes []int
	}{
		{Train{Teeth: [4]int{12, 36, 10, 40}, Wheels: 4, Shared: true}, []float64{0, 24, 24, 49}, []int{0, 1, 1, 2}, []int{0, 0, 1, 1}},
		{Train{Teeth: [4]int{12, 36, 10, 40}, Wheels: 4}, []float64{0, 24, 47, 72}, []int{0, 1, 2, 3}, []int{0, 0, 0, 0}},
		{Train{Teeth: [4]int{12, 36, 10, 40}, Wheels: 2, Shared: true}, []float64{0, 24}, []int{0, 1}, []int{0, 0}},
	} {
		for i, w := range c.train.Set(4) {
			if w.At[0] != c.across[i] || w.At[1] != 0 || w.Arbor != c.arbors[i] || w.Plane != c.planes[i] || w.Teeth != c.train.Teeth[i] {
				t.Errorf("wheel %d of %+v stands at %v on arbor %d in plane %d", i+1, c.train, w.At, w.Arbor, w.Plane)
			}
			if n := peaks(w); n != w.Teeth {
				t.Errorf("a wheel of %d has %d teeth", w.Teeth, n)
			}
			if wide := len(w.Shape.Holes) > 1; wide != (w.Teeth > crossed) {
				t.Errorf("a wheel of %d has %d holes", w.Teeth, len(w.Shape.Holes))
			}
		}
	}
}

// peaks counts the times the outline of a wheel crosses its pitch circle outwards.
func peaks(w Wheel) (n int) {
	far := func(p outlines.Point) bool {
		return math.Hypot(p[0]-w.At[0], p[1]-w.At[1]) > float64(w.Teeth)/2+pointTo/10
	}
	for i, p := range w.Shape.Outline {
		if !far(p) && far(w.Shape.Outline[(i+1)%len(w.Shape.Outline)]) {
			n++
		}
	}
	return n
}
