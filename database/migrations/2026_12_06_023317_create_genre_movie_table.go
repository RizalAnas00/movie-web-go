package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGenreMovieTable(ctx context.Context) error {
	return schema.Create(ctx, "genre_movie", func(table *schema.Blueprint) {
		table.ForeignID("genre_id").Constrained().CascadeOnDelete()
		table.ForeignID("movie_id").Constrained().CascadeOnDelete()

		table.Primary("genre_id", "movie_id")
		table.Index("movie_id")
	})
}
