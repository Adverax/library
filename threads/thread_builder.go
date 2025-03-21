package threads

import "fmt"

type Builder struct {
	thread *Thread
}

func NewBuilder() *Builder {
	return &Builder{
		thread: newThread(),
	}
}

func (that *Builder) Identity(class, name string) *Builder {
	that.thread.identity = Identity{Class: class, Name: name}
	return that
}

func (that *Builder) Action(action Action) *Builder {
	that.thread.task.action = action
	return that
}

func (that *Builder) Build() (*Thread, error) {
	if err := that.checkRequiredParams(); err != nil {
		return nil, fmt.Errorf("Build: %w", err)
	}

	return that.thread, nil
}

func (that *Builder) checkRequiredParams() error {
	if that.thread.identity.Name == "" {
		return ErrRequiredFieldName
	}

	if that.thread.task.action == nil {
		return ErrRequiredFieldAction
	}

	return nil
}
