package seeders

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

const year = 365 * 24 * time.Hour

func users(ctx context.Context) error {
	fake := factory.FakerOf(ctx)

	_, _, err := model.FirstOrCreate[models.User](ctx,
		db.Values{"email": "test@example.com"},
		db.Values{"name": "Test User", "password": fake.Password(), "email_verified_at": fake.Now()},
	)
	if err != nil {
		return err
	}

	return insertInChunks(ctx, factories.User, userCount, func(fake *factory.Faker, user *models.User, _ int) {
		user.CreatedAt = fake.Past(3 * year)
		user.UpdatedAt = user.CreatedAt
	})
}
