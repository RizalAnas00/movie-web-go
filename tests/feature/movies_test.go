package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheMovieListShowsMovies(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Movie, func(m *models.Movie) { m.Title = "Inception" })

	client.Get("/movies").
		AssertOK().
		AssertInertia("movie/Index").
		AssertProp("movies.data.0.title", "Inception")
}
