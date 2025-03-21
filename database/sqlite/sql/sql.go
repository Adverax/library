package sql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"github.com/adverax/library/core"
	"github.com/adverax/library/sync"
	"strings"
	baseSync "sync"
	"time"
)

// Обертка позволяет
// * работать потокобезопасно
// * отслеживать ошибки
// * отслеживать запросы
// * симулировать вложенные транзакции
// * работать с контекстом

type IsolationLevel = sql.IsolationLevel

const (
	LevelDefault         = sql.LevelDefault
	LevelReadUncommitted = sql.LevelReadUncommitted
	LevelReadCommitted   = sql.LevelReadCommitted
	LevelWriteCommitted  = sql.LevelWriteCommitted
	LevelRepeatableRead  = sql.LevelRepeatableRead
	LevelSnapshot        = sql.LevelSnapshot
	LevelSerializable    = sql.LevelSerializable
	LevelLinearizable    = sql.LevelLinearizable
)

type ContextWithoutCancel struct {
	context.Context
}

func (that *ContextWithoutCancel) Done() <-chan struct{} {
	return nil
}

func NewContextWithoutCancel(ctx context.Context) context.Context {
	return &ContextWithoutCancel{Context: ctx}
}

type DbId string

type TxOptions = sql.TxOptions

type RawBytes = sql.RawBytes

type Out = sql.Out

type DBStats = sql.DBStats

type ColumnType = sql.ColumnType

type Scanner interface {
	Scan(src ...interface{}) error
}

type Action func(ctx context.Context, tx Tx) error

var (
	ErrNoRows              = sql.ErrNoRows
	ErrDatabaseUnreachable = errors.New("database unreachable")
)

type Manipulator interface {
	Exec(ctx context.Context, args ...interface{}) (Result, error)
	Query(ctx context.Context, args ...interface{}) (Rows, error)
	QueryRow(ctx context.Context, args ...interface{}) Row
}

type Scope interface {
	DbId() DbId
	WithCancel(ctx context.Context) Scope
	Exec(ctx context.Context, query string, args ...interface{}) (Result, error)
	Query(ctx context.Context, query string, args ...interface{}) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) Row
	Begin(ctx context.Context) (Tx, error)
	BeginTx(ctx context.Context, opts *TxOptions) (Tx, error)
	Prepare(ctx context.Context, query string) (Stmt, error)
}

type manipulator interface {
	DoExec(ctx context.Context, args ...interface{}) (Result, error)
	DoQuery(ctx context.Context, args ...interface{}) (Rows, error)
	DoQueryRow(ctx context.Context, args ...interface{}) Row
}

type executor interface {
	WithCancel(ctx context.Context) Scope
	DoExec(ctx context.Context, query string, args ...interface{}) (Result, error)
	DoQuery(ctx context.Context, query string, args ...interface{}) (Rows, error)
	DoQueryRow(ctx context.Context, query string, args ...interface{}) Row
	DoPrepare(ctx context.Context, query string) (Stmt, error)
}

type executorEx interface {
	executor
	DbId() DbId
	DoBegin(ctx context.Context) (Tx, error)
	DoBeginTx(ctx context.Context, opts *TxOptions) (Tx, error)
}

type Source interface {
	Scope(ctx context.Context) Scope
}

type DB interface {
	Scope
	sync.RWLocker
	Source
	Ping() error
	PingContext(ctx context.Context) error
	Connection() (*sql.DB, error)
	Close() error
	SetMaxIdleConns(n int)
	SetMaxOpenConns(n int)
	SetConnMaxLifetime(d time.Duration)
	SetConnMaxIdleTime(d time.Duration)
	Stats() DBStats
	Source() string
	Filename() string
}

