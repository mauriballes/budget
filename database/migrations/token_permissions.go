package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addTokenPermissions(ctx context.Context) error {
	_, err := db.Unprepared(ctx, `ALTER TABLE agent_tokens ADD COLUMN permission TEXT NOT NULL DEFAULT 'notes'`)
	return err
}
