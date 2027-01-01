package commands_test

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	_ "modernc.org/sqlite"

	"app/bootstrap"
	"app/commands"
	"app/internal/auth"
	legacydb "app/internal/db"
)

func appOnDisk(t *testing.T, dir string) (*laravel.App, *console.Console) {
	t.Helper()
	options := bootstrap.Options()
	options.Env = config.NewEnv(map[string]string{
		"APP_KEY":   "base64:Cu95C7t/sCN3hAxsvkUbzRLHKdvZ0FSI/t8W8GpnMFo=",
		"DATA_DIR":  dir,
		"LOG_LEVEL": "error",
	})
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	var out bytes.Buffer
	return app, console.New(nil, &out, &out)
}

func countIn(t *testing.T, path, query string) int {
	t.Helper()
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var n int
	if err := conn.QueryRow(query).Scan(&n); err != nil {
		t.Fatalf("%s: %s: %v", path, query, err)
	}
	return n
}

func TestABackupOfARunningAppRestoresEverything(t *testing.T) {
	app, c := appOnDisk(t, t.TempDir())
	ctx := app.Context(context.Background())
	if err := app.Call(ctx, c, "migrate", "--force"); err != nil {
		t.Fatal(err)
	}
	user, err := auth.Register(ctx, "admin@example.com", "password1")
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.SetStatus(ctx, user.ID, "active"); err != nil {
		t.Fatal(err)
	}

	restoredDir := t.TempDir()
	path := filepath.Join(restoredDir, "budget.db")
	if err := app.Call(ctx, c, "backup", path); err != nil {
		t.Fatal(err)
	}
	restored, _ := appOnDisk(t, restoredDir)
	if _, err := auth.Authenticate(restored.Context(context.Background()), "admin@example.com", "password1"); err != nil {
		t.Fatalf("sign in on the restored copy: %v", err)
	}
	if err := app.Call(ctx, c, "backup", path); err == nil {
		t.Fatal("backup replaced an existing file")
	}
}

func TestTheDatabaseIsBackedUpOnlyBeforeAPendingMigration(t *testing.T) {
	dir := t.TempDir()
	legacy, err := legacydb.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`INSERT INTO users (id, email, password_hash, status, created_at) VALUES (7, 'a@x.test', 'h', 'active', 't');
		INSERT INTO accounts (user_id, name, type, currency, created_at) VALUES (7, 'Wallet', 'cash', 'BOB', 't')`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()

	app, c := appOnDisk(t, dir)
	ctx := app.Context(context.Background())
	if last, err := commands.LastBackupBeforeMigrating(ctx); err != nil || last != nil {
		t.Fatalf("last backup before any = %v, %v; want none", last, err)
	}
	for range 2 {
		if err := commands.BackUpBeforeMigrating(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.Call(ctx, c, "migrate", "--force"); err != nil {
		t.Fatal(err)
	}
	if err := commands.BackUpBeforeMigrating(ctx, c); err != nil {
		t.Fatal(err)
	}

	files, err := os.ReadDir(filepath.Join(dir, "backups"))
	if err != nil || len(files) != 1 {
		t.Fatalf("backups = %v, %v; want one", files, err)
	}
	if last, err := commands.LastBackupBeforeMigrating(ctx); err != nil || last == nil || time.Since(*last) > time.Hour {
		t.Fatalf("last backup = %v, %v; want the one just made", last, err)
	}
	if n := countIn(t, filepath.Join(dir, "backups", files[0].Name()), `SELECT COUNT(*) FROM accounts WHERE user_id = 7`); n != 1 {
		t.Fatalf("accounts still owned by user 7 in the backup = %d, want 1", n)
	}
}

func TestANewDatabaseNeedsNoBackup(t *testing.T) {
	dir := t.TempDir()
	app, c := appOnDisk(t, dir)
	if err := commands.BackUpBeforeMigrating(app.Context(context.Background()), c); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "backups")); !os.IsNotExist(err) {
		t.Fatalf("backups directory: %v, want none", err)
	}
}
