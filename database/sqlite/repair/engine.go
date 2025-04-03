package repair

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/adverax/library/core"
	"github.com/adverax/library/database/sqlite/sql"
	"github.com/adverax/library/files"
	"github.com/adverax/library/log"
	"github.com/adverax/library/os/processes"
)

const logEntity = "DATABASE"

type Opener interface {
	// FileName returns database file name
	FileName() string
	// Build builds new database
	Build(ctx context.Context) (sql.DB, error)
	// Open opens existing database
	Open(ctx context.Context) (sql.DB, error)
	// Commit commits database
	Commit(ctx context.Context, db sql.DB) error
}

type Migrator interface {
	Apply(ctx context.Context, database sql.DB) error
}

type Engine struct {
	allowCheck  bool
	allowVacuum bool
	logger      log.Logger
	migrator    Migrator
}

func (that *Engine) Execute(ctx context.Context, opener Opener) (sql.DB, error) {
	db, err := that.open(ctx, opener)
	if err != nil {
		return nil, core.WrapError("open", err)
	}

	err = that.execute(ctx, db, opener)
	if err != nil {
		_ = db.Close()
		return nil, core.WrapError("execute", err)
	}

	return db, nil
}

func (that *Engine) open(ctx context.Context, opener Opener) (sql.DB, error) {
	db, err := opener.Open(ctx)
	if err == nil {
		err = that.control(ctx, db)
		if err == nil {
			return db, nil
		}

		e := db.Close()
		if e != nil {
			return nil, e
		}
	}

	db, err = that.recover(ctx, opener, err)
	if err != nil {
		return nil, core.WrapError("recover", err)
	}

	return db, nil
}

func (that *Engine) execute(ctx context.Context, db sql.DB, opener Opener) error {
	err := that.migrate(ctx, db)
	if err != nil {
		return core.WrapError("migrate", err)
	}

	err = opener.Commit(ctx, db)
	if err != nil {
		return core.WrapError("commit", err)
	}

	return nil
}

func (that *Engine) control(ctx context.Context, db sql.DB) error {
	err := that.check(ctx, db)
	if err != nil {
		return err
	}

	err = that.vacuum(ctx, db)
	if err != nil {
		return err
	}

	return nil
}

func (that *Engine) check(ctx context.Context, db sql.DB) error {
	if !that.allowCheck {
		return nil
	}

	that.logger.
		WithField(log.FieldKeyEntity, logEntity).
		Notice(ctx, "INTEGRITY CHECK...")
	const query = `PRAGMA integrity_check`
	_, err := db.Exec(ctx, query)
	if err != nil {
		return err
	}
	that.logger.
		WithField(log.FieldKeyEntity, logEntity).
		Notice(ctx, "INTEGRITY CHECK FINISHED")
	return nil
}

func (that *Engine) vacuum(ctx context.Context, db sql.DB) error {
	if !that.allowVacuum {
		return nil
	}

	that.logger.
		WithField(log.FieldKeyEntity, logEntity).
		Notice(ctx, "VACUUM...")
	const query = `VACUUM`
	_, err := db.Exec(ctx, query)
	if err != nil {
		return err
	}
	that.logger.
		WithField(log.FieldKeyEntity, logEntity).
		Notice(ctx, "VACUUM FINISHED")
	return nil
}

func (that *Engine) recover(ctx context.Context, opener Opener, err error) (sql.DB, error) {
	that.logger.
		WithField(log.FieldKeyEntity, logEntity).
		WithError(err).Notice(ctx, "RECOVERING...")

	filename := opener.FileName()
	oldFileName := filename + ".old"
	newFileName := filename + ".new"

	_ = os.Remove(newFileName)
	_ = os.Remove(oldFileName)

	defer os.Remove(newFileName)
	defer os.Rename(oldFileName, filename)
	defer os.Remove(oldFileName)

	err = that.doRecover(
		ctx,
		filepath.Dir(filename),
		filepath.Base(filename),
		filepath.Base(newFileName),
	)
	if err != nil {
		return nil, core.WrapError("doRecover", err)
	}

	that.logger.
		WithField(log.FieldKeyEntity, logEntity).
		Notice(ctx, "RECOVERED")

	_ = os.Rename(filename, oldFileName)
	_ = os.Rename(newFileName, filename)

	db, err := opener.Build(ctx)
	if err != nil {
		return nil, err
	}

	_ = os.Remove(oldFileName)

	return db, nil
}

func (that *Engine) doRecover(
	ctx context.Context,
	wd string,
	src string,
	dst string,
) error {
	doctor := filepath.Join(wd, files.Executable("sqlite3"))
	if !files.FileExists(doctor) {
		that.logger.
			WithField(log.FieldKeyEntity, logEntity).
			Notice(ctx, "RECOVERING SKIPPED (can't find sqlite3)")
		return nil
	}

	const temp = "temp.dat"
	tempFileName := filepath.Join(wd, temp)
	_ = os.Remove(tempFileName)
	defer os.Remove(tempFileName)

	err := that.exportData(ctx, wd, doctor, src, temp)
	if err != nil {
		return core.WrapError("exportData", err)
	}

	err = that.importData(ctx, wd, doctor, temp, dst)
	if err != nil {
		return core.WrapError("importData", err)
	}

	return nil
}

func (that *Engine) migrate(ctx context.Context, db sql.DB) error {
	that.logger.
		WithField(log.FieldKeyEntity, logEntity).
		Notice(ctx, "APPLY MIGRATIONS...")

	err := that.migrator.Apply(ctx, db)
	if err != nil {
		return core.WrapError("applyMigrations", err)
	}

	that.logger.
		WithField(log.FieldKeyEntity, logEntity).
		Notice(ctx, "MIGRATIONS APPLIED")

	return nil
}

func (that *Engine) exportData(ctx context.Context, wd string, doctor string, src, dst string) error {
	outfile, err := os.Create(filepath.Join(wd, dst))
	if err != nil {
		return err
	}
	defer outfile.Close()

	cmd := exec.CommandContext(ctx, doctor, src, ".recover")
	cmd.Dir = wd
	cmd.Stdout = outfile
	processes.HideConsole(cmd)
	err = cmd.Run()
	if err != nil {
		return core.WrapError("exec.Command", err)
	}

	return nil
}

func (that *Engine) importData(ctx context.Context, wd string, doctor, src, dst string) error {
	infile, err := os.Open(filepath.Join(wd, src))
	if err != nil {
		return err
	}
	defer infile.Close()

	buf := bytes.NewBuffer(nil)
	cmd := exec.CommandContext(ctx, doctor, dst)
	cmd.Dir = wd
	cmd.Stdin = infile
	cmd.Stderr = buf
	processes.HideConsole(cmd)
	err = cmd.Run()
	if err != nil {
		text := err.Error()
		if text != "exit status 1" {
			return core.WrapError("exec.Command", err)
		}
	}

	if buf.Len() != 0 {
		lines := strings.Split(buf.String(), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			that.logger.Warning(ctx, line)
		}
	}

	return nil
}
