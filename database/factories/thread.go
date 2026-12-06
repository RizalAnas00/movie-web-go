package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/str"

	"app/models"
)

var Thread = factory.New(func(fake *factory.Faker) models.Thread {
	title := fake.Sentence()
	created := fake.Past(2 * year)

	return models.Thread{
		Title:            title,
		Slug:             str.Slug(title),
		Body:             fake.Paragraphs(fake.Number(1, 4)),
		IsPinned:         fake.Boolean(1),
		IsLocked:         fake.Boolean(2),
		ContainsSpoilers: fake.Boolean(15),
		ViewsCount:       int64(fake.Number(0, 50_000)),
		CreatedAt:        created,
		UpdatedAt:        created,
		LastActivityAt:   new(created),
	}
}).For("user", User)

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{
		Body: fake.Paragraph(),
	}
}).For("thread", Thread).For("user", User)

var Like = factory.New(func(fake *factory.Faker) models.Like {
	return models.Like{
		CreatedAt: fake.Past(year),
	}
}).For("user", User)
