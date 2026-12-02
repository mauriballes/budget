package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addWebSessions(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.RememberToken()
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "web_sessions", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.BigInteger("user_id").Nullable().Index()
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.LongText("payload")
		table.Timestamp("last_activity").Index()
	})
}
