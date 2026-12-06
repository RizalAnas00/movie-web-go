package models

import "time"

type Review struct {
	ID               int64      `json:"id"`
	UserID           int64      `json:"user_id"`
	MovieID          int64      `json:"movie_id"`
	Rating           int16      `json:"rating"`
	Title            *string    `json:"title"`
	Body             *string    `json:"body"`
	ContainsSpoilers bool       `json:"contains_spoilers" db:",default"`
	LikesCount       int32      `json:"likes_count" db:",default"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at"`

	User  *User  `json:"user,omitzero" model:"belongs_to"`
	Movie *Movie `json:"movie,omitzero" model:"belongs_to"`
}
