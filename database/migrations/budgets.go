package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

func addBudgets(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE budgets (
		  id INTEGER PRIMARY KEY,
		  user_id INTEGER NOT NULL REFERENCES users(id),
		  name TEXT NOT NULL,
		  created_at TEXT NOT NULL
		)`,
		`CREATE INDEX idx_budgets_user ON budgets(user_id)`,
		`INSERT INTO budgets (user_id, name, created_at)
		 SELECT id, 'My budget', strftime('%Y-%m-%dT%H:%M:%SZ', 'now') FROM users ORDER BY id`,
	}
	tables := []string{"accounts", "category_groups", "categories", "transactions", "assignments", "drafts", "agent_tokens"}
	for _, table := range tables {
		statements = append(statements,
			`ALTER TABLE `+table+` ADD COLUMN budget_id INTEGER REFERENCES budgets(id)`,
			`UPDATE `+table+` SET budget_id = (SELECT b.id FROM budgets b WHERE b.user_id = `+table+`.user_id)`,
		)
	}
	for _, index := range budgetIndexes {
		statements = append(statements, `DROP INDEX `+index)
	}
	for _, statement := range statements {
		if _, err := db.Unprepared(ctx, statement); err != nil {
			return err
		}
	}
	for _, table := range tables {
		orphans, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM `+table+` WHERE budget_id IS NULL`)
		if err != nil {
			return err
		}
		if orphans > 0 {
			return fmt.Errorf("%d rows of %s belong to no user's budget", orphans, table)
		}
		if table == "agent_tokens" {
			continue
		}
		if _, err := db.Unprepared(ctx, `ALTER TABLE `+table+` DROP COLUMN user_id`); err != nil {
			return err
		}
	}
	for _, statement := range []string{
		`CREATE INDEX idx_txn_budget_account ON transactions(budget_id, account_id)`,
		`CREATE INDEX idx_txn_budget_cat_date ON transactions(budget_id, category_id, date)`,
		`CREATE INDEX idx_assign_budget_cat_month ON assignments(budget_id, category_id, month)`,
		`CREATE INDEX idx_drafts_budget_status ON drafts(budget_id, status)`,
	} {
		if _, err := db.Unprepared(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
