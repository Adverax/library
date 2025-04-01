package threads

import (
	"context"
	"github.com/adverax/library/sync"

	"github.com/adverax/library/core"
	"github.com/adverax/library/policy"
)

type Builder struct {
	engine *Engine
}

func NewBuilder() *Builder {
	return &Builder{
		engine: &Engine{
			Thread: Thread{
				priorities: make(map[string]int),
				classes:    make(map[int]*class, 16),
				ctx:        context.Background(),
				cancel:     func() {},
				identity:   Identity{Name: "ROOT"},
				errors:     policy.DefaultErrorHandler,
				policy:     policy.DefaultPolicy,
				control:    sync.DefaultControl,
			},
		},
	}
}

func (that *Builder) WithContext(ctx context.Context) *Builder {
	that.engine.ctx, that.engine.cancel = context.WithCancel(core.NewNonCancelableContext(ctx))
	return that
}

func (that *Builder) WithIdentity(class, name string) *Builder {
	that.engine.identity = Identity{Class: class, Name: name}
	return that
}

func (that *Builder) WithErrorHandler(errors ErrorHandler) *Builder {
	that.engine.errors = errors
	return that
}

func (that *Builder) WithPolicy(policy policy.Policy) *Builder {
	that.engine.policy = policy
	return that
}

func (that *Builder) WithControl(control Control) *Builder {
	that.engine.control = control
	return that
}

func (that *Builder) Build() (*Engine, error) {
	return that.engine, nil
}
