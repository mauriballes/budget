package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addCategoryDueDays(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `ALTER TABLE categories ADD COLUMN due_day INTEGER NOT NULL DEFAULT 0`)
	return err
}