type Database interface {
	Source
	// Get current database
	DB() (DB, error)
	// Get connection to the database
	Connection() (*sql.DB, error)

	// Execute exclusive transaction without tx param
	Transact(
		ctx context.Context,
		action func(ctx context.Context) error,
	) error
	// Execute exclusive transaction
	Transaction(
		ctx context.Context,
		action Action,
	) error
	// Execute advanced transaction
	TransactionTx(
		ctx context.Context,
		action Action,
		options *TxOptions,
	) error
	// Check transaction
	InTransaction(ctx context.Context) bool
	// Replace database
	Mute(db DB) DB
	// Close database
	Close() error
	// Check database
	IsAlive() bool
}

type terminator interface {
	Term() DB
}

type Tx interface {
	Scope
	Source
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type Stmt interface {
	Manipulator
	Internal() *sql.Stmt
	Source() string
}

type Rows interface {
	Scanner
	Err() error
	Next() bool
	NextResultSet() bool
	Columns() ([]string, error)
	ColumnTypes() ([]*ColumnType, error)
	Close() error
}

type Row interface {
	Scanner
	Err() error
}

type Result interface {
	LastInsertId() (int64, error)
	RowsAffected() (int64, error)
}

type ErrorBuilder interface {
	Build(ctx context.Context, err error, msg string) error
}

type PrepareAction func(ctx context.Context, query string, args ...interface{}) (Stmt, error)
type ExecAction func(ctx context.Context, query string, args ...interface{}) (Result, error)
type QueryAction func(ctx context.Context, query string, args ...interface{}) (Rows, error)
type QueryRowAction func(ctx context.Context, query string, args ...interface{}) Row
type CommitAction func(ctx context.Context) error
type RollbackAction func(ctx context.Context) error
type BeginAction func(ctx context.Context, opts *TxOptions) (Tx, error)

type Handler interface {
	Query(ctx context.Context, action QueryAction, query string, args ...interface{}) (Rows, error)
	QueryRow(ctx context.Context, action QueryRowAction, query string, args ...interface{}) Row
	Exec(ctx context.Context, action ExecAction, query string, args ...interface{}) (Result, error)
	Prepare(ctx context.Context, action PrepareAction, query string) (Stmt, error)
	BeginTx(ctx context.Context, opts *TxOptions, action BeginAction) (Tx, error)
	Commit(ctx context.Context, action CommitAction) error
	Rollback(ctx context.Context, action RollbackAction) error
}

func Register(name string, driver driver.Driver) {
	sql.Register(name, driver)
}

var ErrConnDone = sql.ErrConnDone
var ErrTxDone = sql.ErrTxDone

type database struct {
	baseSync.RWMutex
	db *dbx
}

func NewDatabase(
	db DB,
) Database {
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

	if scope := FromContext(ctx, db.DbId()); scope != nil {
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
		return fmt.Errorf("BeginTx: %w", err)
	}
	ctx2 := ToContext(ctx, tx)
	defer tx.Rollback(ctx2)

	err = action(ctx2, tx)
	if err != nil {
		return fmt.Errorf("action: %w", err)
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
	scope := FromContext(ctx, that.db.DbId())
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

//
//func (that *database) ExecWithCancel(
//	query string,
//	args ...interface{},
//) error {
//	return that.ExecContext(context.Background(), query, args...)
//}
//
//func (that *database) ExecContext(
//	ctx context.Context,
//	query string,
//	args ...interface{},
//) error {
//	return that.Transaction(ctx, func(ctx context.Context, tx Tx) error {
//		_, err := tx.ExecContext(ctx, query, args...)
//		if err != nil {
//			return fmt.Errorf("ExecContext: %w", err)
//		}
//		return nil
//	})
//}
//
//func (that *database) QueryWithCancel(
//	reader func(scanner Scanner) error,
//	query string,
//	args ...interface{},
//) error {
//	return that.QueryContext(context.Background(), reader, query, args...)
//}
//
//func (that *database) QueryContext(
//	ctx context.Context,
//	reader func(scanner Scanner) error,
//	query string,
//	args ...interface{},
//) error {
//	scope, err := that.Scope(ctx)
//	if err != nil {
//		return err
//	}
//
//	rs, err := scope.QueryContext(ctx, query, args...)
//	if err != nil {
//		return fmt.Errorf("ExecContext: %w", err)
//	}
//	defer rs.Close()
//
//	for rs.Next() {
//		err := reader(rs)
//		if err != nil {
//			return fmt.Errorf("reader: %w", err)
//		}
//	}
//
//	if err := rs.Err(); err != nil {
//		if core.Cause(err) != ErrNoRows {
//			return fmt.Errorf("Err: %w", err)
//		}
//	}
//
//	return nil
//}
//
//func (that *database) QueryRowWithCancel(
//	reader func(row Row) error,
//	query string,
//	args ...interface{},
//) error {
//	return that.QueryRowContext(context.Background(), reader, query, args...)
//}
//
//func (that *database) QueryRowContext(
//	ctx context.Context,
//	reader func(row Row) error,
//	query string,
//	args ...interface{},
//) error {
//	scope, err := that.Scope(ctx)
//	if err != nil {
//		return err
//	}
//
//	r := scope.QueryRowContext(ctx, query, args...)
//	if err := reader(r); err != nil {
//		return fmt.Errorf("reader: %w", err)
//	}
//
//	return nil
//}

type cancelableManipulator struct {
	manipulator
}

func (that *cancelableManipulator) Exec(ctx context.Context, args ...interface{}) (Result, error) {
	return that.manipulator.DoExec(ctx, args...)
}

func (that *cancelableManipulator) Query(ctx context.Context, args ...interface{}) (Rows, error) {
	return that.manipulator.DoQuery(ctx, args...)
}

func (that *cancelableManipulator) QueryRow(ctx context.Context, args ...interface{}) Row {
	return that.manipulator.DoQueryRow(ctx, args...)
}

type cancelableExecutor struct {
	executor
}

func (that *cancelableExecutor) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.executor.DoExec(ctx, query, args...)
}

func (that *cancelableExecutor) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.executor.DoQuery(ctx, query, args...)
}

func (that *cancelableExecutor) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.executor.DoQueryRow(ctx, query, args...)
}

