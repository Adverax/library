package migrations

import (
	"context"
	"errors"
	"fmt"
	"github.com/adverax/library/database/sqlite/query"
	"github.com/adverax/library/database/sqlite/sql"
	"github.com/adverax/library/exprs"
	"sort"
	"time"
)

const paramMigration = "migration"

const alreadyInitialized = "2024-02-17T06:59:56.809093200Z"

type MigrationAction func(ctx context.Context, scope sql.Scope) error

type Parameters interface {
	GetParam(ctx context.Context, db sql.DB, key string, defVal string) (string, error)
	SetParam(ctx context.Context, db sql.DB, key string, val string) error
}

type Collector interface {
	AddMigrationFunction(sequence string, action MigrationAction)
	AddMigrationScript(sequence string, expression exprs.Expression)
}

type migration struct {
	sequence string
	action   MigrationAction
}

type migrations []*migration

func (that migrations) Len() int {
	return len(that)
}

func (that migrations) Less(i, j int) bool {
	return that[i].sequence < that[j].sequence
}

func (that migrations) Swap(i, j int) {
	that[i], that[j] = that[j], that[i]
}

type MigrationDefiner interface {
	DefineMigrations(ctx context.Context, migrator Collector) error
}

type MigrationDefinerFunc func(ctx context.Context, migrator Collector) error

func (fn MigrationDefinerFunc) DefineMigrations(ctx context.Context, migrator Collector) error {
	return fn(ctx, migrator)
}

type Migrator struct {
	migrations map[string]*migration
}

func (that *Migrator) Migrate(ctx context.Context, db sql.Database, definers ...MigrationDefiner) error {
	for _, definer := range definers {
		err := definer.DefineMigrations(ctx, that)
		if err != nil {
			return err
		}
	}

	return that.ApplyMigrations(ctx, db)
}

func (that *Migrator) ClearMigrations() {
	that.migrations = nil
}

func (that *Migrator) AddMigrationFunction(sequence string, action MigrationAction) {
	that.append(sequence, action)
}

func (that *Migrator) AddMigrationScript(sequence string, script exprs.Expression) {
	that.append(sequence, makeScriptAction(script))
}

func (that *Migrator) append(sequence string, action MigrationAction) {
	if that.migrations == nil {
		that.migrations = make(map[string]*migration)
	}
	if _, ok := that.migrations[sequence]; ok {
		panic(fmt.Sprintf("migration %s already defined", sequence))
	}
	that.migrations[sequence] = &migration{
		sequence: sequence,
		action:   action,
	}
}

func (that *Migrator) ApplyMigrations(ctx context.Context, database sql.Database) error {
	db, err := database.DB()
	if err != nil {
		return fmt.Errorf("Scope: %w", err)
	}

	migrated, err := that.getMigrationPoint(ctx, db)
	if err != nil {
		return fmt.Errorf("getMigrationPoint: %w", err)
	}

	return that.execute(ctx, migrated, db)
}

func (that *Migrator) execute(ctx context.Context, last string, db sql.DB) error {
	var ms migrations
	for _, m := range that.migrations {
		ms = append(ms, m)
	}
	sort.Sort(ms)
	for _, m := range ms {
		if m.sequence <= last {
			continue
		}

		err := m.action(ctx, db)
		if err != nil {
			return fmt.Errorf("migration action: %s, %w", m.sequence, err)
		}

		err = that.setMigration(ctx, db, m.sequence)
		if err != nil {
			return fmt.Errorf("setMigration: %s: %w", m.sequence, err)
		}
	}

	return nil
}

func (that *Migrator) getMigrationPoint(ctx context.Context, db sql.DB) (string, error) {
	migrated, err := that.getMigration(ctx, db)
	if err != nil {
		_, err := that.buildTable(ctx, db)
		if err != nil {
			return "", fmt.Errorf("ExecContext: %w", err)
		}

		isNew, err := that.IsNew(ctx, db)
		if err != nil {
			return "", fmt.Errorf("IsNew: %w", err)
		}

		if isNew {
			return "", nil
		}

		return alreadyInitialized, nil
	}

	return migrated, nil
}

func (that *Migrator) IsNew(ctx context.Context, db sql.DB) (bool, error) {
	query := query.NewSelect().
		Select(query.FIELD("sql")).
		From(query.TABLE("sqlite_master")).
		Where(exprs.EQ(query.FIELD("tbl_name"), exprs.VALUE("documents")))
	val, err := sql.ReadScalar[string](ctx, db, query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return true, nil
		}
		return false, err
	}
	return val == "", nil
}

func (that *Migrator) GetParam(ctx context.Context, db sql.DB, key string, defVal string) (string, error) {
	query := query.NewSelect().
		Select(query.FIELD("val")).
		From(query.TABLE("bootstrap")).
		Where(exprs.EQ(query.FIELD("key"), exprs.VALUE(key)))
	val, err := sql.ReadScalar[string](ctx, db, query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defVal, nil
		}
		return "", err
	}
	return val, nil
}

func (that *Migrator) SetParam(ctx context.Context, db sql.DB, key string, val string) error {
	query := query.NewInsert("bootstrap").
		Columns("key", "val").
		Values(exprs.VALUE(key), exprs.VALUE(val)).
		OnConflict("UPDATE", []string{"key"}, query.NewSetter().Set("val", exprs.VALUE(val)))
	request := query.Build()
	_, err := db.Exec(ctx, request.Code(), request.Args()...)
	return err
}

func (that *Migrator) getMigration(ctx context.Context, db sql.DB) (string, error) {
	return that.GetParam(ctx, db, paramMigration, "")
}

func (that *Migrator) setMigration(ctx context.Context, db sql.DB, value string) error {
	return that.SetParam(ctx, db, paramMigration, value)
}

func (that *Migrator) buildTable(ctx context.Context, db sql.DB) (bool, error) {
	query := query.NewSelect().
		Select(query.FIELD("count(*)")).
		From(query.TABLE("sqlite_master")).
		Where(exprs.AND(
			exprs.EQ(query.FIELD("type"), exprs.VALUE("table")),
			exprs.EQ(query.FIELD("name"), exprs.VALUE("bootstrap")),
		))
	cnt, err := sql.ReadScalar[int64](ctx, db, query)
	if err != nil {
		return false, err
	}

	if cnt != 0 {
		return false, nil
	}

	script := fmt.Sprintf(`
DROP TABLE IF EXISTS bootstrap;
CREATE TABLE bootstrap (key TEXT PRIMARY KEY, val TEXT);
CREATE UNIQUE INDEX bootstrap_key_idx ON bootstrap (key);
INSERT INTO bootstrap (key, val) VALUES ('%s', '');`, paramMigration)
	_, err = db.Exec(ctx, script)
	if err != nil {
		return false, err
	}

	return true, nil
}

func makeScriptAction(script exprs.Expression) MigrationAction {
	return func(ctx context.Context, scope sql.Scope) error {
		query := script.Build()
		_, err := scope.Exec(ctx, query.Code(), query.Args()...)
		return err
	}
}

func CurrentTimestamp() string {
	const format = "2006-01-02T15:04:05" // ISO 8601 - like 2024-04-05T11:48:13.3034143Z
	return time.Now().Format(format)
}
