package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addBudgetSharing(ctx context.Context) error {
	for _, statement := range []string{
		`CREATE TABLE budget_members (
		  budget_id INTEGER NOT NULL REFERENCES budgets(id),
		  user_id INTEGER NOT NULL REFERENCES users(id),
		  access TEXT NOT NULL,
		  created_at TEXT NOT NULL,
		  PRIMARY KEY (budget_id, user_id)
		)`,
		`CREATE INDEX idx_budget_members_user ON budget_members(user_id)`,
		`CREATE TABLE budget_invitations (
		  id INTEGER PRIMARY KEY,
		  budget_id INTEGER NOT NULL REFERENCES budgets(id),
		  email TEXT NOT NULL COLLATE NOCASE,
		  access TEXT NOT NULL,
		  token_hash TEXT NOT NULL UNIQUE,
		  created_at TEXT NOT NULL,
		  expires_at TEXT NOT NULL,
		  UNIQUE (budget_id, email)
		)`,
	} {
		if _, err := db.Unprepared(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
