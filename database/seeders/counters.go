package seeders

import (
	"context"

	"go.laravel.com/db"
)

func counters(ctx context.Context) error {
	statements := []string{
		`update movies m set ratings_count = s.c, rating_average = s.a
		from (select movie_id, count(*) c, round(avg(rating), 1) a from reviews where deleted_at is null group by movie_id) s
		where s.movie_id = m.id`,
		`update movies m set favorites_count = s.c
		from (select movie_id, count(*) c from favorites group by movie_id) s
		where s.movie_id = m.id`,
		`update movies m set threads_count = s.c
		from (select movie_id, count(*) c from movie_thread group by movie_id) s
		where s.movie_id = m.id`,
		`update movies set popularity = round((ratings_count + favorites_count * 2 + threads_count * 5) / 10.0, 3)`,
		`update reviews r set likes_count = s.c
		from (select likeable_id, count(*) c from likes where likeable_type = 'review' group by likeable_id) s
		where s.likeable_id = r.id`,
		`update threads t set likes_count = s.c
		from (select likeable_id, count(*) c from likes where likeable_type = 'thread' group by likeable_id) s
		where s.likeable_id = t.id`,
		`update comments c set likes_count = s.c
		from (select likeable_id, count(*) c from likes where likeable_type = 'comment' group by likeable_id) s
		where s.likeable_id = c.id`,
		`update threads t set comments_count = s.c, last_activity_at = s.last
		from (select thread_id, count(*) c, max(created_at) last from comments where deleted_at is null group by thread_id) s
		where s.thread_id = t.id`,
		`update comments c set replies_count = s.c
		from (select parent_id, count(*) c from comments where parent_id is not null and deleted_at is null group by parent_id) s
		where s.parent_id = c.id`,
		`analyze`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
