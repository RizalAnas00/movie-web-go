package models

import "time"

type Thread struct {
	ID               int64      `json:"id"`
	UserID           int64      `json:"user_id"`
	Title            string     `json:"title"`
	Slug             string     `json:"slug"`
	Body             string     `json:"body"`
	IsPinned         bool       `json:"is_pinned" db:",default"`
	IsLocked         bool       `json:"is_locked" db:",default"`
	ContainsSpoilers bool       `json:"contains_spoilers" db:",default"`
	ViewsCount       int64      `json:"views_count" db:",default"`
	CommentsCount    int32      `json:"comments_count" db:",default"`
	LikesCount       int32      `json:"likes_count" db:",default"`
	LastActivityAt   *time.Time `json:"last_activity_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Movies   []Movie   `json:"movies,omitzero" model:"belongs_to_many"`
	Comments []Comment `json:"comments,omitzero" model:"has_many"`
}

type Comment struct {
	ID           int64      `json:"id"`
	ThreadID     int64      `json:"thread_id"`
	UserID       int64      `json:"user_id"`
	ParentID     *int64     `json:"parent_id"`
	Body         string     `json:"body"`
	LikesCount   int32      `json:"likes_count" db:",default"`
	RepliesCount int32      `json:"replies_count" db:",default"`
	EditedAt     *time.Time `json:"edited_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at"`

	Thread  *Thread   `json:"thread,omitzero" model:"belongs_to"`
	User    *User     `json:"user,omitzero" model:"belongs_to"`
	Parent  *Comment  `json:"parent,omitzero" model:"belongs_to"`
	Replies []Comment `json:"replies,omitzero" model:"has_many,foreign_key=parent_id"`
}

type LikeableType string

const (
	LikeableReview  LikeableType = "review"
	LikeableThread  LikeableType = "thread"
	LikeableComment LikeableType = "comment"
)

type Like struct {
	ID           int64        `json:"id"`
	UserID       int64        `json:"user_id"`
	LikeableType LikeableType `json:"likeable_type"`
	LikeableID   int64        `json:"likeable_id"`
	CreatedAt    time.Time    `json:"created_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
