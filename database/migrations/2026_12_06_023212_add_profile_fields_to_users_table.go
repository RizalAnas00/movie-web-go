package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProfileFieldsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("username").Length(50).Nullable().Unique()
		table.String("avatar_path").Nullable()
		table.Text("bio").Nullable()
		table.Boolean("is_admin").Default(false)
		table.Timestamp("last_seen_at").Nullable()
	})
}
