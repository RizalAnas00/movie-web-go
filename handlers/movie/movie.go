package movie

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	movies, err := model.Query[models.Movie]().
		With("genres").
		OrderBy("id").
		SimplePaginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("movie/Index", inertia.Props{
		"movies": movies,
	})
}
