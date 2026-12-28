package shot

import (
	"time"

	"remarkablepro-common/domain/dates"

	"chronarium/internal/application"
)

// Sample is the day of the pictures of the screens.
func Sample() application.Own {
	return application.Own{Today: func() dates.Date { return dates.Date{Year: 2026, Month: time.December, Day: 26} }, Now: func() time.Time { return time.Date(2026, time.December, 26, 12, 0, 0, 0, time.UTC) }}
}
