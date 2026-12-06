package factories

import (
	"fmt"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/str"

	"app/models"
)

const year = 365 * 24 * time.Hour

var Movie = factory.New(func(fake *factory.Faker) models.Movie {
	title := str.Title(fake.Words(fake.Number(1, 4)))
	created := fake.Past(3 * year)

	return models.Movie{
		Title:            title,
		Slug:             fake.Unique().Slug(),
		Tagline:          new(fake.Sentence()),
		Overview:         new(fake.Paragraph()),
		ReleaseDate:      new(fake.PastDate(60 * year)),
		RuntimeMinutes:   new(int16(fake.Number(75, 190))),
		OriginalLanguage: new(fake.Pick("en", "en", "en", "en", "fr", "es", "ja", "ko", "de", "hi", "id")),
		Certification:    new(fake.Pick("G", "PG", "PG-13", "R", "NC-17")),
		Budget:           new(int64(fake.Number(1, 300)) * 1_000_000),
		Revenue:          new(int64(fake.Number(0, 1_500)) * 1_000_000),
		Status:           fake.Pick(models.Released, models.Released, models.Released, models.Released, models.PostProduction, models.InProduction, models.Planned),
		CreatedAt:        created,
		UpdatedAt:        created,
	}
})

func Numbered(_ *factory.Faker, movie *models.Movie, i int) {
	movie.Slug = fmt.Sprintf("%s-%d", str.Slug(movie.Title), i+1)
	movie.ImdbID = new(fmt.Sprintf("tt%07d", i+1))
}

var MovieImage = factory.New(func(fake *factory.Faker) models.MovieImage {
	return models.MovieImage{
		Type:      models.Poster,
		Path:      "movies/" + fake.Alphanumeric(24) + ".jpg",
		Width:     new(int32(2000)),
		Height:    new(int32(3000)),
		SizeBytes: new(int64(fake.Number(150_000, 2_500_000))),
		MimeType:  new("image/jpeg"),
	}
}).For("movie", Movie)
