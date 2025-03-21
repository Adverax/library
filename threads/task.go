package threads

import (
	"context"
	"errors"
	"github.com/adverax/library/core"
	"github.com/adverax/library/policy"
	"github.com/adverax/library/sync"
	"time"
)

type task struct {
	action  Action
	policy  policy.Policy
	handler ErrorHandler
	timer   Timer
	wakeup  Trigger
}

func (that *task) Execute(ctx context.Context) error {
	interval, err := that.timer.Idle(ctx)
	if err != nil {
		if errors.Is(err, core.ErrAbort) {
			return nil
		}
		that.handler.HandleError(ctx, err)
		interval = time.Minute
	}

	if interval <= 0 {
		<-ctx.Done()
		return ctx.Err()
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-that.wakeup.Channel():
		case <-time.After(interval):
		}

		err := that.policy.Execute(ctx, that.action)
		if err == nil {
			continue
		}

		if errors.Is(err, core.ErrAbort) {
			return nil
		}
		if errors.Is(err, core.ErrContinue) {
			continue
		}
		if !errors.Is(err, core.ErrNoMatch) {
			that.handler.HandleError(ctx, err)
			continue
		}

		interval, err = that.timer.Idle(ctx)
		if err != nil {
			if errors.Is(err, core.ErrAbort) {
				return nil
			}
			that.handler.HandleError(ctx, err)
			interval = time.Minute
		}
	}
}

func newTask() *task {
	return &task{
		handler: dummyErrorHandlerInstance,
		policy:  policy.NewDefault(),
		wakeup:  sync.NewTrigger(false),
	}
}
