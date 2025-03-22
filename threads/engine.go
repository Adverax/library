package threads

import (
	"context"
	"github.com/adverax/library/core"
	"github.com/adverax/library/policy"
)

type Engine struct {
	Thread
}

func (that *Engine) Close() {
	that.Thread.Terminate()
}

type Builder struct {
	engine *Engine
}

func NewBuilder(ctx context.Context) *Builder {
	ctx, cancel := context.WithCancel(core.NewNonCancelableContext(ctx))
	return &Builder{
		engine: &Engine{
			Thread: Thread{
				priorities: make(map[string]int),
				classes:    make(map[int]*class, 16),
				ctx:        ctx,
				cancel:     cancel,
				identity:   Identity{Name: "ROOT"},
				errors:     policy.DefaultErrorHandler,
				policy:     policy.DefaultPolicy,
			},
		},
	}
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

func (that *Builder) Build() (*Engine, error) {
	return that.engine, nil
}
