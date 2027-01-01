package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addLabsRebalance(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `ALTER TABLE users ADD COLUMN labs_rebalance INTEGER NOT NULL DEFAULT 0`)
	return err
}
