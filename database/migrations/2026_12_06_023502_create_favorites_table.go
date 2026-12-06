package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFavoritesTable(ctx context.Context) error {
	return schema.Create(ctx, "favorites", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("movie_id").Constrained().CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Primary("user_id", "movie_id")
		table.Index("user_id", "created_at")
		table.Index("movie_id", "created_at")
	})
}
