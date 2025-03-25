package aspects

import (
	"context"
	"fmt"
	"github.com/adverax/library/di"
	"github.com/adverax/library/log"
)

const (
	EnvKey = "environment"
)

// Aspect is a base interface for aspect
type Aspect[D, E any] interface {
	// Name returns name of aspect
	Name() string
	// Bootstrap is rule for define bootstrap chain
	Bootstrap(ctx context.Context, defs D) error
	// Define is primary rule for define aspect's entities
	Define(ctx context.Context, env E) error
	// Cleanup is rule for cleanup aspect's entities
	Cleanup(ctx context.Context, env E) error
	// Init is rule for initialize aspect
	Init(ctx context.Context, env E) error
	// Done is rule for finalize aspect
	Done(ctx context.Context, env E) error
	// Apply is finally rule for apply aspect. Here we can make components and activate listeners
	Apply(ctx context.Context, env E) error
	// Recovery is rule for recovery aspect after restart
	Recovery(ctx context.Context, env E) error
}

// CustomAspect is a base struct for custom aspect
type CustomAspect[D, E any] struct {
}

func (asp *CustomAspect[D, E]) Name() string {
	return "CustomAspect"
}

func (asp *CustomAspect[D, E]) Bootstrap(ctx context.Context, defs D) error {
	return nil
}

func (asp *CustomAspect[D, E]) Define(ctx context.Context, env E) error {
	return nil
}

func (asp *CustomAspect[D, E]) Cleanup(ctx context.Context, env E) error {
	return nil
}

func (asp *CustomAspect[D, E]) Init(ctx context.Context, env E) error {
	return nil
}

func (asp *CustomAspect[D, E]) Done(ctx context.Context, env E) error {
	return nil
}

func (asp *CustomAspect[D, E]) Apply(ctx context.Context, env E) error {
	return nil
}

func (asp *CustomAspect[D, E]) Recovery(ctx context.Context, env E) error {
	return nil
}

// Aspects is a collection of aspects
type Aspects[D, E any] struct {
	items  []Aspect[D, E]
	logger log.Logger
}

func (that *Aspects[D, E]) SetLogger(logger log.Logger) {
	that.logger = logger
}

func (that *Aspects[D, E]) Add(aspect Aspect[D, E]) {
	that.items = append(that.items, aspect)
}

func (that *Aspects[D, E]) Bootstrap(ctx context.Context, defs D) error {
	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.BOOTSTRAP: %s", name)
		err := aspect.Bootstrap(ctx, defs)
		if err != nil {
			return fmt.Errorf("Error in bootstrap of aspect %q: %w", name, err)
		}
	}

	return nil
}

func (that *Aspects[D, E]) Define(ctx context.Context, env E) error {
	err := di.GetAppFromContext(ctx).Variables().SetProperty(ctx, EnvKey, env)
	if err != nil {
		return fmt.Errorf("SetProperty: %w", err)
	}

	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.DEFINE: %s", name)
		err := aspect.Define(ctx, env)
		if err != nil {
			return fmt.Errorf("Error in aspect definition %q: %w", name, err)
		}
	}

	return nil
}

func (that *Aspects[D, E]) Recovery(ctx context.Context, env E) error {
	vars := di.GetAppFromContext(ctx).Variables()
	err := vars.SetProperty(ctx, EnvKey, env)
	if err != nil {
		return fmt.Errorf("SetProperty: %w", err)
	}

	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.RECOVERY: %s", name)

		err := vars.SetProperty(ctx, name, aspect)
		if err != nil {
			return fmt.Errorf("Registration error for aspect %q: %w", name, err)
		}

		err = aspect.Recovery(ctx, env)
		if err != nil {
			return fmt.Errorf("Error in recovery of aspect %q: %w", name, err)
		}
	}

	return nil
}

func (that *Aspects[D, E]) Cleanup(ctx context.Context, env E) error {
	err := di.GetAppFromContext(ctx).Variables().SetProperty(ctx, EnvKey, env)
	if err != nil {
		return fmt.Errorf("SetProperty: %w", err)
	}

	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.CLEANUP: %s", name)
		err := aspect.Cleanup(ctx, env)
		if err != nil {
			return fmt.Errorf("Error in cleanup of aspect %q: %w", name, err)
		}
	}
	return nil
}

func (that *Aspects[D, E]) Apply(ctx context.Context, env E) error {
	vars := di.GetAppFromContext(ctx).Variables()
	err := vars.SetProperty(ctx, EnvKey, env)
	if err != nil {
		return fmt.Errorf("SetProperty: %w", err)
	}

	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.APPLY: %s", name)

		err := vars.SetProperty(ctx, name, aspect)
		if err != nil {
			return fmt.Errorf("Registration error for aspect %q: %w", name, err)
		}

		err = aspect.Apply(ctx, env)
		if err != nil {
			return fmt.Errorf("Error in apply of aspect %q: %w", name, err)
		}
	}
	return nil
}

func (that *Aspects[D, E]) Init(ctx context.Context, env E) error {
	err := di.GetAppFromContext(ctx).Variables().SetProperty(ctx, EnvKey, env)
	if err != nil {
		return fmt.Errorf("SetProperty: %w", err)
	}

	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.INIT: %s", name)
		err := aspect.Init(ctx, env)
		if err != nil {
			return fmt.Errorf("Error in migrations of aspect %q: %w", name, err)
		}
	}

	return nil
}

func (that *Aspects[D, E]) Done(ctx context.Context, env E) error {
	err := di.GetAppFromContext(ctx).Variables().SetProperty(ctx, EnvKey, env)
	if err != nil {
		return fmt.Errorf("SetProperty: %w", err)
	}

	for _, aspect := range that.items {
		name := aspect.Name()
		that.logger.Debugf(ctx, "ASPECT.DONE: %s", name)
		err := aspect.Done(ctx, env)
		if err != nil {
			that.logger.Error(ctx, "Error in done of aspect %q: %w", name, err)
		}
	}

	return nil
}

// NewAspects is a constructor for Aspects
func NewAspects[D, E any](ctx context.Context, logger log.Logger, aspects ...Aspect[D, E]) (*Aspects[D, E], error) {
	for _, aspect := range aspects {
		err := di.SetVariable(ctx, aspect.Name(), aspect)
		if err != nil {
			return nil, err
		}
	}

	return &Aspects[D, E]{
		logger: logger,
		items:  aspects,
	}, nil
}

// GetEnvironment returns environment from context
func GetEnvironment[T any](ctx context.Context) (env T, err error) {
	val, err := di.GetAppFromContext(ctx).Variables().GetProperty(ctx, EnvKey)
	if err != nil {
		return env, err
	}
	return val.(T), nil
}
