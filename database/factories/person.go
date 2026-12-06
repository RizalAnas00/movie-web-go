package factories

import (
	"fmt"

	"go.laravel.com/factory"
	"go.laravel.com/str"

	"app/models"
)

var Person = factory.New(func(fake *factory.Faker) models.Person {
	person := models.Person{
		Name:         fake.Name(),
		BirthDate:    new(fake.PastDate(90 * year)),
		PlaceOfBirth: new(fake.City() + ", " + fake.Country()),
		ProfilePath:  new("people/" + fake.Alphanumeric(24) + ".jpg"),
		Popularity:   fake.Float(0, 100),
	}
	person.Slug = str.Slug(person.Name)
	if fake.Boolean(60) {
		person.Biography = new(fake.Paragraphs(2))
	}

	return person
})

func NumberedPerson(_ *factory.Faker, person *models.Person, i int) {
	person.Slug = fmt.Sprintf("%s-%d", person.Slug, i+1)
}

var MovieCredit = factory.New(func(fake *factory.Faker) models.MovieCredit {
	return models.MovieCredit{
		Department:    models.Cast,
		CharacterName: new(fake.FirstName()),
	}
}).For("movie", Movie).For("person", Person)
