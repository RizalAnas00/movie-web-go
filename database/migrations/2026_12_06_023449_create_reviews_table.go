package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReviewsTable(ctx context.Context) error {
	return schema.Create(ctx, "reviews", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("movie_id").Constrained().CascadeOnDelete()
		table.SmallInteger("rating")
		table.String("title").Nullable()
		table.Text("body").Nullable()
		table.Boolean("contains_spoilers").Default(false)
		table.Integer("likes_count").Default(0)
		table.Timestamps()
		table.SoftDeletes()

		table.Unique("user_id", "movie_id")
		table.Index("movie_id", "created_at")
		table.Index("movie_id", "likes_count")

		table.Check("reviews_rating_check", "rating between 1 and 10")
	})
}
