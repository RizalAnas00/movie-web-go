package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommentsTable(ctx context.Context) error {
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("thread_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").Nullable().References("comments").CascadeOnDelete()
		table.Text("body")
		table.Integer("likes_count").Default(0)
		table.Integer("replies_count").Default(0)
		table.Timestamp("edited_at").Nullable()
		table.Timestamps()
		table.SoftDeletes()

		table.Index("thread_id", "created_at")
		table.Index("parent_id", "created_at")
		table.Index("user_id", "created_at")
	})
}
