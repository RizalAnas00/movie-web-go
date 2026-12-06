package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	user := models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Username:        new(fake.Unique().UserName()),
		LastSeenAt:      new(fake.Past(90 * 24 * time.Hour)),
	}
	if fake.Boolean(40) {
		user.Bio = new(fake.Sentence())
	}

	return user
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
