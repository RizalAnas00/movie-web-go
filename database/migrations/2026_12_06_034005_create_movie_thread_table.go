package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMovieThreadTable(ctx context.Context) error {
	return schema.Create(ctx, "movie_thread", func(table *schema.Blueprint) {
		table.ForeignID("movie_id").Constrained().CascadeOnDelete()
		table.ForeignID("thread_id").Constrained().CascadeOnDelete()

		table.Primary("movie_id", "thread_id")
		table.Index("thread_id")
	})
}
