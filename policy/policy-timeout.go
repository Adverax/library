package policy

import (
	"context"
	"time"
)

// WithTimeout is a policy that sets a timeout on the context before executing the action.
type WithTimeout struct {
	policy  Policy
	timeout time.Duration
}

func (that *WithTimeout) Execute(ctx context.Context, action Action) error {
	ctx2, cancel := context.WithTimeout(ctx, that.timeout)
	defer cancel()

	return that.policy.Execute(ctx2, action)
}

func NewPolicyWithTimeout(policy Policy, timeout time.Duration) *WithTimeout {
	if policy == nil {
		policy = DefaultPolicy
	}

	return &WithTimeout{
		policy:  policy,
		timeout: timeout,
	}
}
