package paint

import "remarkablepro-common/ui/atlas"

// Where the acts of each subject's own pages start; they are beside those pages.
const (
	CollectionActs = atlas.Own + atlas.Each*iota
	ObjectActs     // an object's page and the objects side by side
	MechanismsActs
	TimelineActs
	PeopleActs
	PrinciplesActs
	LaboratoryActs
	FrontActs
)

// SeeDay opens the page of the object of the day.
const SeeDay = FrontActs
