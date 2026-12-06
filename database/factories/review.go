package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Review = factory.New(func(fake *factory.Faker) models.Review {
	created := fake.Past(2 * year)
	review := models.Review{
		Rating:           int16(fake.Pick(3, 5, 6, 6, 7, 7, 7, 8, 8, 8, 9, 9, 10, 1, 2, 4)),
		ContainsSpoilers: fake.Boolean(10),
		CreatedAt:        created,
		UpdatedAt:        created,
	}
	if fake.Boolean(70) {
		review.Title = new(fake.Sentence())
		review.Body = new(fake.Paragraphs(fake.Number(1, 3)))
	}

	return review
}).For("user", User).For("movie", Movie)
