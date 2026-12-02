package migrations

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
)

var budgetTables = map[string][]string{
	"users":           {"id", "email", "password_hash", "status", "is_admin", "created_at"},
	"sessions":        {"id", "user_id", "expires_at"},
	"agent_tokens":    {"id", "user_id", "name", "token_hash", "prefix", "created_at"},
	"accounts":        {"id", "user_id", "name", "type", "currency", "created_at", "closed"},
	"category_groups": {"id", "user_id", "name", "sort"},
	"categories":      {"id", "user_id", "group_id", "name", "currency", "sort", "hidden"},
	"transactions":    {"id", "user_id", "account_id", "category_id", "amount", "currency", "date", "payee", "memo", "kind", "transfer_id", "draft_id", "created_at"},
	"assignments":     {"id", "user_id", "category_id", "month", "amount", "created_at"},
	"drafts":          {"id", "user_id", "raw_text", "amount", "currency", "account_id", "suggested_category_id", "parse_error", "status", "created_at"},
}

var budgetIndexes = []string{"idx_txn_user_account", "idx_txn_user_cat_date", "idx_assign_user_cat_month", "idx_drafts_user_status"}

func adoptBudgetSchema(ctx context.Context) error {
	tables, err := db.Select[string](ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT IN ('migrations', 'sqlite_sequence')`)
	if err != nil {
		return err
	}
	switch {
	case len(tables) == 0:
		return createBudgetSchema(ctx)
	case slices.Contains(tables, "schema_migrations"):
		return verifyBudgetSchema(ctx)
	default:
		return fmt.Errorf("database has tables %v but no budget schema_migrations; refusing to adopt it", tables)
	}
}

func createBudgetSchema(ctx context.Context) error {
	if _, err := db.Unprepared(ctx, `CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY)`); err != nil {
		return err
	}
	for i, sql := range []string{budgetSchemaV1, budgetSchemaV2} {
		if _, err := db.Unprepared(ctx, sql); err != nil {
			return fmt.Errorf("budget schema v%d: %w", i+1, err)
		}
		if _, err := db.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES (?)`, i+1); err != nil {
			return err
		}
	}
	return nil
}

func verifyBudgetSchema(ctx context.Context) error {
	versions, err := db.Select[int](ctx, `SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		return err
	}
	if !slices.Equal(versions, []int{1, 2}) {
		return fmt.Errorf("budget schema_migrations has versions %v, want [1 2]", versions)
	}
	for table, want := range budgetTables {
		have, err := db.Select[string](ctx, `SELECT name FROM pragma_table_info(?)`, table)
		if err != nil {
			return err
		}
		for _, column := range want {
			if !slices.Contains(have, column) {
				return fmt.Errorf("budget table %s is missing column %s", table, column)
			}
		}
	}
	indexes, err := db.Select[string](ctx, `SELECT name FROM sqlite_master WHERE type = 'index'`)
	if err != nil {
		return err
	}
	for _, index := range budgetIndexes {
		if !slices.Contains(indexes, index) {
			return fmt.Errorf("budget index %s is missing", index)
		}
	}
	return nil
}

const budgetSchemaV1 = `
CREATE TABLE users (
  id INTEGER PRIMARY KEY,
  email TEXT NOT NULL COLLATE NOCASE UNIQUE,
  password_hash TEXT NOT NULL,
  status TEXT NOT NULL,
  is_admin INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL
);
CREATE TABLE sessions (
  id TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id),
  expires_at TEXT NOT NULL
);
CREATE TABLE agent_tokens (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id),
  name TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  prefix TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE accounts (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id),
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  currency TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE category_groups (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id),
  name TEXT NOT NULL,
  sort INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE categories (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id),
  group_id INTEGER NOT NULL REFERENCES category_groups(id),
  name TEXT NOT NULL,
  currency TEXT NOT NULL,
  sort INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE transactions (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id),
  account_id INTEGER NOT NULL REFERENCES accounts(id),
  category_id INTEGER REFERENCES categories(id),
  amount INTEGER NOT NULL,
  currency TEXT NOT NULL,
  date TEXT NOT NULL,
  payee TEXT NOT NULL DEFAULT '',
  memo TEXT NOT NULL DEFAULT '',
  kind TEXT NOT NULL,
  transfer_id INTEGER,
  draft_id INTEGER,
  created_at TEXT NOT NULL
);
CREATE TABLE assignments (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id),
  category_id INTEGER NOT NULL REFERENCES categories(id),
  month TEXT NOT NULL,
  amount INTEGER NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE drafts (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id),
  raw_text TEXT NOT NULL,
  amount INTEGER,
  currency TEXT,
  account_id INTEGER REFERENCES accounts(id),
  suggested_category_id INTEGER REFERENCES categories(id),
  parse_error TEXT,
  status TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX idx_txn_user_account ON transactions(user_id, account_id);
CREATE INDEX idx_txn_user_cat_date ON transactions(user_id, category_id, date);
CREATE INDEX idx_assign_user_cat_month ON assignments(user_id, category_id, month);
CREATE INDEX idx_drafts_user_status ON drafts(user_id, status);
`

const budgetSchemaV2 = `
ALTER TABLE categories ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0;
ALTER TABLE accounts ADD COLUMN closed INTEGER NOT NULL DEFAULT 0;
`
