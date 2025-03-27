package sql

import (
	"database/sql"
	"fmt"
	"github.com/adverax/library/core"
)

type Builder struct {
	db          *db
	driver      string
	middlewares []Middleware
}

func NewBuilder() *Builder {
	return &Builder{
		db: &db{},
	}
}

func (that *Builder) DatabaseID(id DbId) *Builder {
	that.db.dbId = id
	return that
}

func (that *Builder) DriverName(driver string) *Builder {
	that.driver = driver
	return that
}

func (that *Builder) DataSource(source string) *Builder {
	that.db.source = source
	return that
}

func (that *Builder) Middlewares(middlewares ...Middleware) *Builder {
	that.middlewares = append(that.middlewares, middlewares...)
	return that
}

func (that *Builder) ErrorBuilder(errors ErrorBuilder) *Builder {
	that.db.errors = errors
	return that
}

func (that *Builder) Build() (DB, error) {
	if err := that.checkRequiredParams(); err != nil {
		return nil, err
	}

	if err := that.updateDefaultParams(); err != nil {
		return nil, err
	}

	that.db.handler = that.newSniffer()

	d, err := sql.Open(that.driver, that.db.source)
	if err != nil {
		return nil, core.WrapError("sql.Open", err)
	}

	that.db.DB = d
	return that.db, nil
}

func (that *Builder) checkRequiredParams() error {
	if that.db.source == "" {
		return ErrDataSourceRequired
	}
	if that.db.dbId == "" {
		return ErrDatabaseIDRequired
	}
	return nil
}

func (that *Builder) updateDefaultParams() error {
	if that.driver == "" {
		that.driver = "sqlite3"
	}
	if that.db.errors == nil {
		that.db.errors = new(dummyErrorBuilder)
	}
	return nil
}

func (that *Builder) newSniffer() (handler Handler) {
	handler = NewDummyHandler()
	for i := len(that.middlewares) - 1; i >= 0; i-- {
		middleware := that.middlewares[i]
		handler = middleware(handler)
	}
	return handler
}

var (
	ErrDataSourceRequired = fmt.Errorf("DataSource is required")
	ErrDatabaseIDRequired = fmt.Errorf("DatabaseID is required")
)
