package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMoviesTable(ctx context.Context) error {
	return schema.Create(ctx, "movies", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("original_title").Nullable()
		table.String("slug").Unique()
		table.String("tagline").Nullable()
		table.Text("overview").Nullable()
		table.Date("release_date").Nullable()
		table.SmallInteger("runtime_minutes").Nullable()
		table.Enum("status", "rumored", "planned", "in_production", "post_production", "released", "canceled").Default("released")
		table.String("original_language").Length(10).Nullable()
		table.String("certification").Length(10).Nullable()
		table.BigInteger("budget").Nullable()
		table.BigInteger("revenue").Nullable()
		table.String("imdb_id").Length(20).Nullable().Unique()
		table.Boolean("is_adult").Default(false)

		table.Double("popularity").Default(0)
		table.Decimal("rating_average", 3, 1).Default(0)
		table.Integer("ratings_count").Default(0)
		table.Integer("favorites_count").Default(0)
		table.Integer("threads_count").Default(0)

		table.Timestamps()
		table.SoftDeletes()

		table.Index("release_date")
		table.Index("popularity")
		table.Index("rating_average", "ratings_count")
		table.FullText("title", "overview")

		table.Check("movies_rating_average_check", "rating_average >= 0 and rating_average <= 10")
	})
}
