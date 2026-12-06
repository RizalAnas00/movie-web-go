package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/movie"
	"app/handlers/users"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/say-hi", func(req *web.Request) *web.Response {
		return web.Text("Hi there!")
	})

	route.Get("/movies", movie.Index).Name("movies.index")

	route.Get("/users/{id}", users.Show).Name("users.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
