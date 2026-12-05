package users

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type SingleUser struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Show", inertia.Props{
		"user": SingleUser{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
	})
}
