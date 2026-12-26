package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addCategoryTargets(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `ALTER TABLE categories ADD COLUMN target INTEGER NOT NULL DEFAULT 0`)
	return err
}
