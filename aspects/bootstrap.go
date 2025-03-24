package aspects

import (
	"context"
	"github.com/adverax/library/log"
)

// BootstrapExecutor is a base interface for bootstrap executor
type BootstrapExecutor[T any] interface {
	Execute(ctx context.Context, env T) error
}

type BootstrapExecutorFunc[T any] func(ctx context.Context, env T) error

func (that BootstrapExecutorFunc[T]) Execute(ctx context.Context, env T) error {
	return that(ctx, env)
}

// BootstrapHandler is a base type for bootstrap handler
type BootstrapHandler[T any] func(ctx context.Context, env T, next BootstrapExecutor[T]) error

type BootstrapNode[T any] struct {
	key       string
	handler   BootstrapHandler[T]
	next      BootstrapExecutor[T]
	bootstrap *Bootstrap[T]
}

// Execute is a rule for execute bootstrap node
func (that *BootstrapNode[T]) Execute(
	ctx context.Context,
	env T,
) error {
	that.bootstrap.logger.Debugf(ctx, "BOOTSTRAP: %s", that.key)
	return that.handler(ctx, env, that.next)
}

// Before is a rule for define anchor before anchor node
func (that *BootstrapNode[T]) Before(anchor string) {
	that.bootstrap.add(anchor, that, false)
}

// After is a rule for define anchor after anchor node
func (that *BootstrapNode[T]) After(anchor string) {
	that.bootstrap.add(anchor, that, true)
}

// First is a rule for define anchor as first node
func (that *BootstrapNode[T]) First() {
	that.bootstrap.adopt(0, that)
}

// Last is a rule for define anchor as last node
func (that *BootstrapNode[T]) Last() {
	that.bootstrap.adopt(-1, that)
}

// Bootstrap is a base struct for bootstrap
type Bootstrap[T any] struct {
	nodes  []*BootstrapNode[T]
	logger log.Logger
}

// NewBootstrap is a constructor for Bootstrap
func NewBootstrap[T any](
	logger log.Logger,
) *Bootstrap[T] {
	return &Bootstrap[T]{
		logger: logger,
	}
}

// New is a rule for create new bootstrap node
func (that *Bootstrap[T]) New(key string, handler BootstrapHandler[T]) *BootstrapNode[T] {
	return &BootstrapNode[T]{
		bootstrap: that,
		key:       key,
		handler:   handler,
	}
}

func (that *Bootstrap[T]) add(anchor string, node *BootstrapNode[T], after bool) {
	index := that.getAddIndex(anchor, after)
	that.adopt(index, node)
}

func (that *Bootstrap[T]) adopt(i int, node *BootstrapNode[T]) {
	node.bootstrap = that
	switch i {
	case -1:
		that.nodes = append(that.nodes, node)
	case 0:
		that.nodes = append([]*BootstrapNode[T]{node}, that.nodes...)
	default:
		nodes := append([]*BootstrapNode[T]{node}, that.nodes[i:]...)
		nodes = append(that.nodes[:i], nodes...)
		that.nodes = nodes
	}
}

func (that *Bootstrap[T]) getAddIndex(anchor string, after bool) int {
	i := that.indexOf(anchor)
	if i < 0 {
		return -1
	}

	if after {
		i++
	}

	return i
}

func (that *Bootstrap[T]) indexOf(anchor string) int {
	for i, n := range that.nodes {
		if n.key == anchor {
			return i
		}
	}
	return -1
}

// Compile is a rule for compile bootstrap chain
func (that *Bootstrap[T]) Compile() BootstrapExecutor[T] {
	dummy := new(dummyBootstrapNode[T])
	if len(that.nodes) == 0 {
		return dummy
	}

	for i, n := range that.nodes {
		last := len(that.nodes) - 1
		if i >= last {
			n.next = dummy
		} else {
			n.next = that.nodes[i+1]
		}
	}

	return that.nodes[0]
}

type dummyBootstrapNode[T any] struct {
}

func (that *dummyBootstrapNode[T]) Execute(
	ctx context.Context,
	env T,
) error {
	return nil
}
