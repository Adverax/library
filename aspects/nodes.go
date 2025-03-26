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

type Node struct {
	key     string
	handler BootstrapHandler
	next    BootstrapExecutor
	nodes   *Nodes
}

func NewNode(
	key string,
	handler BootstrapHandler,
) *Node {
	return &Node{
		key:     key,
		handler: handler,
	}
}

// Execute is a rule for execute bootstrap node
func (that *Node) Execute(
	ctx context.Context,
) error {
	that.nodes.logger.Debugf(ctx, "BOOTSTRAP: %s", that.key)
	return that.handler(ctx, that.next)
}

// Nodes is a base struct for collection of nodes
type Nodes struct {
	nodes  []*Node
	logger log.Logger
}

func (that *Nodes) AddFirst(node *Node) {
	that.insert(0, node)
}

func (that *Nodes) AddLast(node *Node) {
	that.insert(-1, node)
}

func (that *Nodes) AddAfter(anchor string, node *Node) {
	index := that.getAddIndex(anchor, true)
	that.insert(index, node)
}

func (that *Nodes) AddBefore(anchor string, node *Node) {
	index := that.getAddIndex(anchor, false)
	that.insert(index, node)
}

func (that *Nodes) insert(index int, node *Node) {
	node.nodes = that
	switch index {
	case -1:
		that.nodes = append(that.nodes, node)
	case 0:
		that.nodes = append([]*Node{node}, that.nodes...)
	default:
		nodes := append([]*Node{node}, that.nodes[index:]...)
		nodes = append(that.nodes[:index], nodes...)
		that.nodes = nodes
	}
}

func (that *Nodes) getAddIndex(anchor string, after bool) int {
	i := that.indexOf(anchor)
	if i < 0 {
		return -1
	}

	if after {
		i++
	}

	return i
}

func (that *Nodes) indexOf(anchor string) int {
	for i, n := range that.nodes {
		if n.key == anchor {
			return i
		}
	}
	return -1
}

// Compile is a rule for compile bootstrap chain
func (that *Nodes) compile() BootstrapExecutor {
	dummy := new(dummyNode)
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

type dummyNode struct {
}

func (that *dummyNode) Execute(ctx context.Context) error {
	return nil
}
