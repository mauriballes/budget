package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addYearPlans(ctx context.Context) error {
	for _, statement := range []string{
		`ALTER TABLE users ADD COLUMN labs_year_plan INTEGER NOT NULL DEFAULT 0`,
		`CREATE TABLE year_plans (
		  id INTEGER PRIMARY KEY AUTOINCREMENT,
		  budget_id INTEGER NOT NULL REFERENCES budgets(id),
		  currency TEXT NOT NULL,
		  start_month TEXT NOT NULL,
		  starting_money INTEGER NOT NULL,
		  monthly_income INTEGER NOT NULL,
		  created_at TEXT NOT NULL,
		  UNIQUE (budget_id, currency)
		)`,
		`CREATE TABLE year_plan_incomes (
		  budget_id INTEGER NOT NULL REFERENCES budgets(id),
		  year_plan_id INTEGER NOT NULL REFERENCES year_plans(id),
		  month TEXT NOT NULL,
		  amount INTEGER NOT NULL,
		  PRIMARY KEY (year_plan_id, month)
		)`,
		`CREATE TABLE year_plan_items (
		  id INTEGER PRIMARY KEY AUTOINCREMENT,
		  budget_id INTEGER NOT NULL REFERENCES budgets(id),
		  year_plan_id INTEGER NOT NULL REFERENCES year_plans(id),
		  category_id INTEGER REFERENCES categories(id),
		  name TEXT NOT NULL DEFAULT '',
		  kind TEXT NOT NULL,
		  amount INTEGER NOT NULL,
		  start_month TEXT NOT NULL DEFAULT '',
		  end_month TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX idx_year_plan_items_plan ON year_plan_items(year_plan_id)`,
	} {
		if _, err := db.Unprepared(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
