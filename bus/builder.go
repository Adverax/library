package bus

import (
	"github.com/adverax/library/log"
	"github.com/adverax/library/sync"
)

type Builder struct {
	engine *Engine
}

func NewBuilder() *Builder {
	return &Builder{
		engine: &Engine{
			subscribers: make(map[string]subscribers, 4),
			control:     sync.DefaultControl,
			logger:      log.DefaultLogger,
		},
	}
}

func (that *Builder) WithLogger(logger log.Logger) *Builder {
	that.engine.logger = logger
	return that
}

func (that *Builder) WithControl(control Control) *Builder {
	that.engine.control = control
	return that
}

func (that *Builder) WithSniffer(sniffer Sniffer) *Builder {
	that.engine.sniffer = sniffer
	return that
}

func (that *Builder) Build() (*Engine, error) {
	if err := that.checkRequiredFields(); err != nil {
		return nil, err
	}

	if err := that.updateDefaultFields(); err != nil {
		return nil, err
	}

	return that.engine, nil
}

func (that *Builder) checkRequiredFields() error {
	return nil
}

func (that *Builder) updateDefaultFields() error {
	if that.engine.sniffer == nil {
		that.engine.sniffer = NewSniffer(that.engine.logger)
	}

	return nil
}
