package packed

import (
	"errors"
	"testing"
	"testing/fstest"

	"remarkablepro-common/domain/outlines"

	"chronarium/internal/domain/mechanisms"
)

// load is what is built in.
func load(t *testing.T) All {
	t.Helper()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// FR-020, FR-023, FR-030, FR-040, FR-050, FR-060, FR-063: what is built in reads and holds
// together; whatever is said to be photographed is.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	all := load(t)
	for what, c := range map[string]struct{ got, want int }{
		"families": {len(all.Collection.Families.All()), 13}, "kinds": {len(all.Collection.Kinds.All()), 60}, "objects": {len(all.Collection.Objects.All()), 200},
		"mechanisms": {len(all.Mechanisms.All()), 20}, "moments": {len(all.Past.All()), 100}, "people": {len(all.People.People.All()), 35},
		"institutions": {len(all.People.Institutions.All()), 10}, "principles": {len(all.Principles.All()), 30}, "clocks": {len(all.Principles.Clocks), 17},
		"points of the record": {len(all.Readings.Record.Nanoseconds), 439}, "leap seconds": {len(all.Readings.Leaps.Leaps()), 27},
	} {
		if c.got < c.want {
			t.Errorf("%d %s, under %d", c.got, what, c.want)
		}
	}
	photographed := func(id string) {
		for _, small := range []bool{true, false} {
			if _, err := Picture(id, small); err != nil {
				t.Errorf("%s: %v", id, err)
			}
		}
	}
	for _, o := range all.Collection.Objects.All() {
		if o.Picture != nil {
			photographed(o.ID)
		}
	}
	for _, k := range all.Collection.Kinds.All() {
		if !k.Drawn {
			photographed(k.Photograph())
		}
	}
	for _, p := range all.People.People.All() {
		if p.Portrait != nil {
			photographed(p.ID)
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
}

// Files that are missing, no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	folder := func(name, body string) fstest.MapFS {
		in := fstest.MapFS{}
		for _, f := range []string{FamiliesFile, KindsFile, ObjectsFile, MechanismsFile, MomentsFile, PeopleFile, InstitutionsFile, PrinciplesFile, ClocksFile} {
			in[f] = &fstest.MapFile{Data: []byte("[]")}
		}
		for _, f := range []string{RecordFile, LeapsFile} {
			in[f] = &fstest.MapFile{Data: []byte("{}")}
		}
		in[name] = &fstest.MapFile{Data: []byte(body)}
		return in
	}
	if _, err := Read(folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "How": "made"}]`)); err != nil {
		t.Errorf("good data: %v", err)
	}
	bare := folder(KindsFile, `[{"ID": "a", "Family": "b", "Shows": "one"}]`)
	bare[FamiliesFile] = &fstest.MapFile{Data: []byte(`[{"ID": "b"}]`)}
	apart := folder(KindsFile, `[{"ID": "a", "Family": "b", "Object": "o"}]`)
	apart[FamiliesFile] = &fstest.MapFile{Data: []byte(`[{"ID": "b"}, {"ID": "c"}]`)}
	apart[ObjectsFile] = &fstest.MapFile{Data: []byte(`[{"ID": "o", "Family": "c", "Kind": "a"}]`)}
	abroad := folder(ObjectsFile, `[{"ID": "o", "Family": "b", "Country": "XX"}]`)
	abroad[FamiliesFile] = &fstest.MapFile{Data: []byte(`[{"ID": "b"}]`)}
	stage := folder(MechanismsFile, `[{"ID": "anchor", "Drawn": "a book", "Steps": [{"Stages": [2]}]}]`)
	stage[Geometry+"/anchor.json"] = &fstest.MapFile{Data: []byte(`{"Stages": [{}]}`)}
	for what, in := range map[string]fstest.MapFS{
		"no files": {}, "no data": folder(ObjectsFile, "{"), "a family": folder(KindsFile, `[{"ID": "a", "Family": "b"}]`), "a kind with nothing to show": bare, "an object apart from its kind": apart, "a country that is on no map": abroad,
		"a sort of event": folder(MomentsFile, `[{"ID": "a", "Region": "Europe", "How": "dreamt"}]`), "a kind": folder(PrinciplesFile, `[{"ID": "a", "Kinds": ["b"]}]`),
		"an experiment": folder(PrinciplesFile, `[{"ID": "a", "Experiment": "b"}]`), "a job": folder(MechanismsFile, `[{"ID": "a", "Job": 9}]`),
		"a record with no time between its points": folder(RecordFile, `{"Nanoseconds": [1]}`), "two leap seconds at once": folder(LeapsFile, `{"Steps": [{"From": {"Year": 1972, "Month": 1, "Day": 1}, "Ahead": 10}, {"From": {"Year": 1973, "Month": 1, "Day": 1}, "Ahead": 12}], "Ends": {"Year": 1974, "Month": 1, "Day": 1}}`),
		"a list that ends before its steps": folder(LeapsFile, `{"Steps": [{"From": {"Year": 1972, "Month": 1, "Day": 1}, "Ahead": 10}], "Ends": {"Year": 1971, "Month": 1, "Day": 1}}`),
		"a gap after the list":              folder(LeapsFile, `{"Steps": [{"From": {"Year": 1972, "Month": 1, "Day": 1}, "Ahead": 10}], "Ends": {"Year": 1973, "Month": 1, "Day": 1}, "Continuous": {"Year": 1973, "Month": 1, "Day": 2}}`),
		"no drawing":                        folder(MechanismsFile, `[{"ID": "a", "Drawn": "a book"}]`), "no such stage": stage,
	} {
		if _, err := Read(in); !errors.Is(err, ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
	}
}

// FR-032, NFR-GEOMETRY-001: in every stage of every drawing no two parts of a plane lie over each other by more
// than the width of the line round them; the views show planes that are there.
func TestNoPartLiesInAnother(t *testing.T) {
	t.Parallel()
	all, drawn := load(t), 0
	for _, m := range all.Mechanisms.All() {
		d := all.Mechanisms.Drawing(m.ID)
		if d == nil {
			continue
		}
		drawn++
		t.Run(m.ID, func(t *testing.T) {
			t.Parallel()
			if d.Source == "" || len(d.Stages) < 2 || len(d.Views) == 0 {
				t.Errorf("%d stages and %d views from %q", len(d.Stages), len(d.Views), d.Source)
			}
			for i, s := range d.Stages {
				if deep, a, b := s.Clash(); deep > outlines.Line {
					t.Errorf("at stage %d %s lies %.2f in %s", i+1, a, deep, b)
				}
			}
		})
	}
	if drawn != 8 {
		t.Errorf("%d mechanisms are drawn in motion", drawn)
	}
}

// FR-032: the wheel of the deadbeat escapement never turns back; that of the anchor does.
func TestTheRecoil(t *testing.T) {
	t.Parallel()
	all := load(t)
	ways := func(id string) map[mechanisms.Way]bool {
		seen := map[mechanisms.Way]bool{}
		for _, s := range all.Mechanisms.Drawing(id).Stages {
			seen[s.Wheel] = true
		}
		return seen
	}
	if w := ways("deadbeat_escapement"); w[mechanisms.Clockwise] && w[mechanisms.Anticlockwise] || !w[mechanisms.Still] {
		t.Errorf("the deadbeat's wheel turns %v", w)
	}
	if w := ways("anchor_escapement"); !w[mechanisms.Clockwise] || !w[mechanisms.Anticlockwise] {
		t.Errorf("the anchor's wheel turns %v", w)
	}
}
