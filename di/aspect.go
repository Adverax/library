package di

import (
	"context"
	"fmt"
	"github.com/adverax/library/core"
	"github.com/adverax/library/log"
)

// Aspect is a base interface for aspect
type Aspect interface {
	// Name returns name of aspect
	Name() string
	// Define is primary rule for define aspect's entities
	Define(ctx context.Context) error
	// Init is rule for initialize aspect
	Init(ctx context.Context) error
	// Done is rule for finalize aspect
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

func (that *CustomAspect) Init(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Done(ctx context.Context) error {
	return nil
}

type aspects struct {
	items  []Aspect
	logger log.Logger
}

func (that *aspects) define(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.DEFINE: %s", name)
		err := aspect.Define(ctx)
		if err != nil {
			return core.WrapError(fmt.Sprintf("Error in aspect definition %q", name), err)
		}
	}

	return nil
}

func (that *aspects) init(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.INIT: %s", name)

		err := aspect.Init(ctx)
		if err != nil {
			return core.WrapError(fmt.Sprintf("Error in initialization of aspect %q", name), err)
		}
	}

	return nil
}

func (that *aspects) done(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.DONE: %s", name)

		err := aspect.Done(ctx)
		if err != nil {
			that.logger.Error(ctx, "Error in done of aspect %q: %s", name, err.Error())
		}
	}

	return nil
}

func newAspects(ctx context.Context, as []Aspect, logger log.Logger) *aspects {
	for _, aspect := range as {
		err := SetVariable(ctx, aspect.Name(), aspect)
		if err != nil {
			panic(err)
		}
	}

	if logger == nil {
		logger = log.DefaultLogger
	}

	return &aspects{
		logger: logger,
		items:  as,
	}
}
