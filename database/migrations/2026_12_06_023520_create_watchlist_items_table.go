package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWatchlistItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "watchlist_items", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("movie_id").Constrained().CascadeOnDelete()
		table.Text("note").Nullable()
		table.Timestamp("watched_at").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Primary("user_id", "movie_id")
		table.Index("user_id", "watched_at")
		table.Index("movie_id")
	})
}
