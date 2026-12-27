// Package collection is the objects that measure time, the kinds they are of and the families
// the kinds belong to.
package collection

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"
)

// Family is the kinds that keep time by the same thing. Object is the ID of the one its card
// shows; empty where none is held.
type Family struct{ ID, Name, Keeps, Object string }

// First is when a kind is first known of, As its source writes it. About says that the source
// gives it as near, not as sure; Words are nil where the kind's own already say it.
type First struct {
	As    string
	Year  int
	About bool
	Words *cited.Words
}

// Kind is one sort of clock. Drives and Keeps are empty where no source says so. Picture is a
// photograph of the kind itself where no object is held; where there is none either it is Drawn.
// Shows is a few words for what is seen.
type Kind struct {
	ID, Name, Family string
	Also             []string
	Words            []cited.Words
	First            *First
	Research         bool // told as research, never as a clock in use (FR-062)
	Article          string
	Object           string // the one its page shows; empty where none is held
	Shows            string
	Drawn            bool
	Picture          *cited.Picture
	Drives, Keeps    string
	Mechanisms       []string
}

// itsOwn starts the key of a photograph that is of a kind and of no object.
const itsOwn = "kind-"

// Photograph is the key of the photograph that shows a kind: that of its object, else its own; empty
// where the kind is drawn.
func (k *Kind) Photograph() string {
	if k.Object != "" {
		return k.Object
	}
	if k.Drawn {
		return ""
	}
	return itsOwn + k.ID
}

// Object is one thing in a museum. A text is as its museum's record has it and empty where the
// record has nothing; Year is where it stands among the others, below 0 before our era.
type Object struct {
	ID, Name, Maker, Date, Place string
	Materials, Size              string
	Museum, Number               string
	Family, Kind, Region         string
	Country                      string // the code of the one it was made in; empty where none is recorded
	Year                         int
	Dated                        bool
	Is                           string // what the record says it is, as "original"
	Notice                       string // the word for what is not an original (FR-027); empty for one
	Strong                       bool   // its photograph is good enough for the front page
	Page, Record                 string // the address of its record and that record's licence
	Words                        *cited.Words
	Picture                      *cited.Picture // nil where none is good enough
	Makers                       []string       // the people its record names without doubt (FR-051)
}

// Undated is the century of what has none.
const Undated = "Not dated"

// Century is the one an object is from, as dates has it; Undated for none.
func (o *Object) Century() string {
	if !o.Dated {
		return Undated
	}
	return dates.Century(o.Year)
}

// Atlas is the families, the kinds and the objects, each in its order: the families from the sky
// to light, the objects by date with those of none last.
type Atlas struct {
	Families *keyed.List[Family]
	Kinds    *keyed.List[Kind]
	Objects  *keyed.List[Object]
}

// New is the atlas of these.
func New(families []Family, kinds []Kind, objects []Object) *Atlas {
	return &Atlas{
		Families: keyed.New(families, func(f *Family) string { return f.ID }),
		Kinds:    keyed.New(kinds, func(k *Kind) string { return k.ID }),
		Objects:  keyed.New(objects, func(o *Object) string { return o.ID }),
	}
}

// OfKind are the objects of a kind.
func (a *Atlas) OfKind(id string) []*Object {
	return a.Objects.Where(func(o *Object) bool { return o.Kind == id })
}

// OfFamily are the objects of a family, those of no one kind among them.
func (a *Atlas) OfFamily(id string) []*Object {
	return a.Objects.Where(func(o *Object) bool { return o.Family == id })
}

// OfNoKind are the objects of a family whose record does not tell their kind.
func (a *Atlas) OfNoKind(family string) []*Object {
	return a.Objects.Where(func(o *Object) bool { return o.Family == family && o.Kind == "" })
}

// By are the objects a person made.
func (a *Atlas) By(person string) []*Object {
	return a.Objects.Where(func(o *Object) bool { return slices.Contains(o.Makers, person) })
}

// MadeIn are the objects made in the country of a code; for no code those of no known country.
func (a *Atlas) MadeIn(country string) []*Object {
	return a.Objects.Where(func(o *Object) bool { return o.Country == country })
}

// KindsOf are the kinds of a family.
func (a *Atlas) KindsOf(family string) []*Kind {
	return a.Kinds.Where(func(k *Kind) bool { return k.Family == family })
}

// With are the kinds that have a mechanism.
func (a *Atlas) With(mechanism string) []*Kind {
	return a.Kinds.Where(func(k *Kind) bool { return slices.Contains(k.Mechanisms, mechanism) })
}
