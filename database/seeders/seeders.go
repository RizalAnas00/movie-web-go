package seeders

import (
	"context"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/factory"
)

var All = []laravel.Seeder{
	{Name: "users", Run: users, WithoutEvents: true},
	{Name: "catalog", Run: catalog, WithoutEvents: true},
	{Name: "activity", Run: activity, WithoutEvents: true},
	{Name: "discussions", Run: discussions, WithoutEvents: true},
	{Name: "likes", Run: likes, WithoutEvents: true},
	{Name: "counters", Run: counters},
}

const (
	userCount      = 20_000
	movieCount     = 20_000
	peopleCount    = 30_000
	reviewCount    = 300_000
	favoriteCount  = 300_000
	watchlistCount = 200_000
	threadCount    = 20_000
	commentCount   = 300_000
	replyCount     = 150_000
	likeCount      = 600_000
)

const chunkSize = 5_000

func insertInChunks[M any](ctx context.Context, f *factory.Factory[M], total int, sequence func(fake *factory.Faker, m *M, i int)) error {
	for start := 0; start < total; start += chunkSize {
		chunk := f.Sequence(func(fake *factory.Faker, m *M, i int) {
			sequence(fake, m, start+i)
		})
		if err := chunk.InsertMany(ctx, min(chunkSize, total-start)); err != nil {
			return err
		}
	}

	return nil
}

func insertRows[T any](ctx context.Context, table string, rows []T, columns ...string) error {
	query := "insert into " + table + " (" + strings.Join(columns, ", ") + ") values ?"
	for chunk := range slices.Chunk(rows, 60_000/len(columns)) {
		if _, err := db.Exec(ctx, query, db.Rows(chunk, columns...)); err != nil {
			return err
		}
	}

	return nil
}

func ids(ctx context.Context, table string) ([]int64, error) {
	return db.Select[int64](ctx, "select id from "+table+" order by id")
}

func skewed[T any](r *rand.Rand, items []T) T {
	return items[int(math.Pow(r.Float64(), 2.5)*float64(len(items)))]
}

type pair struct {
	a, b int64
}

func uniquePairs(r *rand.Rand, n int, as, bs []int64) []pair {
	seen := make(map[pair]struct{}, n)
	pairs := make([]pair, 0, n)
	for len(pairs) < n {
		p := pair{as[r.IntN(len(as))], skewed(r, bs)}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		pairs = append(pairs, p)
	}

	return pairs
}

func newRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(42, seed))
}
