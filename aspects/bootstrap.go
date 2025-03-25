package aspects

import (
	"context"
	"github.com/adverax/library/log"
)

// BootstrapExecutor is a base interface for bootstrap executor
type BootstrapExecutor interface {
	Execute(ctx context.Context) error
}

type BootstrapExecutorFunc func(ctx context.Context) error

func (that BootstrapExecutorFunc) Execute(ctx context.Context) error {
	return that(ctx)
}

// BootstrapHandler is a base type for bootstrap handler
type BootstrapHandler func(ctx context.Context, next BootstrapExecutor) error

type BootstrapNode struct {
	key       string
	handler   BootstrapHandler
	next      BootstrapExecutor
	bootstrap *Bootstrap
}

func NewBootstrapNode(
	key string,
	handler BootstrapHandler,
) *BootstrapNode {
	return &BootstrapNode{
		key:     key,
		handler: handler,
	}
}

// Execute is a rule for execute bootstrap node
func (that *BootstrapNode) Execute(
	ctx context.Context,
) error {
	that.bootstrap.logger.Debugf(ctx, "BOOTSTRAP: %s", that.key)
	return that.handler(ctx, that.next)
}

// Bootstrap is a base struct for bootstrap
type Bootstrap struct {
	nodes  []*BootstrapNode
	logger log.Logger
}

// NewBootstrap is a constructor for Bootstrap
func NewBootstrap() *Bootstrap {
	return &Bootstrap{
		logger: log.NewDummyLogger(),
	}
}

func (that *Bootstrap) SetLogger(logger log.Logger) {
	that.logger = logger
}

func (that *Bootstrap) AddFirst(node *BootstrapNode) {
	that.insert(0, node)
}

func (that *Bootstrap) AddLast(node *BootstrapNode) {
	that.insert(-1, node)
}

func (that *Bootstrap) AddAfter(anchor string, node *BootstrapNode) {
	index := that.getAddIndex(anchor, true)
	that.insert(index, node)
}

func (that *Bootstrap) AddBefore(anchor string, node *BootstrapNode) {
	index := that.getAddIndex(anchor, false)
	that.insert(index, node)
}

func (that *Bootstrap) insert(index int, node *BootstrapNode) {
	node.bootstrap = that
	switch index {
	case -1:
		that.nodes = append(that.nodes, node)
	case 0:
		that.nodes = append([]*BootstrapNode{node}, that.nodes...)
	default:
		nodes := append([]*BootstrapNode{node}, that.nodes[index:]...)
		nodes = append(that.nodes[:index], nodes...)
		that.nodes = nodes
	}
}

func (that *Bootstrap) getAddIndex(anchor string, after bool) int {
	i := that.indexOf(anchor)
	if i < 0 {
		return -1
	}

	if after {
		i++
	}

	return i
}

func (that *Bootstrap) indexOf(anchor string) int {
	for i, n := range that.nodes {
		if n.key == anchor {
			return i
		}
	}
	return -1
}

// Compile is a rule for compile bootstrap chain
func (that *Bootstrap) Compile() BootstrapExecutor {
	dummy := new(dummyBootstrapNode)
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

type dummyBootstrapNode struct {
}

func (that *dummyBootstrapNode) Execute(ctx context.Context) error {
	return nil
}
