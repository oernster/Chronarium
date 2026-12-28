// Package testkit holds what the atlas's tests share: what is built in, read once, with the day
// of every test. Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"image"
	"sync"
	"time"

	"remarkablepro-common/domain/dates"

	"chronarium/internal/application"
	"chronarium/internal/infrastructure/packed"
)

var loaded = sync.OnceValue(func() application.Sources {
	all, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return application.Sources(all)
})

// Sources are what is built in, read once.
func Sources() application.Sources { return loaded() }

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 26}

// Own is the tablet's clock, which a test may set.
type Own struct {
	Day dates.Date
	At  time.Time
}

// NewOwn is one on the day of every test.
func NewOwn() *Own {
	return &Own{Day: Today, At: time.Date(Today.Year, Today.Month, Today.Day, 9, 41, 5, 0, time.UTC)}
}

// Kept is it as the desk is given it.
func (o *Own) Kept() application.Own {
	return application.Own{Today: func() dates.Date { return o.Day }, Now: func() time.Time { return o.At }}
}

// Picture stands for a photograph: a plain grey one, so that a photograph changed or added
// changes no golden image.
func Picture(string, bool) (image.Image, error) {
	const wide, tall, grey = 400, 300, 0xc0
	img := image.NewGray(image.Rect(0, 0, wide, tall))
	for i := range img.Pix {
		img.Pix[i] = grey
	}
	return img, nil
}
