package threads

import (
	"context"
	"github.com/adverax/library/core"
	"time"
)

// Timer is abstract interface for variable timer
type Timer interface {
	Idle(ctx context.Context) (time.Duration, error)
}

// TimerFunc is implementation Timer interface
type TimerFunc func(ctx context.Context) (time.Duration, error)

func (fn TimerFunc) Idle(ctx context.Context) (time.Duration, error) {
	return fn(ctx)
}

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