func (that *cancelableExecutor) Prepare(ctx context.Context, query string) (Stmt, error) {
	return that.executor.DoPrepare(ctx, query)
}

type cancelableExecutorEx struct {
	executorEx
}

func (that *cancelableExecutorEx) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.executorEx.DoExec(ctx, query, args...)
}

func (that *cancelableExecutorEx) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.executorEx.DoQuery(ctx, query, args...)
}

func (that *cancelableExecutorEx) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.executorEx.DoQueryRow(ctx, query, args...)
}

func (that *cancelableExecutorEx) Begin(ctx context.Context) (Tx, error) {
	return that.executorEx.DoBegin(ctx)
}

func (that *cancelableExecutorEx) BeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return that.executorEx.DoBeginTx(ctx, opts)
}

func (that *cancelableExecutorEx) Prepare(ctx context.Context, query string) (Stmt, error) {
	return that.executorEx.DoPrepare(ctx, query)
}

type db struct {
	*sql.DB
	baseSync.RWMutex
	dbId    DbId
	errors  ErrorBuilder
	source  string
	handler Handler
}

func (that *db) Source() string {
	return that.source
}

func (that *db) Filename() string {
	return strings.TrimPrefix(that.source, "file:")
}

func (that *db) Term() DB {
	return that
}

func (that *db) Scope(ctx context.Context) Scope {
	if scope := FromContext(ctx, that.DbId()); scope != nil {
		return scope
	}

	return that
}

func (that *db) Connection() (*sql.DB, error) {
	return that.DB, nil
}

func (that *db) DbId() DbId {
	return that.dbId
}

func (that *db) WithCancel(ctx context.Context) Scope {
	return &cancelableExecutorEx{executorEx: that}
}

