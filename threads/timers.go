package threads

import (
	"context"
	"github.com/adverax/library/core"
	"time"
)

func NewIntervalTimer(interval core.Duration) Timer {
	return TimerFunc(func(ctx context.Context) (time.Duration, error) {
		return interval.Get(ctx)
	})
}

func NewOnceTimer(at time.Time) Timer {
	var done bool
	return TimerFunc(func(ctx context.Context) (time.Duration, error) {
		if done {
			return time.Minute, core.ErrAbort
		}

		done = true
		return at.Sub(time.Now()), nil
	})
}
