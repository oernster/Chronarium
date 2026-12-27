package application

import (
	"chronarium/internal/domain/collection"
	"chronarium/internal/domain/mechanisms"
	"chronarium/internal/domain/people"
)

// onward is a page another leads to, with what opens it.
type onward struct {
	name string
	see  func()
}

func namesOf(ways []onward) (names []string) {
	for _, w := range ways {
		names = append(names, w.name)
	}
	return names
}

// ways are the pages of the things with these IDs, each under its name.
func ways[T any](ids []string, one func(id string) *T, name func(*T) string, see func(id string)) (out []onward) {
	for _, id := range ids {
		out = append(out, onward{name(one(id)), func() { see(id) }})
	}
	return out
}

func (d *Desk) toKinds(ids ...string) []onward {
	return ways(ids, d.Collection.Kinds.One, func(k *collection.Kind) string { return k.Name }, d.SeeKind)
}

func (d *Desk) toMechanisms(ids ...string) []onward {
	return ways(ids, d.Mechanisms.One, func(m *mechanisms.Mechanism) string { return m.Name }, d.SeeMechanism)
}

func (d *Desk) toPeople(ids ...string) []onward {
	return ways(ids, d.People.People.One, func(p *people.Person) string { return p.Name }, d.SeePerson)
}
