package di

import (
	"context"
	"fmt"
	"github.com/adverax/library/log"
)

type Action func(ctx context.Context) error

// Aspect is a base interface for aspect
type Aspect interface {
	// Name returns name of aspect
	Name() string
	// Setup is rule for setup aspect
	Setup(ctx context.Context) error
	// Bootstrap is rule for bootstrap aspect
	Bootstrap(ctx context.Context, next Action) error
	// Declare is rule for declare aspect
	Declare(ctx context.Context) error
	// Init is rule for init aspect
	Init(ctx context.Context) error
	// Done is rule for done aspect
	Done(ctx context.Context) error
}

// CustomAspect is a base struct for custom aspect
type CustomAspect struct {
}

func (that *CustomAspect) Name() string {
	return "aspect.custom"
}

func (that *CustomAspect) Setup(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Bootstrap(ctx context.Context, next Action) error {
	return next(ctx)
}

func (that *CustomAspect) Declare(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Init(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Done(ctx context.Context) error {
	return nil
}

type aspects struct {
	aspect Aspect
	next   *aspects
}

func (that *aspects) setup(ctx context.Context, logger log.Logger) {
	if that == nil {
		return
	}
	name := that.aspect.Name()
	logger.Debugf(ctx, "ASPECT.SETUP: %s", name)

	err := that.aspect.Setup(ctx)
	if err != nil {
		panic(fmt.Errorf("aspect %q: %w", name, err))
	}
	if that.next != nil {
		that.next.setup(ctx, logger)
	}
}

func (that *aspects) bootstrap(ctx context.Context, logger log.Logger, next Action) error {
	if that == nil {
		return next(ctx)
	}
	name := that.aspect.Name()
	logger.Debugf(ctx, "ASPECT.BOOTSTAP: %s", name)
	return that.aspect.Bootstrap(
		ctx,
		func(ctx context.Context) error {
			if that.next == nil {
				return next(ctx)
			}
			return that.next.bootstrap(ctx, logger, next)
		},
	)
}

func (that *aspects) declare(ctx context.Context, logger log.Logger) {
	if that == nil {
		return
	}
	name := that.aspect.Name()
	logger.Debugf(ctx, "ASPECT.DEFINE: %s", name)

	err := that.aspect.Declare(ctx)
	if err != nil {
		panic(fmt.Errorf("aspect %q: %w", name, err))
	}
	if that.next != nil {
		that.next.declare(ctx, logger)
	}
}

func (that *aspects) init(ctx context.Context, logger log.Logger) {
	if that == nil {
		return
	}
	name := that.aspect.Name()
	logger.Debugf(ctx, "ASPECT.INIT: %s", name)

	err := that.aspect.Init(ctx)
	if err != nil {
		panic(fmt.Errorf("aspect %q: %w", name, err))
	}
	if that.next != nil {
		that.next.init(ctx, logger)
	}
}

func (that *aspects) done(ctx context.Context, logger log.Logger) {
	if that == nil {
		return
	}
	name := that.aspect.Name()
	logger.Debugf(ctx, "ASPECT.DONE: %s", name)

	err := that.aspect.Done(ctx)
	if err != nil {
		logger.WithError(err).Errorf(ctx, "ASPECT.DONE: %s", name)
	}
	if that.next != nil {
		that.next.done(ctx, logger)
	}
}
