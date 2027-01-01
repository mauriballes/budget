package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/database/migrations"
)

type Backup struct{}

func (*Backup) Name() string { return "backup" }

func (*Backup) Description() string {
	return "Write a complete copy of the database to a new file; safe while the app is running"
}

func (*Backup) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "path", Description: "The file to create", Required: true}}
}

func (*Backup) Run(ctx context.Context, c *console.Console) error {
	path := c.Args[0]
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%s already exists; choose a new file", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := writeBackup(ctx, path); err != nil {
		return err
	}
	c.Success("Backed up to " + path)
	return nil
}

func BackUpBeforeMigrating(ctx context.Context, c *console.Console) error {
	tables, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table'`)
	if err != nil || tables == 0 {
		return err
	}
	pending, err := firstPendingMigration(ctx)
	if err != nil || pending == "" {
		return err
	}
	dir, err := backupsDir(ctx)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "before-"+pending+".db")
	if err := writeBackup(ctx, path); err != nil {
		return fmt.Errorf("backup before migrating: %w", err)
	}
	c.Success("Backed up to " + path)
	return nil
}

func LastBackupBeforeMigrating(ctx context.Context) (*time.Time, error) {
	dir, err := backupsDir(ctx)
	if err != nil {
		return nil, err
	}
	paths, err := filepath.Glob(filepath.Join(dir, "before-*.db"))
	if err != nil {
		return nil, err
	}
	var last *time.Time
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if made := info.ModTime(); last == nil || made.After(*last) {
			last = &made
		}
	}
	return last, nil
}

func backupsDir(ctx context.Context) (string, error) {
	database, err := db.SelectOne[string](ctx, `SELECT file FROM pragma_database_list WHERE name = 'main'`)
	return filepath.Join(filepath.Dir(database), "backups"), err
}

func firstPendingMigration(ctx context.Context) (string, error) {
	statuses, err := db.Migrator{DB: db.From(ctx), Migrations: migrations.All}.Status(ctx)
	if err != nil {
		return "", err
	}
	for _, status := range statuses {
		if status.Batch == 0 {
			return status.Name, nil
		}
	}
	return "", nil
}

func writeBackup(ctx context.Context, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	partial := path + ".partial"
	if err := os.Remove(partial); err != nil && !os.IsNotExist(err) {
		return err
	}
	defer os.Remove(partial)
	if _, err := db.From(ctx).ExecContext(ctx, `VACUUM INTO ?`, partial); err != nil {
		return err
	}
	if err := os.Chmod(partial, 0o600); err != nil {
		return err
	}
	return os.Rename(partial, path)
}
