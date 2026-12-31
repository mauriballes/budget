package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addBudgetTrash(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `ALTER TABLE budgets ADD COLUMN deleted_at TEXT`)
	return err
}
