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

func (asp *CustomAspect) Name() string {
	return "aspect.custom"
}

func (asp *CustomAspect) Bootstrap(ctx context.Context) error {
	return nil
}

func (asp *CustomAspect) Define(ctx context.Context) error {
	return nil
}

func (asp *CustomAspect) Cleanup(ctx context.Context) error {
	return nil
}

func (asp *CustomAspect) Init(ctx context.Context) error {
	return nil
}

func (asp *CustomAspect) Done(ctx context.Context) error {
	return nil
}

func (asp *CustomAspect) Apply(ctx context.Context) error {
	return nil
}

func (asp *CustomAspect) Recovery(ctx context.Context) error {
	return nil
}

// Aspects is a collection of aspects
type Aspects struct {
	items  []Aspect
	logger log.Logger
}

func (that *Aspects) SetLogger(logger log.Logger) {
	that.logger = logger
}

func (that *Aspects) Add(aspect Aspect) {
	that.items = append(that.items, aspect)
}

func (that *Aspects) Bootstrap(ctx context.Context) error {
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

func (that *Aspects) Define(ctx context.Context) error {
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

func (that *Aspects) Recovery(ctx context.Context) error {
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

func (that *Aspects) Apply(ctx context.Context) error {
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

func (that *Aspects) Init(ctx context.Context) error {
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

func (that *Aspects) Done(ctx context.Context) error {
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

// NewAspects is a constructor for Aspects
func NewAspects(ctx context.Context, aspects ...Aspect) (*Aspects, error) {
	for _, aspect := range aspects {
		err := di.SetVariable(ctx, aspect.Name(), aspect)
		if err != nil {
			return nil, err
		}
	}

	return &Aspects{
		logger: log.NewDummyLogger(),
		items:  aspects,
	}, nil
}