func (that *db) Prepare(ctx context.Context, query string) (Stmt, error) {
	return that.DoPrepare(NewContextWithoutCancel(ctx), query)
}

func (that *db) DoPrepare(ctx context.Context, query string) (Stmt, error) {
	return that.handler.Prepare(ctx, func(ctx context.Context, query string, args ...interface{}) (Stmt, error) {
		s, err := that.DB.PrepareContext(ctx, query)
		if err != nil {
			return nil, that.errors.Build(ctx, err, "DB.PrepareContext")
		}
		return &stmt{s: s, db: that, source: query}, nil
	}, query)
}

func (that *db) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.DoExec(NewContextWithoutCancel(ctx), query, args...)
}

func (that *db) DoExec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.handler.Exec(ctx, func(ctx context.Context, query string, args ...interface{}) (Result, error) {
		res, err := that.DB.ExecContext(ctx, query, args...)
		if err != nil {
			return nil, that.errors.Build(ctx, err, "DB.ExecContext")
		}

		return &result{res: res, db: that, ctx: ctx}, nil
	}, query, args...)
}

func (that *db) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.DoQuery(NewContextWithoutCancel(ctx), query, args...)
}

func (that *db) DoQuery(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.handler.Query(ctx, func(ctx context.Context, query string, args ...interface{}) (Rows, error) {
		rs, err := that.DB.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, that.errors.Build(ctx, err, "DB.QueryContext")
		}

		return &rows{rows: rs, db: that, ctx: ctx}, nil
	}, query, args...)
}

func (that *db) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.DoQueryRow(NewContextWithoutCancel(ctx), query, args...)
}

func (that *db) DoQueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.handler.QueryRow(ctx, func(ctx context.Context, query string, args ...interface{}) Row {
		r := that.DB.QueryRowContext(ctx, query, args...)
		return &row{row: r, db: that, ctx: ctx}
	}, query, args...)
}

func (that *db) Begin(ctx context.Context) (Tx, error) {
	return that.DoBegin(NewContextWithoutCancel(ctx))
}

func (that *db) DoBegin(ctx context.Context) (Tx, error) {
	return that.DoBeginTx(ctx, nil)
}

func (that *db) BeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return that.DoBeginTx(NewContextWithoutCancel(ctx), nil)
}

func (that *db) DoBeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return that.handler.BeginTx(ctx, opts, func(ctx context.Context, opts *TxOptions) (Tx, error) {
		res, err := that.DB.BeginTx(ctx, opts)
		if err != nil {
			return nil, that.errors.Build(ctx, err, "that.BeginTx")
		}

		return &tx{tx: res, db: that, latch: sync.NewLatch(that, 1)}, nil
	})
}

type dbx struct {
	DB
}

func newDBx(db DB) *dbx {
	if db == nil {
		return nil
	}

	if d, ok := db.(terminator); ok {
		db = d.Term()
	}

	return &dbx{DB: db}
}

func (that *dbx) WithCancel(ctx context.Context) Scope {
	return &cancelableExecutorEx{executorEx: that}
}

func (that *dbx) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.DoExec(NewContextWithoutCancel(ctx), query, args...)
}

func (that *dbx) DoExec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	that.DB.Lock()
	defer that.DB.Unlock()

	return that.DB.Exec(ctx, query, args...)
}

func (that *dbx) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.DoQuery(NewContextWithoutCancel(ctx), query, args...)
}

func (that *dbx) DoQuery(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	that.DB.RLock()
	defer that.DB.RUnlock()

	return that.DB.Query(ctx, query, args...)
}

func (that *dbx) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.DoQueryRow(NewContextWithoutCancel(ctx), query, args...)
}

func (that *dbx) DoQueryRow(ctx context.Context, query string, args ...interface{}) Row {
	that.DB.RLock()
	defer that.DB.RUnlock()

	return that.DB.QueryRow(ctx, query, args...)
}

func (that *dbx) Begin(ctx context.Context) (Tx, error) {
	return that.DoBegin(NewContextWithoutCancel(ctx))
}

