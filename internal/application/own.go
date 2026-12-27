package application

import "remarkablepro-common/domain/dates"

// Own is what the atlas asks of the tablet itself. Today is the day by its clock.
type Own struct{ Today func() dates.Date }
