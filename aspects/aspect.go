package aspects

import (
	"context"
	"github.com/adverax/library/di"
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
