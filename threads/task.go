package threads

import (
	"context"
	"errors"
	"github.com/adverax/library/core"
	"github.com/adverax/library/log"
	"github.com/adverax/library/policy"
	"github.com/adverax/library/sync"
	"time"
)

type task struct {
	action   Action
	policy   policy.Policy
	errors   ErrorHandler
	timer    Timer
	wakeup   Trigger
	identity string
}

func (that *task) Execute(ctx context.Context) error {
	interval, err := that.timer.Idle(ctx)
	if err != nil {
		if errors.Is(err, core.ErrAbort) {
			return nil
		}
		that.errors.HandleError(ctx, err)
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
			that.errors.HandleError(ctx, err)
			continue
		}

		interval, err = that.timer.Idle(ctx)
		if err != nil {
			if errors.Is(err, core.ErrAbort) {
				return nil
			}
			that.errors.HandleError(ctx, err)
			interval = time.Minute
		}
	}
}

func (that *task) LogEnter(ctx context.Context, logger log.Logger) {
	logger.Infof(ctx, "Thread enter %s", that.identity)
}

func (that *task) LogLeave(ctx context.Context, logger log.Logger) {
	logger.Infof(ctx, "Leave thread %s", that.identity)
}

func (that *task) LogError(ctx context.Context, logger log.Logger, err error) {
	logger.Errorf(ctx, "Leave thread %s with error: %s", that.identity, err.Error())
}

func newTask() *task {
	return &task{
		wakeup: sync.NewTrigger(false),
		policy: policy.DefaultPolicy,
		errors: policy.DefaultErrorHandler,
	}
}
