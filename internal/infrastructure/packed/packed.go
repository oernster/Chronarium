// Package packed holds the data built into the atlas. The files in data are the lists kept by
// hand; cmd/packchronarium holds each to the published sources and makes the photographs
// (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"path"

	"remarkablepro-common/domain/countries"
	outlines "remarkablepro-common/infrastructure/countries"
	"remarkablepro-common/infrastructure/photographs"

	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/laboratory"
	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/domain/past"
	"chronarium/internal/domain/people"
	"chronarium/internal/domain/principles"
)

// The files, with the folders of the drawings and of the photographs, both kept by the IDs of
// what they are of.
const (
	FamiliesFile     = "families.json"
	KindsFile        = "kinds.json"
	ObjectsFile      = "objects.json"
	MechanismsFile   = "mechanisms.json"
	MomentsFile      = "moments.json"
	PeopleFile       = "people.json"
	InstitutionsFile = "institutions.json"
	PrinciplesFile   = "principles.json"
	ClocksFile       = "clocks.json"
	RecordFile       = "utc-nist.json"
	LeapsFile        = "leap-seconds.json"
	Geometry         = "geometry"
	Photographs      = "photographs"

	under  = "data"
	ending = ".json"
)

//go:embed data
var files embed.FS

// ErrData is data that is not that of this atlas.
var ErrData = errors.New("not the data of Chronarium")

// Experiments are the IDs of those of the laboratory, in the order they are listed.
var Experiments = []string{"pendulum", "longitude", "quartz", "gears", "temperature", "relativity", "sky", "steadiness", "time-scales"}

// All is everything built in but the photographs.
type All struct {
	Collection *collection.Atlas
	Mechanisms *mechanisms.List
	Past       *past.Line
	People     *people.All
	Principles *principles.List
	Outlines   *countries.Outlines
	Readings   laboratory.Readings
}

// Load reads what is built in. A failure is a build defect, since the files are part of the
// binary.
func Load() (All, error) {
	in, err := fs.Sub(files, under)
	if err != nil {
		return All{}, err
	}
	return Read(in)
}

// Read reads the data in a folder. Whatever names another thing has to name one that is there.
func Read(in fs.FS) (All, error) {
	var (
		fs  []collection.Family
		ks  []collection.Kind
		os  []collection.Object
		ws  []mechanisms.Mechanism
		ms  []past.Moment
		ps  []people.Person
		is  []people.Institution
		rs  []principles.Principle
		cs  []principles.Clock
		lab laboratory.Readings
	)
	if err := errors.Join(read(in, FamiliesFile, &fs), read(in, KindsFile, &ks), read(in, ObjectsFile, &os), read(in, MechanismsFile, &ws), read(in, MomentsFile, &ms),
		read(in, PeopleFile, &ps), read(in, InstitutionsFile, &is), read(in, PrinciplesFile, &rs), read(in, ClocksFile, &cs), read(in, RecordFile, &lab.Record), read(in, LeapsFile, &lab.Leaps)); err != nil {
		return All{}, err
	}
	drawings := map[string]*mechanisms.Drawing{}
	for _, m := range ws {
		if m.Drawn == "" {
			continue
		}
		d := &mechanisms.Drawing{}
		if err := read(in, path.Join(Geometry, m.ID+ending), d); err != nil {
			return All{}, err
		}
		drawings[m.ID] = d
	}
	lands, err := outlines.Load()
	if err != nil {
		return All{}, err
	}
	all := All{Collection: collection.New(fs, ks, os), Mechanisms: mechanisms.New(ws, drawings), Past: past.New(ms), People: people.New(ps, is), Principles: principles.New(rs, cs), Outlines: lands, Readings: lab}
	return all, all.check()
}

func read(in fs.FS, name string, into any) error {
	raw, err := fs.ReadFile(in, name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrData, err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrData, name, err)
	}
	return nil
}

// Picture is the photograph of an object or of a person, whole for its page or small for a
// list.
func Picture(id string, small bool) (image.Image, error) {
	in, err := fs.Sub(files, path.Join(under, Photographs))
	if err != nil {
		return nil, err
	}
	return photographs.Read(in, id, small)
}
