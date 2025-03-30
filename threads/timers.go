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

func NewIntervalTimer(interval time.Duration) Timer {
	return TimerFunc(func(ctx context.Context) (time.Duration, error) {
		return interval, nil
	})
}

func NewDeadlineTimer(deadline time.Time) Timer {
	var done bool
	return TimerFunc(func(ctx context.Context) (time.Duration, error) {
		if done {
			return time.Minute, core.ErrAbort
		}

		done = true
		return deadline.Sub(time.Now()), nil
	})
}

func NewDurationTimer(duration time.Duration) Timer {
	var done bool
	return TimerFunc(func(ctx context.Context) (time.Duration, error) {
		if done {
			return time.Minute, core.ErrAbort
		}

		done = true
		return duration, nil
	})
}
