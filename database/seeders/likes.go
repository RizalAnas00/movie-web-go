package seeders

import (
	"context"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
)

func likes(ctx context.Context) error {
	r := newRand(4)

	userIDs, err := ids(ctx, "users")
	if err != nil {
		return err
	}

	shares := []struct {
		kind    models.LikeableType
		table   string
		percent int
	}{
		{models.LikeableReview, "reviews", 40},
		{models.LikeableThread, "threads", 10},
		{models.LikeableComment, "comments", 50},
	}

	for _, share := range shares {
		targetIDs, err := ids(ctx, share.table)
		if err != nil {
			return err
		}

		pairs := uniquePairs(r, likeCount*share.percent/100, userIDs, targetIDs)
		err = insertInChunks(ctx, factories.Like, len(pairs), func(_ *factory.Faker, like *models.Like, i int) {
			like.UserID = pairs[i].a
			like.LikeableType = share.kind
			like.LikeableID = pairs[i].b
		})
		if err != nil {
			return err
		}
	}

	return nil
}