func (that *dbx) DoBegin(ctx context.Context) (Tx, error) {
	that.DB.Lock()
	return that.DB.Begin(ctx)
}

func (that *dbx) BeginTx(ctx context.Context, options *TxOptions) (Tx, error) {
	return that.DoBeginTx(NewContextWithoutCancel(ctx), options)
}

func (that *dbx) DoBeginTx(ctx context.Context, options *TxOptions) (Tx, error) {
	that.DB.Lock()
	return that.DB.BeginTx(ctx, options)
}

func (that *dbx) Prepare(ctx context.Context, query string) (Stmt, error) {
	return that.DoPrepare(NewContextWithoutCancel(ctx), query)
}

func (that *dbx) DoPrepare(ctx context.Context, query string) (Stmt, error) {
	that.DB.RLock()
	defer that.DB.RUnlock()

	s, err := that.DB.Prepare(ctx, query)
	if err != nil {
		return nil, err
	}

	return &stmtx{Stmt: s, db: that.DB}, nil
}

type tx struct {
	latch *sync.Latch
	db    *db
	tx    *sql.Tx
}

func (that *tx) DbId() DbId {
	return that.db.dbId
}

func (that *tx) Scope(ctx context.Context) Scope {
	if scope := FromContext(ctx, that.DbId()); scope != nil {
		return scope
	}

	return that
}

func (that *tx) WithCancel(ctx context.Context) Scope {
	return &cancelableExecutorEx{executorEx: that}
}

func (that *tx) Begin(ctx context.Context) (Tx, error) {
	return that.DoBegin(NewContextWithoutCancel(ctx))
}

func (that *tx) DoBegin(ctx context.Context) (Tx, error) {
	return &tx2{tx: that.tx, db: that.db, level: 1}, nil
}

func (that *tx) BeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return that.DoBeginTx(NewContextWithoutCancel(ctx), opts)
}

func (that *tx) DoBeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return &tx2{tx: that.tx, db: that.db, level: 1}, nil
}

func (that *tx) Commit(ctx context.Context) error {
	defer that.latch.Unlock()

	return that.db.handler.Commit(ctx, func(ctx context.Context) error {
		err := that.tx.Commit()
		if err != nil {
			return that.db.errors.Build(context.Background(), err, "Tx.Commit")
		}
		return nil
	})
}

func (that *tx) Rollback(ctx context.Context) error {
	defer that.latch.Unlock()

	return that.db.handler.Rollback(ctx, func(ctx context.Context) error {
		err := that.tx.Rollback()
		if err != nil {
			if errors.Is(err, ErrTxDone) {
				return err
			}
			return that.db.errors.Build(context.Background(), err, "Tx.Rollback")
		}

		return nil
	})
}

func (that *tx) Prepare(ctx context.Context, query string) (Stmt, error) {
	return that.DoPrepare(NewContextWithoutCancel(ctx), query)
}

func (that *tx) DoPrepare(ctx context.Context, query string) (Stmt, error) {
	s, err := that.tx.PrepareContext(ctx, query)
	if err != nil {
		return nil, that.db.errors.Build(ctx, err, "Tx.PrepareContext")
	}
	return &stmt{s: s, db: that.db, source: query}, nil
}

func (that *tx) Stmt(ctx context.Context, stmt Stmt) Stmt {
	return that.DoStmt(NewContextWithoutCancel(ctx), stmt)
}

func (that *tx) DoStmt(ctx context.Context, s Stmt) Stmt {
	ss := that.tx.StmtContext(ctx, s.Internal())
	return &stmt{s: ss, db: that.db, source: s.Source()}
}

func (that *tx) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.DoExec(NewContextWithoutCancel(ctx), query, args...)
}

