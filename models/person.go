package models

import (
	"time"

	"go.laravel.com/date"
)

type Person struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Slug         string     `json:"slug"`
	Biography    *string    `json:"biography"`
	BirthDate    *date.Date `json:"birth_date"`
	DeathDate    *date.Date `json:"death_date"`
	PlaceOfBirth *string    `json:"place_of_birth"`
	ProfilePath  *string    `json:"profile_path"`
	Popularity   float64    `json:"popularity" db:",default"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Credits []MovieCredit `json:"credits,omitzero" model:"has_many"`
}

func (Person) TableName() string {
	return "people"
}

type Department string

const (
	Cast          Department = "cast"
	Directing     Department = "directing"
	Writing       Department = "writing"
	Production    Department = "production"
	Camera        Department = "camera"
	Editing       Department = "editing"
	Sound         Department = "sound"
	Art           Department = "art"
	VisualEffects Department = "visual_effects"
)

type MovieCredit struct {
	ID            int64      `json:"id"`
	MovieID       int64      `json:"movie_id"`
	PersonID      int64      `json:"person_id"`
	Department    Department `json:"department"`
	CharacterName *string    `json:"character_name"`
	Job           *string    `json:"job"`
	BillingOrder  int16      `json:"billing_order" db:",default"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Movie  *Movie  `json:"movie,omitzero" model:"belongs_to"`
	Person *Person `json:"person,omitzero" model:"belongs_to"`
}
