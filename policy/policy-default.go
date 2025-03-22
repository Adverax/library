package policy

import "context"

// DefaultPolicy is a policy that executes the action as is.
type defaultPolicy struct{}

func (that *defaultPolicy) Execute(ctx context.Context, action Action) error {
	return action.Execute(ctx)
}

var DefaultPolicy = &defaultPolicy{}