func (that *tx) DoExec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.db.handler.Exec(ctx, func(ctx context.Context, query string, args ...interface{}) (Result, error) {
		res, err := that.tx.ExecContext(ctx, query, args...)
		if err != nil {
			return nil, that.db.errors.Build(ctx, err, "Tx.ExecContext: %w")
		}
		return &result{res: res, db: that.db, ctx: ctx}, nil
	}, query, args...)
}

func (that *tx) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.DoQuery(NewContextWithoutCancel(ctx), query, args...)
}

func (that *tx) DoQuery(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.db.handler.Query(ctx, func(ctx context.Context, query string, args ...interface{}) (Rows, error) {
		rs, err := that.tx.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, that.db.errors.Build(ctx, err, "Tx.QueryContext")
		}

		return &rows{rows: rs, db: that.db, ctx: ctx}, nil
	}, query, args...)
}

func (that *tx) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.DoQueryRow(NewContextWithoutCancel(ctx), query, args...)
}

func (that *tx) DoQueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.db.handler.QueryRow(ctx, func(ctx context.Context, query string, args ...interface{}) Row {
		r := that.tx.QueryRowContext(ctx, query, args...)
		return &row{row: r, db: that.db, ctx: ctx}
	}, query, args...)
}

type tx2 struct {
	db    *db
	tx    *sql.Tx
	level int
}

func (that *tx2) DbId() DbId {
	return that.db.dbId
}

func (that *tx2) Scope(ctx context.Context) Scope {
	if scope := FromContext(ctx, that.DbId()); scope != nil {
		return scope
	}

	return that
}

func (that *tx2) WithCancel(ctx context.Context) Scope {
	return &cancelableExecutorEx{executorEx: that}
}

func (that *tx2) Begin(ctx context.Context) (Tx, error) {
	return that.DoBegin(NewContextWithoutCancel(ctx))
}

func (that *tx2) DoBegin(ctx context.Context) (Tx, error) {
	return &tx2{tx: that.tx, db: that.db, level: that.level + 1}, nil
}

func (that *tx2) BeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return that.DoBeginTx(NewContextWithoutCancel(ctx), opts)
}

func (that *tx2) DoBeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return &tx2{tx: that.tx, db: that.db, level: that.level + 1}, nil
}

func (that *tx2) Commit(ctx context.Context) error {
	return nil
}

func (that *tx2) Rollback(ctx context.Context) error {
	return nil
}

func (that *tx2) Prepare(ctx context.Context, query string) (Stmt, error) {
	return that.DoPrepare(NewContextWithoutCancel(ctx), query)
}

func (that *tx2) DoPrepare(ctx context.Context, query string) (Stmt, error) {
	s, err := that.tx.PrepareContext(ctx, query)
	if err != nil {
		return nil, that.db.errors.Build(ctx, err, "Tx2.PrepareContext")
	}
	return &stmt{s: s, db: that.db, source: query}, nil
}

func (that *tx2) Stmt(ctx context.Context, stmt Stmt) Stmt {
	return that.DoStmt(ctx, stmt)
}

func (that *tx2) DoStmt(ctx context.Context, s Stmt) Stmt {
	ss := that.tx.StmtContext(ctx, s.Internal())
	return &stmt{s: ss, db: that.db, source: s.Source()}
}

func (that *tx2) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.DoExec(NewContextWithoutCancel(ctx), query, args...)
}

func (that *tx2) DoExec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return that.db.handler.Exec(ctx, func(ctx context.Context, query string, args ...interface{}) (Result, error) {
		res, err := that.tx.ExecContext(ctx, query, args...)
		if err != nil {
			return nil, that.db.errors.Build(ctx, err, "Tx2.ExecContext: %w")
		}
		return &result{res: res, db: that.db, ctx: ctx}, nil
	}, query, args...)
}

func (that *tx2) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.DoQuery(NewContextWithoutCancel(ctx), query, args...)
}

