package threads

import (
	"github.com/adverax/library/core"
	"github.com/adverax/library/policy"
	"time"
)

type ThreadBuilder struct {
	thread *Thread
}

func NewThreadBuilder() *ThreadBuilder {
	return &ThreadBuilder{
		thread: newThread(),
	}
}

func (that *ThreadBuilder) WithIdentity(class, name string) *ThreadBuilder {
	that.thread.identity = Identity{Class: class, Name: name}
	return that
}

func (that *ThreadBuilder) WithAction(action Action) *ThreadBuilder {
	that.thread.task.action = action
	return that
}

func (that *ThreadBuilder) WithTimer(timer Timer) *ThreadBuilder {
	that.thread.task.timer = timer
	return that
}

func (that *ThreadBuilder) WithWakeup(wakeup Trigger) *ThreadBuilder {
	that.thread.task.wakeup = wakeup
	return that
}

func (that *ThreadBuilder) WithPolicy(policy policy.Policy) *ThreadBuilder {
	that.thread.policy = policy
	return that
}

func (that *ThreadBuilder) WithControl(control Control) *ThreadBuilder {
	that.thread.control = control
	return that
}

func (that *ThreadBuilder) WithErrorHandler(errors ErrorHandler) *ThreadBuilder {
	that.thread.errors = errors
	return that
}

func (that *ThreadBuilder) Build() (*Thread, error) {
	if err := that.checkRequiredParams(); err != nil {
		return nil, core.WrapError("Build", err)
	}

	if err := that.updateDefaultParams(); err != nil {
		return nil, core.WrapError("Build", err)
	}

	return that.thread, nil
}

func (that *ThreadBuilder) checkRequiredParams() error {
	if that.thread.identity.Name == "" {
		return ErrRequiredFieldName
	}

	if that.thread.task.action == nil {
		return ErrRequiredFieldAction
	}

	return nil
}

func (that *ThreadBuilder) updateDefaultParams() error {
	if that.thread.task.timer == nil {
		that.thread.task.timer = NewDurationTimer(time.Microsecond)
	}

	return nil
}
