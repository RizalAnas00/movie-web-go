package seeders

import (
	"context"
	"time"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
)

func activity(ctx context.Context) error {
	r := newRand(2)
	fake := factory.FakerOf(ctx)

	userIDs, err := ids(ctx, "users")
	if err != nil {
		return err
	}
	movieIDs, err := ids(ctx, "movies")
	if err != nil {
		return err
	}

	reviews := uniquePairs(r, reviewCount, userIDs, movieIDs)
	err = insertInChunks(ctx, factories.Review, len(reviews), func(fake *factory.Faker, review *models.Review, i int) {
		review.UserID = reviews[i].a
		review.MovieID = reviews[i].b
		if fake.Boolean(2) {
			review.DeletedAt = new(fake.Between(review.CreatedAt, fake.Now()))
		}
	})
	if err != nil {
		return err
	}

	type favorite struct {
		UserID    int64
		MovieID   int64
		CreatedAt time.Time
	}
	var favorites []favorite
	for _, p := range uniquePairs(r, favoriteCount, userIDs, movieIDs) {
		favorites = append(favorites, favorite{p.a, p.b, fake.Past(2 * year)})
	}
	if err := insertRows(ctx, "favorites", favorites, "user_id", "movie_id", "created_at"); err != nil {
		return err
	}

	type watchlistItem struct {
		UserID    int64
		MovieID   int64
		Note      *string
		WatchedAt *time.Time
		CreatedAt time.Time
	}
	var items []watchlistItem
	for _, p := range uniquePairs(r, watchlistCount, userIDs, movieIDs) {
		item := watchlistItem{UserID: p.a, MovieID: p.b, CreatedAt: fake.Past(year)}
		if fake.Boolean(10) {
			item.Note = new(fake.Sentence())
		}
		if fake.Boolean(40) {
			item.WatchedAt = new(fake.Between(item.CreatedAt, fake.Now()))
		}
		items = append(items, item)
	}

	return insertRows(ctx, "watchlist_items", items, "user_id", "movie_id", "note", "watched_at", "created_at")
}