func (that *tx2) DoQuery(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return that.db.handler.Query(ctx, func(ctx context.Context, query string, args ...interface{}) (Rows, error) {
		rs, err := that.tx.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, that.db.errors.Build(ctx, err, "Tx2.QueryContext")
		}

		return &rows{rows: rs, db: that.db, ctx: ctx}, nil
	}, query, args...)
}

func (that *tx2) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.DoQueryRow(NewContextWithoutCancel(ctx), query, args...)
}

func (that *tx2) DoQueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return that.db.handler.QueryRow(ctx, func(ctx context.Context, query string, args ...interface{}) Row {
		r := that.tx.QueryRowContext(ctx, query, args...)
		return &row{row: r, db: that.db, ctx: ctx}
	}, query, args...)
}

type stmtx struct {
	Stmt
	db DB
}

func (that *stmtx) WithCancel(ctx context.Context) Manipulator {
	return &cancelableManipulator{manipulator: that}
}

func (that *stmtx) Exec(ctx context.Context, args ...interface{}) (Result, error) {
	return that.DoExec(NewContextWithoutCancel(ctx), args...)
}

func (that *stmtx) DoExec(ctx context.Context, args ...interface{}) (Result, error) {
	that.db.Lock()
	defer that.db.Unlock()

	return that.Stmt.Exec(ctx, args...)
}

func (that *stmtx) Query(ctx context.Context, args ...interface{}) (Rows, error) {
	return that.DoQuery(NewContextWithoutCancel(ctx), args...)
}

func (that *stmtx) DoQuery(ctx context.Context, args ...interface{}) (Rows, error) {
	that.db.RLock()
	defer that.db.RUnlock()

	return that.Stmt.Query(ctx, args...)
}

func (that *stmtx) QueryRow(ctx context.Context, args ...interface{}) Row {
	return that.DoQueryRow(NewContextWithoutCancel(ctx), args...)
}

func (that *stmtx) DoQueryRow(ctx context.Context, args ...interface{}) Row {
	that.db.RLock()
	defer that.db.RUnlock()

	return that.Stmt.QueryRow(ctx, args...)
}

type stmt struct {
	s      *sql.Stmt
	db     *db
	err    error
	source string
}

func (that *stmt) Source() string {
	return that.source
}

func (that *stmt) Internal() *sql.Stmt {
	return that.s
}

func (that *stmt) WithCancel(ctx context.Context) Manipulator {
	return &cancelableManipulator{manipulator: that}
}

func (that *stmt) Exec(ctx context.Context, args ...interface{}) (Result, error) {
	return that.DoExec(NewContextWithoutCancel(ctx), args...)
}

func (that *stmt) DoExec(ctx context.Context, args ...interface{}) (Result, error) {
	return that.db.handler.Exec(ctx, func(ctx context.Context, query string, args ...interface{}) (Result, error) {
		res, err := that.s.ExecContext(ctx, args...)
		if err != nil {
			return nil, that.db.errors.Build(ctx, err, "stmt.ExecContext")
		}

		return &result{res: res, db: that.db, ctx: ctx}, nil
	}, that.source, args...)
}

func (that *stmt) Query(ctx context.Context, args ...interface{}) (Rows, error) {
	return that.DoQuery(NewContextWithoutCancel(ctx), args...)
}

func (that *stmt) DoQuery(ctx context.Context, args ...interface{}) (Rows, error) {
	return that.db.handler.Query(ctx, func(ctx context.Context, query string, args ...interface{}) (Rows, error) {
		rs, err := that.s.QueryContext(ctx, args...)
		if err != nil {
			return nil, that.db.errors.Build(ctx, err, "stmt.QueryContext")
		}

		return &rows{rows: rs, db: that.db, ctx: ctx}, nil
	}, that.source, args...)
}

func (that *stmt) QueryRow(ctx context.Context, args ...interface{}) Row {
	return that.DoQueryRow(NewContextWithoutCancel(ctx), args...)
}

