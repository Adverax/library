package sql

import (
	"context"
	"database/sql"
	"github.com/adverax/library/core"
	baseSync "sync"
)

type database struct {
	baseSync.RWMutex
	db *dbx
}

func NewDatabase(db DB) Database {
	return &database{
		db: newDBx(db),
	}
}

func NewTestDatabase() (Database, error) {
	db, err := NewBuilder().
		DatabaseID("test").
		DriverName("sqlite3").
		DataSource(":memory:").
		Build()
	if err != nil {
		return nil, err
	}
	return NewDatabase(db), nil
}

func (that *database) Close() error {
	that.Lock()
	defer that.Unlock()

	db := that.db
	if db == nil || core.IsNil(db.DB) {
		return nil
	}
	that.db = nil
	return db.Close()
}

func (that *database) Mute(db DB) DB {
	that.Lock()
	defer that.Unlock()

	keeper := that.db
	that.db = newDBx(db)
	return keeper
}

func (that *database) Connection() (*sql.DB, error) {
	that.RLock()
	defer that.RUnlock()

	if that.db == nil {
		return nil, ErrDatabaseUnreachable
	}
	return that.db.Connection()
}

func (that *database) DB() (DB, error) {
	that.RLock()
	defer that.RUnlock()

	db := that.db
	if db == nil {
		return nil, ErrDatabaseUnreachable
	}
	return db, nil
}

func (that *database) Scope(ctx context.Context) Scope {
	db, err := that.DB()
	if err != nil {
		return &invalidScope{err: err}
	}

	if scope := FromContext(ctx, db.DbId(ctx)); scope != nil {
		return scope
	}

	return db
}

func (that *database) IsAlive() bool {
	that.RLock()
	defer that.RUnlock()

	return that.db != nil
}

func (that *database) transaction(
	ctx context.Context,
	action func(ctx context.Context, tx Tx) error,
	options *TxOptions,
) error {
	scope := that.Scope(ctx)
	tx, err := scope.BeginTx(ctx, options)
	if err != nil {
		return core.WrapError("BeginTx", err)
	}
	ctx2 := ToContext(ctx, tx)
	defer tx.Rollback(ctx2)

	err = action(ctx2, tx)
	if err != nil {
		return core.WrapError("action", err)
	}

	return tx.Commit(ctx2)
}

func (that *database) Transact(
	ctx context.Context,
	action func(ctx context.Context) error,
) error {
	return that.transaction(
		ctx,
		func(ctx context.Context, tx Tx) error {
			return action(ctx)
		},
		&TxOptions{ReadOnly: false},
	)
}

func (that *database) InTransaction(
	ctx context.Context,
) bool {
	scope := FromContext(ctx, that.db.DbId(ctx))
	return scope != nil
}

func (that *database) Transaction(
	ctx context.Context,
	action Action,
) (err error) {
	return that.TransactionTx(ctx, action, &TxOptions{ReadOnly: false})
}

func (that *database) TransactionTx(
	ctx context.Context,
	action Action,
	options *TxOptions,
) (err error) {
	return that.transaction(ctx, action, options)
}

func (that *database) DbId(ctx context.Context) DbId {
	return that.Scope(ctx).DbId(ctx)
}

func (that *database) WithCancel(ctx context.Context) Scope {
	return that.Scope(ctx).WithCancel(ctx)
}

func (that *database) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.Scope(ctx).Exec(ctx, query, args...)
}

func (that *database) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.Scope(ctx).Query(ctx, query, args...)
}

func (that *database) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.Scope(ctx).QueryRow(ctx, query, args...)
}

func (that *database) Begin(ctx context.Context) (Tx, error) {
	return that.Scope(ctx).Begin(ctx)
}

func (that *database) BeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return that.Scope(ctx).BeginTx(ctx, opts)
}

func (that *database) Prepare(ctx context.Context, query string) (Stmt, error) {
	return that.Scope(ctx).Prepare(ctx, query)
}
