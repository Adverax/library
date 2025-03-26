package aspects

import (
	"context"
	"fmt"
	"github.com/adverax/library/di"
	"github.com/adverax/library/log"
)

// Aspect is a base interface for aspect
type Aspect interface {
	// Name returns name of aspect
	Name() string
	// Bootstrap is rule for define bootstrap chain
	Bootstrap(ctx context.Context) error
	// Define is primary rule for define aspect's entities
	Define(ctx context.Context) error
	// Init is rule for initialize aspect
	Init(ctx context.Context) error
	// Done is rule for finalize aspect
	Done(ctx context.Context) error
	// Apply is finally rule for apply aspect. Here we can make components and activate listeners
	Apply(ctx context.Context) error
	// Recovery is rule for recovery aspect after restart
	Recovery(ctx context.Context) error
}

// CustomAspect is a base struct for custom aspect
type CustomAspect struct {
}

func (that *CustomAspect) Name() string {
	return "aspect.custom"
}

func (that *CustomAspect) Bootstrap(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Define(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Cleanup(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Init(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Done(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Apply(ctx context.Context) error {
	return nil
}

func (that *CustomAspect) Recovery(ctx context.Context) error {
	return nil
}

// Aspects is a collection of aspects
type Aspects struct {
	items []Aspect
}

func NewAspects(ctx context.Context, aspects ...Aspect) *Aspects {
	for _, aspect := range aspects {
		err := di.SetVariable(ctx, aspect.Name(), aspect)
		if err != nil {
			panic(err)
		}
	}

	return &Aspects{items: aspects}
}

func (that *Aspects) Items(yield func(aspect Aspect) bool) {
	for _, s := range that.items {
		if !yield(s) {
			return
		}
	}
}

// Composer is manager for aspects
type Composer struct {
	*Aspects
	logger log.Logger
}

func (that *Composer) Bootstrap(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.BOOTSTRAP: %s", name)
		err := aspect.Bootstrap(ctx)
		if err != nil {
			return fmt.Errorf("Error in bootstrap of aspect %q: %w", name, err)
		}
	}

	return nil
}

func (that *Composer) Define(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.DEFINE: %s", name)
		err := aspect.Define(ctx)
		if err != nil {
			return fmt.Errorf("Error in aspect definition %q: %w", name, err)
		}
	}

	return nil
}

func (that *Composer) Recovery(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.RECOVERY: %s", name)

		err := aspect.Recovery(ctx)
		if err != nil {
			return fmt.Errorf("Error in recovery of aspect %q: %w", name, err)
		}
	}

	return nil
}

func (that *Composer) Apply(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.APPLY: %s", name)

		err := aspect.Apply(ctx)
		if err != nil {
			return fmt.Errorf("Error in apply of aspect %q: %w", name, err)
		}
	}
	return nil
}

func (that *Composer) Init(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.INIT: %s", name)

		err := aspect.Init(ctx)
		if err != nil {
			return fmt.Errorf("Error in migrations of aspect %q: %w", name, err)
		}
	}

	return nil
}

func (that *Composer) Done(ctx context.Context) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.DONE: %s", name)

		err := aspect.Done(ctx)
		if err != nil {
			that.logger.Error(ctx, "Error in done of aspect %q: %w", name, err)
		}
	}

	return nil
}

// NewComposer is a constructor for Composer
func NewComposer(aspects *Aspects, logger log.Logger) *Composer {
	return &Composer{
		logger:  logger,
		Aspects: aspects,
	}
}
