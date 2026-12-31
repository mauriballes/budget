package migrations_test

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	_ "modernc.org/sqlite"

	"app/bootstrap"
	legacydb "app/internal/db"
)

func migrate(t *testing.T, dir string) error {
	t.Helper()
	options := bootstrap.Options()
	options.Services = nil
	options.Env = config.NewEnv(map[string]string{
		"APP_KEY":   "base64:Cu95C7t/sCN3hAxsvkUbzRLHKdvZ0FSI/t8W8GpnMFo=",
		"DATA_DIR":  dir,
		"LOG_LEVEL": "error",
	})
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	var out bytes.Buffer
	return app.Call(context.Background(), console.New(nil, &out, &out), "migrate", "--force")
}

func open(t *testing.T, dir string) *sql.DB {
	t.Helper()
	conn, err := sql.Open("sqlite", filepath.Join(dir, "budget.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func count(t *testing.T, conn *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := conn.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func TestAFreshDatabaseGetsTheBudgetSchemaAndLegacyHistory(t *testing.T) {
	dir := t.TempDir()
	if err := migrate(t, dir); err != nil {
		t.Fatal(err)
	}
	conn := open(t, dir)
	if n := count(t, conn, `SELECT COUNT(*) FROM schema_migrations WHERE version IN (1, 2)`); n != 2 {
		t.Fatalf("schema_migrations rows = %d, want 2", n)
	}
	if n := count(t, conn, `SELECT COUNT(*) FROM pragma_table_info('categories') WHERE name = 'hidden'`); n != 1 {
		t.Fatal("categories.hidden missing")
	}
	reopened, err := legacydb.Open(dir)
	if err != nil {
		t.Fatalf("the old binary cannot open a database Laravel created: %v", err)
	}
	reopened.Close()
}

func TestALegacyDatabaseIsAdoptedWithItsRowsUntouched(t *testing.T) {
	dir := t.TempDir()
	legacy, err := legacydb.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`INSERT INTO users (email, password_hash, status, is_admin, created_at) VALUES ('a@x.test', 'h', 'active', 1, '2026-11-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`INSERT INTO accounts (user_id, name, type, currency, created_at) VALUES (1, 'Wallet', 'cash', 'BOB', '2026-11-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`INSERT INTO agent_tokens (user_id, name, token_hash, prefix, created_at) VALUES (1, 'puck', 'th', 'bgt_1234567', '2026-11-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()

	if err := migrate(t, dir); err != nil {
		t.Fatal(err)
	}
	if err := migrate(t, dir); err != nil {
		t.Fatalf("rerun: %v", err)
	}
	conn := open(t, dir)
	if n := count(t, conn, `SELECT COUNT(*) FROM users WHERE email = 'a@x.test' AND password_hash = 'h'`); n != 1 {
		t.Fatal("legacy user changed")
	}
	if n := count(t, conn, `SELECT COUNT(*) FROM accounts`); n != 1 {
		t.Fatal("legacy account changed")
	}
	if n := count(t, conn, `SELECT COUNT(*) FROM agent_tokens WHERE token_hash = 'th' AND permission = 'notes'`); n != 1 {
		t.Fatal("a token from before permissions is not limited to notes")
	}
	if n := count(t, conn, `SELECT COUNT(*) FROM migrations WHERE migration = '2026_12_02_000000_adopt_budget_schema'`); n != 1 {
		t.Fatal("adoption not recorded exactly once")
	}
}

func TestPartialOrUnknownDatabasesAreRefused(t *testing.T) {
	cases := map[string]string{
		"legacy v1 only":                      `CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY); INSERT INTO schema_migrations VALUES (1); CREATE TABLE users (id INTEGER PRIMARY KEY);`,
		"v1 and v2 recorded, columns missing": `CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY); INSERT INTO schema_migrations VALUES (1), (2); CREATE TABLE users (id INTEGER PRIMARY KEY);`,
		"someone else's tables":               `CREATE TABLE posts (id INTEGER PRIMARY KEY);`,
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			conn := open(t, dir)
			if _, err := conn.Exec(setup); err != nil {
				t.Fatal(err)
			}
			if err := migrate(t, dir); err == nil {
				t.Fatal("migrate succeeded, want refusal")
			}
			if n := count(t, conn, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'migrations'`); n == 1 {
				if n := count(t, conn, `SELECT COUNT(*) FROM migrations`); n != 0 {
					t.Fatalf("refused adoption still recorded %d migrations", n)
				}
			}
		})
	}
}

func TestExistingRowsMoveIntoTheirOwnersFirstBudget(t *testing.T) {
	dir := t.TempDir()
	legacy, err := legacydb.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`INSERT INTO users (id, email, password_hash, status, created_at) VALUES (3, 'a@x.test', 'h', 'active', 't'), (8, 'b@x.test', 'h', 'pending', 't')`,
		`INSERT INTO accounts (id, user_id, name, type, currency, created_at) VALUES (1, 8, 'B', 'cash', 'BOB', 't'), (2, 3, 'A', 'cash', 'BOB', 't')`,
		`INSERT INTO category_groups (id, user_id, name) VALUES (1, 8, 'B'), (2, 3, 'A')`,
		`INSERT INTO categories (id, user_id, group_id, name, currency) VALUES (1, 8, 1, 'B', 'BOB'), (2, 3, 2, 'A', 'BOB')`,
		`INSERT INTO transactions (id, user_id, account_id, category_id, amount, currency, date, kind, created_at) VALUES (1, 8, 1, 1, -5, 'BOB', '2026-11-01', 'outflow', 't'), (2, 3, 2, 2, -7, 'BOB', '2026-11-01', 'outflow', 't')`,
		`INSERT INTO assignments (id, user_id, category_id, month, amount, created_at) VALUES (1, 8, 1, '2026-11', 5, 't'), (2, 3, 2, '2026-11', 7, 't')`,
		`INSERT INTO drafts (id, user_id, raw_text, status, created_at) VALUES (1, 8, 'B', 'pending', 't'), (2, 3, 'A', 'pending', 't')`,
		`INSERT INTO agent_tokens (id, user_id, name, token_hash, prefix, created_at) VALUES (1, 8, 'B', 'hb', 'p', 't'), (2, 3, 'A', 'ha', 'p', 't')`,
	} {
		if _, err := legacy.Exec(sql); err != nil {
			t.Fatal(err)
		}
	}
	legacy.Close()
	if err := migrate(t, dir); err != nil {
		t.Fatal(err)
	}
	conn := open(t, dir)
	if n := count(t, conn, `SELECT COUNT(*) FROM budgets`); n != 2 {
		t.Fatalf("budgets = %d, want one per user", n)
	}
	for _, table := range []string{"accounts", "category_groups", "categories", "transactions", "assignments", "drafts", "agent_tokens"} {
		for id, owner := range map[int]int{1: 8, 2: 3} {
			if n := count(t, conn, `SELECT b.user_id FROM `+table+` x JOIN budgets b ON b.id = x.budget_id WHERE x.id = ?`, id); n != owner {
				t.Errorf("%s row %d belongs to user %d, want %d", table, id, n, owner)
			}
		}
	}
	if n := count(t, conn, `SELECT COUNT(*) FROM pragma_foreign_key_check`); n != 0 {
		t.Fatalf("%d broken references", n)
	}
}
