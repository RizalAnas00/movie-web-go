package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	Username        *string    `json:"username"`
	AvatarPath      *string    `json:"avatar_path"`
	Bio             *string    `json:"bio"`
	IsAdmin         bool       `json:"is_admin" db:",default"`
	LastSeenAt      *time.Time `json:"last_seen_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Reviews        []Review `json:"reviews,omitzero" model:"has_many"`
	Threads        []Thread `json:"threads,omitzero" model:"has_many"`
	FavoriteMovies []Movie  `json:"favorite_movies,omitzero" model:"belongs_to_many,table=favorites"`
	Watchlist      []Movie  `json:"watchlist,omitzero" model:"belongs_to_many,table=watchlist_items"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
