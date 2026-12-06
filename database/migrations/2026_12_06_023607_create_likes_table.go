package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLikesTable(ctx context.Context) error {
	return schema.Create(ctx, "likes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Morphs("likeable")
		table.Timestamp("created_at").UseCurrent()

		table.Unique("user_id", "likeable_type", "likeable_id")
	})
}
