package sql

import (
	"context"
	"database/sql"
	"errors"
	"github.com/adverax/library/sync"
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
	DbId(ctx context.Context) DbId
	WithCancel(ctx context.Context) Scope
	Exec(ctx context.Context, query string, args ...interface{}) (Result, error)
	Query(ctx context.Context, query string, args ...interface{}) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) Row
	Begin(ctx context.Context) (Tx, error)
	BeginTx(ctx context.Context, opts *TxOptions) (Tx, error)
	Prepare(ctx context.Context, query string) (Stmt, error)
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
	Scope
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
