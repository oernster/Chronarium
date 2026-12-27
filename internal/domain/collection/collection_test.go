package collection

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/dates"
)

func some() *Atlas {
	return New([]Family{{ID: "pendulum"}, {ID: "atomic"}},
		[]Kind{{ID: "longcase", Family: "pendulum", Mechanisms: []string{"anchor"}}, {ID: "pulsar", Family: "atomic"}},
		[]Object{
			{ID: "a", Family: "pendulum", Kind: "longcase", Makers: []string{"tompion"}, Year: 1700, Dated: true},
			{ID: "b", Family: "pendulum", Country: "FR"},
		})
}

// FR-020, FR-021, FR-051: what belongs together is found from each side.
func TestWhatBelongsTogether(t *testing.T) {
	t.Parallel()
	a := some()
	ids := func(of []*Object) (out []string) {
		for _, o := range of {
			out = append(out, o.ID)
		}
		return out
	}
	for what, c := range map[string]struct{ got, want []string }{
		"a kind's objects":        {ids(a.OfKind("longcase")), []string{"a"}},
		"a family's objects":      {ids(a.OfFamily("pendulum")), []string{"a", "b"}},
		"a person's objects":      {ids(a.By("tompion")), []string{"a"}},
		"a kind that has no such": {ids(a.OfKind("pulsar")), nil},
		"what a country made":     {ids(a.MadeIn("FR")), []string{"b"}},
		"what is of no country":   {ids(a.MadeIn("")), []string{"a"}},
		"objects of no kind":      {ids(a.OfNoKind("pendulum")), []string{"b"}},
	} {
		if !slices.Equal(c.got, c.want) {
			t.Errorf("%s are %q", what, c.got)
		}
	}
	if k := a.KindsOf("pendulum"); len(k) != 1 || k[0].ID != "longcase" {
		t.Errorf("a family's kinds are %v", k)
	}
	if k := a.With("anchor"); len(k) != 1 || k[0].ID != "longcase" {
		t.Errorf("a mechanism's kinds are %v", k)
	}
	if a.Families.One("atomic") == nil {
		t.Error("a family is not found")
	}
}

// FR-022: a kind is shown by its object; without one by a photograph of its own, unless it is drawn.
func TestThePhotographOfAKind(t *testing.T) {
	t.Parallel()
	for want, k := range map[string]Kind{"a": {ID: "longcase", Object: "a"}, "kind-pulsar": {ID: "pulsar"}, "": {ID: "merkhet", Drawn: true}} {
		if got := k.Photograph(); got != want {
			t.Errorf("%s is shown by %q, not %q", k.ID, got, want)
		}
	}
}

// FR-024: the century of an object is counted from its year 1.
func TestCentury(t *testing.T) {
	t.Parallel()
	for year, want := range map[int]string{-1500: dates.BeforeOurEra, 1701: "18th"} {
		if got := (&Object{Year: year, Dated: true}).Century(); got != want {
			t.Errorf("%d is of the %s, not the %s", year, got, want)
		}
	}
	if got := (&Object{}).Century(); got != Undated {
		t.Errorf("no date is %q", got)
	}
}
