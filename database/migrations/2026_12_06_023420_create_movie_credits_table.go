package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMovieCreditsTable(ctx context.Context) error {
	return schema.Create(ctx, "movie_credits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("movie_id").Constrained().CascadeOnDelete()
		table.ForeignID("person_id").References("people").CascadeOnDelete()
		table.Enum("department", "cast", "directing", "writing", "production", "camera", "editing", "sound", "art", "visual_effects")
		table.String("character_name").Nullable()
		table.String("job").Length(100).Nullable()
		table.SmallInteger("billing_order").Default(0)
		table.Timestamps()

		table.Index("movie_id", "department", "billing_order")
		table.Index("person_id", "department")
	})
}
