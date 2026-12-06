package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMovieImagesTable(ctx context.Context) error {
	return schema.Create(ctx, "movie_images", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("movie_id").Constrained().CascadeOnDelete()
		table.ForeignID("uploaded_by").Nullable().References("users").NullOnDelete()
		table.Enum("type", "poster", "backdrop", "still", "logo")
		table.String("disk").Length(30).Default("public")
		table.String("path")
		table.Integer("width").Nullable()
		table.Integer("height").Nullable()
		table.BigInteger("size_bytes").Nullable()
		table.String("mime_type").Length(50).Nullable()
		table.Boolean("is_primary").Default(false)
		table.SmallInteger("sort_order").Default(0)
		table.Timestamps()

		table.Index("movie_id", "type", "is_primary")
		table.Index("uploaded_by")
	})
}
