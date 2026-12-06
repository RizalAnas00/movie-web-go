package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGenresTable(ctx context.Context) error {
	return schema.Create(ctx, "genres", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(100)
		table.String("slug").Length(100).Unique()
		table.Timestamps()
	})
}
