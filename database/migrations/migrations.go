package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_06_023212_add_profile_fields_to_users_table", Run: addProfileFieldsToUsersTable},
	{Name: "2026_12_06_023231_create_genres_table", Run: createGenresTable},
	{Name: "2026_12_06_023251_create_movies_table", Run: createMoviesTable},
	{Name: "2026_12_06_023317_create_genre_movie_table", Run: createGenreMovieTable},
	{Name: "2026_12_06_023345_create_people_table", Run: createPeopleTable},
	{Name: "2026_12_06_023420_create_movie_credits_table", Run: createMovieCreditsTable},
	{Name: "2026_12_06_023432_create_movie_images_table", Run: createMovieImagesTable},
	{Name: "2026_12_06_023449_create_reviews_table", Run: createReviewsTable},
	{Name: "2026_12_06_023502_create_favorites_table", Run: createFavoritesTable},
	{Name: "2026_12_06_023520_create_watchlist_items_table", Run: createWatchlistItemsTable},
	{Name: "2026_12_06_023539_create_threads_table", Run: createThreadsTable},
	{Name: "2026_12_06_023555_create_comments_table", Run: createCommentsTable},
	{Name: "2026_12_06_023607_create_likes_table", Run: createLikesTable},
	{Name: "2026_12_06_034005_create_movie_thread_table", Run: createMovieThreadTable},
}
