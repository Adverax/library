package aspects

import (
	"context"
	"fmt"
	"github.com/adverax/library/core"
	"github.com/adverax/library/di"
	"github.com/adverax/library/log"
)

const (
	ComponentComposer = "composer"
)

// Composer is manager for aspects
type Composer struct {
	*Aspects
	*Nodes
	logger log.Logger
}

func (that *Composer) Execute(ctx context.Context) (err error) {
	err = di.SetVariable[*Composer](ctx, ComponentComposer, that)
	if err != nil {
		return core.WrapError("Set composer", err)
	}

	err = that.bootstrap(ctx)
	if err != nil {
		return core.WrapError("Bootstrap", err)
	}

	err = that.define(ctx)
	if err != nil {
		return core.WrapError("Define", err)
	}

	err = that.init(ctx)
	if err != nil {
		return core.WrapError("Init", err)
	}
	defer func() {
		err = that.done(ctx)
		if err != nil {
			that.logger.Error(ctx, "Error in done", err)
		}
	}()

	that.Nodes.AddLast(NewNode("Aspect.Final", that.bootstrapFinal))

	return that.Nodes.compile().Execute(ctx)
}

func (that *Composer) bootstrap(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.BOOTSTRAP: %s", name)
		err := aspect.Bootstrap(ctx)
		if err != nil {
			return core.WrapError(fmt.Sprintf("Error in bootstrap of aspect %q", name), err)
		}
	}

	return nil
}

func (that *Composer) define(ctx context.Context) error {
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

func (that *Composer) init(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.INIT: %s", name)

		err := aspect.Init(ctx)
		if err != nil {
			return core.WrapError(fmt.Sprintf("Error in migrations of aspect %q", name), err)
		}
	}

	return nil
}

func (that *Composer) done(ctx context.Context) error {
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

func (that *Composer) bootstrapFinal(
	ctx context.Context,
	next BootstrapExecutor,
) error {
	<-ctx.Done()
	return ctx.Err()
}

// NewComposer is a constructor for Composer
func NewComposer(aspects *Aspects, logger log.Logger) *Composer {
	return &Composer{
		logger:  logger,
		Aspects: aspects,
		Nodes:   &Nodes{logger: logger},
	}
}
