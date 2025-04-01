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
	// Define is primary rule for define aspect's entities
	Define(ctx context.Context) error
	// Bootstrap is rule for bootstrap aspect
	Bootstrap(ctx context.Context, next Action) error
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

func (that *CustomAspect) Define(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Bootstrap(ctx context.Context, next Action) error {
	return next(ctx)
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

func (that *aspects) define(ctx context.Context, logger log.Logger) error {
	name := that.aspect.Name()
	logger.Debugf(ctx, "ASPECT.DEFINE: %s", name)
	err := SetVariable(ctx, name, that.aspect)
	if err != nil {
		panic(err)
	}

	err = that.aspect.Define(ctx)
	if err != nil {
		return fmt.Errorf("aspect %q: %w", name, err)
	}
	if that.next != nil {
		return that.next.define(ctx, logger)
	}
	return nil
}

func (that *aspects) bootstrap(ctx context.Context, logger log.Logger, next Action) error {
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

func (that *aspects) init(ctx context.Context, logger log.Logger) error {
	name := that.aspect.Name()
	logger.Debugf(ctx, "ASPECT.INIT: %s", name)

	err := that.aspect.Init(ctx)
	if err != nil {
		return fmt.Errorf("aspect %q: %w", name, err)
	}
	if that.next != nil {
		return that.next.init(ctx, logger)
	}
	return nil
}

func (that *aspects) done(ctx context.Context, logger log.Logger) {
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
