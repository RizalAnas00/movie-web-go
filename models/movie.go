package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type MovieStatus string

const (
	Rumored        MovieStatus = "rumored"
	Planned        MovieStatus = "planned"
	InProduction   MovieStatus = "in_production"
	PostProduction MovieStatus = "post_production"
	Released       MovieStatus = "released"
	Canceled       MovieStatus = "canceled"
)

type Movie struct {
	ID               int64           `json:"id"`
	Title            string          `json:"title"`
	OriginalTitle    *string         `json:"original_title"`
	Slug             string          `json:"slug"`
	Tagline          *string         `json:"tagline"`
	Overview         *string         `json:"overview"`
	ReleaseDate      *date.Date      `json:"release_date"`
	RuntimeMinutes   *int16          `json:"runtime_minutes"`
	OriginalLanguage *string         `json:"original_language"`
	Certification    *string         `json:"certification"`
	Budget           *int64          `json:"budget"`
	Revenue          *int64          `json:"revenue"`
	ImdbID           *string         `json:"imdb_id"`
	IsAdult          bool            `json:"is_adult" db:",default"`
	Status           MovieStatus     `json:"status" db:",default"`
	Popularity       float64         `json:"popularity" db:",default"`
	RatingAverage    numeric.Decimal `json:"rating_average" db:",default"`
	RatingsCount     int32           `json:"ratings_count" db:",default"`
	FavoritesCount   int32           `json:"favorites_count" db:",default"`
	ThreadsCount     int32           `json:"threads_count" db:",default"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	DeletedAt        *time.Time      `json:"deleted_at"`

	Genres  []Genre       `json:"genres,omitzero" model:"belongs_to_many"`
	Credits []MovieCredit `json:"credits,omitzero" model:"has_many"`
	Images  []MovieImage  `json:"images,omitzero" model:"has_many"`
	Reviews []Review      `json:"reviews,omitzero" model:"has_many"`
	Threads []Thread      `json:"threads,omitzero" model:"belongs_to_many"`
}

type Genre struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Movies []Movie `json:"movies,omitzero" model:"belongs_to_many"`
}

type ImageType string

const (
	Poster   ImageType = "poster"
	Backdrop ImageType = "backdrop"
	Still    ImageType = "still"
	Logo     ImageType = "logo"
)

type MovieImage struct {
	ID         int64     `json:"id"`
	MovieID    int64     `json:"movie_id"`
	UploadedBy *int64    `json:"uploaded_by"`
	Type       ImageType `json:"type"`
	Disk       string    `json:"disk" db:",default"`
	Path       string    `json:"path"`
	Width      *int32    `json:"width"`
	Height     *int32    `json:"height"`
	SizeBytes  *int64    `json:"size_bytes"`
	MimeType   *string   `json:"mime_type"`
	IsPrimary  bool      `json:"is_primary" db:",default"`
	SortOrder  int32     `json:"sort_order" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Movie    *Movie `json:"movie,omitzero" model:"belongs_to"`
	Uploader *User  `json:"uploader,omitzero" model:"belongs_to,foreign_key=uploaded_by"`
}
