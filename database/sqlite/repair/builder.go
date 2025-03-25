package repair

import (
	"fmt"
	"github.com/adverax/library/log"
)

type Builder struct {
	engine *Engine
}

func NewBuilder() *Builder {
	return &Builder{
		engine: &Engine{},
	}
}

func (that *Builder) WithAllowCheck(allowCheck bool) *Builder {
	that.engine.allowCheck = allowCheck
	return that
}

func (that *Builder) WithAllowVacuum(allowVacuum bool) *Builder {
	that.engine.allowVacuum = allowVacuum
	return that
}

func (that *Builder) WithLogger(logger log.Logger) *Builder {
	that.engine.logger = logger
	return that
}

func (that *Builder) WithMigrator(migrator Migrator) *Builder {
	that.engine.migrator = migrator
	return that
}

func (that *Builder) WithOpener(opener Opener) *Builder {
	that.engine.opener = opener
	return that
}

func (that *Builder) Build() (*Engine, error) {
	if err := that.checkRequiredFields(); err != nil {
		return nil, err
	}

	return that.engine, nil
}

func (that *Builder) checkRequiredFields() error {
	if that.engine.logger == nil {
		return ErrFieldLoggerRequired
	}

	if that.engine.migrator == nil {
		return ErrFieldMigratorRequired
	}

	if that.engine.opener == nil {
		return ErrFieldOpenerRequired
	}

	return nil
}

var (
	ErrFieldLoggerRequired   = fmt.Errorf("logger is required")
	ErrFieldMigratorRequired = fmt.Errorf("migrator is required")
	ErrFieldOpenerRequired   = fmt.Errorf("opener is required")
)
