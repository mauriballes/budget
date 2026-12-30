package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addCategoryGoals(ctx context.Context) error {
	for _, column := range []string{
		`goal INTEGER NOT NULL DEFAULT 0`,
		`goal_date TEXT NOT NULL DEFAULT ''`,
		`goal_start TEXT NOT NULL DEFAULT ''`,
		`goal_activity_before INTEGER NOT NULL DEFAULT 0`,
		`goal_assigned_before INTEGER NOT NULL DEFAULT 0`,
	} {
		if _, err := db.Unprepared(ctx, `ALTER TABLE categories ADD COLUMN `+column); err != nil {
			return err
		}
	}
	return nil
}
