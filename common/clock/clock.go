package clock

import (
	"time"

	"github.com/jonboulle/clockwork"
)

var inner_clock clockwork.Clock = nil

func SetupClock(cl clockwork.Clock) {
	if inner_clock != nil {
		panic("Clock is already set up")
	}

	inner_clock = cl
}

func Now() time.Time {
	return inner_clock.Now()
}
