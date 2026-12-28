package application

import (
	"time"

	"remarkablepro-common/domain/dates"
)

// Own is what the atlas asks of the tablet itself: the day and the instant by its clock.
type Own struct {
	Today func() dates.Date
	Now   func() time.Time
}
