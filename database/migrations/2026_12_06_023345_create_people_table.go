package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPeopleTable(ctx context.Context) error {
	return schema.Create(ctx, "people", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Text("biography").Nullable()
		table.Date("birth_date").Nullable()
		table.Date("death_date").Nullable()
		table.String("place_of_birth").Nullable()
		table.String("profile_path").Nullable()
		table.Double("popularity").Default(0)
		table.Timestamps()

		table.Index("name")
		table.Index("popularity")
	})
}
