package seeders

import (
	"context"
	"math/rand/v2"

	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
)

var genreNames = []string{
	"Action", "Adventure", "Animation", "Comedy", "Crime", "Documentary", "Drama",
	"Family", "Fantasy", "History", "Horror", "Music", "Mystery", "Romance",
	"Science Fiction", "Thriller", "TV Movie", "War", "Western",
}

var crewJobs = []struct {
	department models.Department
	job        string
}{
	{models.Writing, "Screenplay"},
	{models.Writing, "Story"},
	{models.Production, "Producer"},
	{models.Production, "Executive Producer"},
	{models.Camera, "Director of Photography"},
	{models.Editing, "Editor"},
	{models.Sound, "Original Music Composer"},
	{models.Art, "Production Design"},
	{models.VisualEffects, "Visual Effects Supervisor"},
}

func catalog(ctx context.Context) error {
	r := newRand(1)

	genres := make([]models.Genre, len(genreNames))
	for i, name := range genreNames {
		genres[i] = models.Genre{Name: name, Slug: str.Slug(name)}
	}
	if err := model.InsertMany(ctx, genres); err != nil {
		return err
	}

	if err := insertInChunks(ctx, factories.Movie, movieCount, factories.Numbered); err != nil {
		return err
	}
	if err := insertInChunks(ctx, factories.Person, peopleCount, factories.NumberedPerson); err != nil {
		return err
	}

	genreIDs, err := ids(ctx, "genres")
	if err != nil {
		return err
	}
	movieIDs, err := ids(ctx, "movies")
	if err != nil {
		return err
	}
	personIDs, err := ids(ctx, "people")
	if err != nil {
		return err
	}
	userIDs, err := ids(ctx, "users")
	if err != nil {
		return err
	}

	if err := seedMovieGenres(ctx, r, genreIDs, movieIDs); err != nil {
		return err
	}
	if err := seedCredits(ctx, r, movieIDs, personIDs); err != nil {
		return err
	}

	return seedImages(ctx, r, movieIDs, userIDs)
}

func seedMovieGenres(ctx context.Context, r *rand.Rand, genreIDs, movieIDs []int64) error {
	type genreMovie struct {
		GenreID int64
		MovieID int64
	}

	var rows []genreMovie
	for _, movieID := range movieIDs {
		for _, i := range r.Perm(len(genreIDs))[:1+r.IntN(3)] {
			rows = append(rows, genreMovie{genreIDs[i], movieID})
		}
	}

	return insertRows(ctx, "genre_movie", rows, "genre_id", "movie_id")
}

func seedCredits(ctx context.Context, r *rand.Rand, movieIDs, personIDs []int64) error {
	var credits []models.MovieCredit
	for _, movieID := range movieIDs {
		credits = append(credits, models.MovieCredit{
			MovieID: movieID, PersonID: skewed(r, personIDs), Department: models.Directing, Job: new("Director"),
		})
		for order := range 4 + r.IntN(9) {
			credits = append(credits, models.MovieCredit{
				MovieID: movieID, PersonID: skewed(r, personIDs), Department: models.Cast, BillingOrder: int16(order),
			})
		}
		for _, i := range r.Perm(len(crewJobs))[:3+r.IntN(4)] {
			credits = append(credits, models.MovieCredit{
				MovieID: movieID, PersonID: skewed(r, personIDs), Department: crewJobs[i].department, Job: new(crewJobs[i].job),
			})
		}
	}

	return insertInChunks(ctx, factories.MovieCredit, len(credits), func(_ *factory.Faker, credit *models.MovieCredit, i int) {
		planned := credits[i]
		credit.MovieID = planned.MovieID
		credit.PersonID = planned.PersonID
		credit.Department = planned.Department
		credit.BillingOrder = planned.BillingOrder
		if planned.Department != models.Cast {
			credit.CharacterName = nil
			credit.Job = planned.Job
		}
	})
}

func seedImages(ctx context.Context, r *rand.Rand, movieIDs, userIDs []int64) error {
	sizes := map[models.ImageType][2]int32{
		models.Poster:   {2000, 3000},
		models.Backdrop: {3840, 2160},
		models.Still:    {1920, 1080},
		models.Logo:     {800, 300},
	}

	var images []models.MovieImage
	for _, movieID := range movieIDs {
		counts := []struct {
			kind  models.ImageType
			count int
		}{
			{models.Poster, 1 + r.IntN(3)},
			{models.Backdrop, 1 + r.IntN(4)},
			{models.Still, r.IntN(4)},
			{models.Logo, r.IntN(2)},
		}
		for _, c := range counts {
			for order := range c.count {
				image := models.MovieImage{
					MovieID:   movieID,
					Type:      c.kind,
					IsPrimary: order == 0 && c.kind != models.Still,
					SortOrder: int32(order),
					Width:     new(sizes[c.kind][0]),
					Height:    new(sizes[c.kind][1]),
				}
				if r.IntN(10) < 3 {
					image.UploadedBy = new(userIDs[r.IntN(len(userIDs))])
				}
				images = append(images, image)
			}
		}
	}

	return insertInChunks(ctx, factories.MovieImage, len(images), func(_ *factory.Faker, image *models.MovieImage, i int) {
		planned := images[i]
		image.MovieID = planned.MovieID
		image.UploadedBy = planned.UploadedBy
		image.Type = planned.Type
		image.IsPrimary = planned.IsPrimary
		image.SortOrder = planned.SortOrder
		image.Width = planned.Width
		image.Height = planned.Height
		if planned.Type == models.Logo {
			image.Path = image.Path[:len(image.Path)-len(".jpg")] + ".png"
			image.MimeType = new("image/png")
		}
	})
}
