package models

import (
	"time"

	"github.com/google/uuid"
)

type Post struct {
	ID        uuid.UUID  `json:"id"`
	Title     string     `json:"title"`
	TopicID   uuid.UUID  `json:"topic_id"`
	Content   string     `json:"content"`
	CreatedBy uuid.UUID  `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
	DeletedBy *uuid.UUID `json:"deleted_by"`
}

type CreatePostRequest struct {
	TopicID uuid.UUID `json:"topic_id"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
}

type UpdatePostRequest struct {
	TopicID uuid.UUID `json:"topic_id"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
}

type PostResponse struct {
	ID        uuid.UUID  `json:"id"`
	TopicID   uuid.UUID  `json:"topic_id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	Score     int64      `json:"score"`
	CreatedBy uuid.UUID  `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