func (that *stmt) DoQueryRow(ctx context.Context, args ...interface{}) Row {
	return that.db.handler.QueryRow(ctx, func(ctx context.Context, query string, args ...interface{}) Row {
		r := that.s.QueryRowContext(ctx, args...)
		return &row{row: r, db: that.db, ctx: ctx}
	}, that.source, args...)
}

func (that *stmt) Close() error {
	err := that.s.Close()
	if err != nil {
		return that.db.errors.Build(context.Background(), err, "stmt.Close")
	}
	return nil
}

type rows struct {
	db   *db
	rows *sql.Rows
	ctx  context.Context
}

func (that *rows) Next() bool {
	return that.rows.Next()
}

func (that *rows) NextResultSet() bool {
	return that.rows.NextResultSet()
}

func (that *rows) Err() error {
	err := that.rows.Err()
	if err != nil {
		return that.db.errors.Build(that.ctx, err, "rows.Err")
	}
	return nil
}

func (that *rows) Columns() ([]string, error) {
	cols, err := that.rows.Columns()
	if err != nil {
		return nil, that.db.errors.Build(that.ctx, err, "rows.Columns")
	}
	return cols, nil
}

func (that *rows) ColumnTypes() ([]*ColumnType, error) {
	res, err := that.rows.ColumnTypes()
	if err != nil {
		return nil, that.db.errors.Build(that.ctx, err, "rows.ColumnTypes")
	}
	return res, nil
}

func (that *rows) Scan(dest ...interface{}) error {
	err := that.rows.Scan(dest...)
	if err != nil {
		return that.db.errors.Build(that.ctx, err, "rows.Scan")
	}
	return nil
}

func (that *rows) Close() error {
	err := that.rows.Close()
	if err != nil {
		return that.db.errors.Build(that.ctx, err, "rows.Close")
	}
	return nil
}

type row struct {
	err error
	row *sql.Row
	db  *db
	ctx context.Context
}

func (that *row) Scan(dest ...interface{}) error {
	if that.err != nil {
		return that.err
	}

	err := that.row.Scan(dest...)
	if err != nil {
		return that.db.errors.Build(that.ctx, err, "rows.Scan")
	}
	return nil
}

func (that *row) Err() error {
	return that.err
}

type result struct {
	db  *db
	res sql.Result
	ctx context.Context
}

func (res *result) LastInsertId() (int64, error) {
	id, err := res.res.LastInsertId()
	if err != nil {
		return 0, res.db.errors.Build(res.ctx, err, "result.LastInsertId")
	}
	return id, nil
}

func (res *result) RowsAffected() (int64, error) {
	n, err := res.res.RowsAffected()
	if err != nil {
		return 0, res.db.errors.Build(res.ctx, err, "result.RowsAffected")
	}
	return n, nil
}

func init() {
	sql.ErrNoRows = core.ErrNoMatch
	ErrNoRows = sql.ErrNoRows
}

type invalidScope struct {
	err error
}

func (that *invalidScope) DbId() DbId {
	return "invalid"
}

func (that *invalidScope) WithCancel(ctx context.Context) Scope {
	return that
}

func (that *invalidScope) Exec(ctx context.Context, query string, args ...interface{}) (Result, error) {
	return nil, that.err
}

func (that *invalidScope) Query(ctx context.Context, query string, args ...interface{}) (Rows, error) {
	return nil, that.err
}

func (that *invalidScope) QueryRow(ctx context.Context, query string, args ...interface{}) Row {
	return &invalidRow{err: that.err}
}

func (that *invalidScope) Begin(ctx context.Context) (Tx, error) {
	return nil, that.err
}

func (that *invalidScope) BeginTx(ctx context.Context, opts *TxOptions) (Tx, error) {
	return nil, that.err
}

func (that *invalidScope) Prepare(ctx context.Context, query string) (Stmt, error) {
	return nil, that.err
}

type invalidRow struct {
	err error
}

func (that *invalidRow) Err() error {
	return that.err
}

func (that *invalidRow) Scan(src ...interface{}) error {
	return that.err
}
