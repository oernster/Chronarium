package application

// The pages one subject leads to in another. Each ID is one the atlas holds.

// SeeObject shows an object's page.
func (d *Desk) SeeObject(id string) {
	d.page.Subject, d.page.Collection.View, d.page.Collection.Object = Collection, OneObject, id
}

// SeeKind shows the page of a kind of clock; SeeFamily that of a family of them.
func (d *Desk) SeeKind(id string) {
	d.page.Subject, d.page.Collection.View, d.page.Collection.Kind = Collection, OneKind, id
}

func (d *Desk) SeeFamily(id string) {
	d.page.Subject, d.page.Collection.View, d.page.Collection.Family = Collection, OneFamily, id
}

// SeeMechanism shows a mechanism at the first of its stages.
func (d *Desk) SeeMechanism(id string) {
	d.page.Subject, d.page.Mechanisms = Mechanisms, MechanismsAt{View: OneMechanism, Mechanism: id}
}

// SeeMoment shows a moment's page.
func (d *Desk) SeeMoment(id string) {
	d.page.Subject, d.page.Timeline.View, d.page.Timeline.Moment = Timeline, OneMoment, id
}

// SeePerson shows a person's page; SeeInstitution that of an institution.
func (d *Desk) SeePerson(id string) {
	d.page.Subject, d.page.People.View, d.page.People.Person = People, OnePerson, id
}

func (d *Desk) SeeInstitution(id string) {
	d.page.Subject, d.page.People.View, d.page.People.Institution = People, OneInstitution, id
}

// SeePrinciple shows a principle's page; SeeAccuracy the chart of how well clocks keep time.
func (d *Desk) SeePrinciple(id string) {
	d.page.Subject, d.page.Principles.View, d.page.Principles.Principle = Principles, OnePrinciple, id
}

func (d *Desk) SeeAccuracy() { d.page.Subject, d.page.Principles.View = Principles, Accuracy }

// SeeExperiment shows an experiment as it was left (FR-009).
func (d *Desk) SeeExperiment(v LaboratoryView) {
	d.page.Subject, d.page.Laboratory.View = Laboratory, v
}

// Experiment is the page of the one that a principle names; false for none.
func Experiment(id string) (LaboratoryView, bool) {
	v, ok := map[string]LaboratoryView{"pendulum": Pendulum, "longitude": Longitude, "quartz": Quartz, "gears": Gears, "temperature": Temperature, "relativity": Relativity, "sky": Sky, "steadiness": Steadiness, "time-scales": TimeScales}[id]
	return v, ok
}
