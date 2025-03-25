package repair

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/adverax/library/database/sqlite/sql"
	"github.com/adverax/library/files"
	"github.com/adverax/library/log"
	"github.com/adverax/library/os/processes"
)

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
	db, err := opener.Open(ctx)
	if err == nil {
		err = that.control(ctx, db)
		if err == nil {
			return nil, nil
		}

		e := db.Close()
		if e != nil {
			return nil, e
		}
	}

	db, err = that.recover(ctx, opener, err)
	if err != nil {
		return nil, fmt.Errorf("recover: %w", err)
	}

	err = that.execute(ctx, db, opener)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("execute: %w", err)
	}

	return db, nil
}

func (that *Engine) execute(ctx context.Context, db sql.DB, opener Opener) error {
	err := that.migrate(ctx, db)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	err = opener.Commit(ctx, db)
	if err != nil {
		return fmt.Errorf("commit: %w", err)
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

	fmt.Println("DATABASE: INTEGRITY CHECK...")
	that.logger.Info(ctx, "DATABASE: INTEGRITY CHECK...")
	const query = `PRAGMA integrity_check`
	_, err := db.Exec(ctx, query)
	if err != nil {
		return err
	}
	fmt.Println("DATABASE: INTEGRITY CHECK FINISHED")
	that.logger.Info(ctx, "DATABASE: INTEGRITY CHECK FINISHED")
	return nil
}

func (that *Engine) vacuum(ctx context.Context, db sql.DB) error {
	if !that.allowVacuum {
		return nil
	}

	fmt.Println("DATABASE: VACUUM...")
	that.logger.Info(ctx, "DATABASE: VACUUM...")
	const query = `VACUUM`
	_, err := db.Exec(ctx, query)
	if err != nil {
		return err
	}
	fmt.Println("DATABASE: VACUUM FINISHED")
	that.logger.Info(ctx, "DATABASE: VACUUM FINISHED")
	return nil
}

func (that *Engine) recover(ctx context.Context, opener Opener, err error) (sql.DB, error) {
	filename := opener.FileName()
	if !files.FileExists(filename) {
		err := os.MkdirAll(filepath.Dir(filename), 0755)
		if err != nil {
			return nil, err
		}
		return opener.Build(ctx)
	}

	fmt.Println("DATABASE: RECOVERING...")
	that.logger.WithError(err).Info(ctx, "DATABASE: RECOVERING...")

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
		return nil, fmt.Errorf("doRecover: %w", err)
	}

	fmt.Println("DATABASE: RECOVERED")
	that.logger.Info(ctx, "DATABASE: RECOVERED")

	err = os.Rename(filename, oldFileName)
	if err != nil {
		return nil, err
	}

	err = os.Rename(newFileName, filename)
	if err != nil {
		return nil, err
	}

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
	if !files.FileExists(filepath.Join(wd, files.Executable("sqlite3"))) {
		return fmt.Errorf("sqlite3.exe not found in %s", wd)
	}

	const temp = "temp.dat"
	tempFileName := filepath.Join(wd, temp)
	_ = os.Remove(tempFileName)
	defer os.Remove(tempFileName)

	err := that.exportData(ctx, wd, src, temp)
	if err != nil {
		return fmt.Errorf("exportData: %w", err)
	}

	err = that.importData(ctx, wd, temp, dst)
	if err != nil {
		return fmt.Errorf("importData: %w", err)
	}

	return nil
}

func (that *Engine) migrate(ctx context.Context, db sql.DB) error {
	fmt.Println("APPLY DATABASE MIGRATIONS...")
	that.logger.Info(ctx, "APPLY DATABASE MIGRATIONS...")

	err := that.migrator.Apply(ctx, db)
	if err != nil {
		return fmt.Errorf("applyMigrations: %w", err)
	}

	fmt.Println("DATABASE MIGRATIONS APPLIED")
	that.logger.Info(ctx, "DATABASE MIGRATIONS APPLIED")

	return nil
}

func (that *Engine) exportData(ctx context.Context, wd string, src, dst string) error {
	outfile, err := os.Create(filepath.Join(wd, dst))
	if err != nil {
		return err
	}
	defer outfile.Close()

	cmd := exec.CommandContext(ctx, "./sqlite3.exe", src, ".recover")
	cmd.Dir = wd
	cmd.Stdout = outfile
	processes.HideConsole(cmd)
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("exec.Command: %w", err)
	}

	return nil
}

func (that *Engine) importData(ctx context.Context, wd string, src, dst string) error {
	infile, err := os.Open(filepath.Join(wd, src))
	if err != nil {
		return err
	}
	defer infile.Close()

	buf := bytes.NewBuffer(nil)
	cmd := exec.CommandContext(ctx, "./sqlite3.exe", dst)
	cmd.Dir = wd
	cmd.Stdin = infile
	cmd.Stderr = buf
	processes.HideConsole(cmd)
	err = cmd.Run()
	if err != nil {
		text := err.Error()
		if text != "exit status 1" {
			return fmt.Errorf("exec.Command: %w", err)
		}
	}

	if buf.Len() != 0 {
		lines := strings.Split(buf.String(), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fmt.Println(line)
			that.logger.Warning(ctx, line)
		}
	}

	return nil
}
