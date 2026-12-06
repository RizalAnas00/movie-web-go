package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createThreadsTable(ctx context.Context) error {
	return schema.Create(ctx, "threads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.String("slug")
		table.Text("body")
		table.Boolean("is_pinned").Default(false)
		table.Boolean("is_locked").Default(false)
		table.Boolean("contains_spoilers").Default(false)
		table.BigInteger("views_count").Default(0)
		table.Integer("comments_count").Default(0)
		table.Integer("likes_count").Default(0)
		table.Timestamp("last_activity_at").Nullable()
		table.Timestamps()
		table.SoftDeletes()

		table.Index("is_pinned", "last_activity_at")
		table.Index("user_id", "created_at")
		table.FullText("title", "body")
	})
}
