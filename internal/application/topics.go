package application

import "remarkablepro-common/application/atlas"

// topic is a subject as the shared desk uses it; nil for the front page.
func (d *Desk) topic(s Subject) atlas.Topic[Page] {
	rest := plainTopic{Desk: d, of: s}
	switch s {
	case Collection:
		if d.OnAnObject() {
			return objectTopic{collectionTopic{rest}}
		}
		if d.page.Collection.View == WhereMade {
			return whereTopic{collectionTopic{rest}}
		}
		return collectionTopic{rest}
	case Mechanisms:
		return mechanismsTopic{rest}
	case Timeline:
		return timelineTopic{rest}
	case People:
		return peopleTopic{rest}
	case Principles:
		return principlesTopic{rest}
	case Laboratory:
		return laboratoryTopic{rest}
	}
	return nil
}

// plainTopic answers for a subject what its own topic does not.
type plainTopic struct {
	atlas.Bare
	*Desk
	of Subject
}
