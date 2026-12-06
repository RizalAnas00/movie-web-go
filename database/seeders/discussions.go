package seeders

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
)

type timedRow struct {
	ID        int64
	ThreadID  int64
	CreatedAt time.Time
}

func discussions(ctx context.Context) error {
	r := newRand(3)

	userIDs, err := ids(ctx, "users")
	if err != nil {
		return err
	}
	movieIDs, err := ids(ctx, "movies")
	if err != nil {
		return err
	}

	err = insertInChunks(ctx, factories.Thread, threadCount, func(_ *factory.Faker, thread *models.Thread, _ int) {
		thread.UserID = userIDs[r.IntN(len(userIDs))]
	})
	if err != nil {
		return err
	}

	threads, err := db.Select[timedRow](ctx, "select id, id as thread_id, created_at from threads order by id")
	if err != nil {
		return err
	}

	type movieThread struct {
		MovieID  int64
		ThreadID int64
	}
	var links []movieThread
	for _, thread := range threads {
		if r.IntN(10) < 2 {
			continue
		}
		linked := map[int64]bool{}
		for range 1 + r.IntN(3) {
			movieID := skewed(r, movieIDs)
			if !linked[movieID] {
				linked[movieID] = true
				links = append(links, movieThread{movieID, thread.ID})
			}
		}
	}
	if err := insertRows(ctx, "movie_thread", links, "movie_id", "thread_id"); err != nil {
		return err
	}

	err = insertInChunks(ctx, factories.Comment, commentCount, func(fake *factory.Faker, comment *models.Comment, _ int) {
		thread := skewed(r, threads)
		comment.ThreadID = thread.ID
		comment.UserID = userIDs[r.IntN(len(userIDs))]
		stampComment(fake, comment, thread.CreatedAt, fake.Now())
	})
	if err != nil {
		return err
	}

	parents, err := db.Select[timedRow](ctx, "select id, thread_id, created_at from comments where parent_id is null order by id")
	if err != nil {
		return err
	}

	return insertInChunks(ctx, factories.Comment, replyCount, func(fake *factory.Faker, comment *models.Comment, _ int) {
		parent := skewed(r, parents)
		comment.ThreadID = parent.ThreadID
		comment.ParentID = new(parent.ID)
		comment.UserID = userIDs[r.IntN(len(userIDs))]
		before := parent.CreatedAt.Add(7 * 24 * time.Hour)
		if now := fake.Now(); before.After(now) {
			before = now
		}
		stampComment(fake, comment, parent.CreatedAt, before)
	})
}

func stampComment(fake *factory.Faker, comment *models.Comment, after, before time.Time) {
	comment.CreatedAt = after
	if before.After(after) {
		comment.CreatedAt = fake.Between(after, before)
	}
	comment.UpdatedAt = comment.CreatedAt
	if fake.Boolean(5) {
		comment.EditedAt = new(comment.CreatedAt.Add(time.Duration(fake.Number(1, 120)) * time.Minute))
	}
	if fake.Boolean(2) {
		comment.DeletedAt = new(comment.CreatedAt.Add(24 * time.Hour))
	}
}
