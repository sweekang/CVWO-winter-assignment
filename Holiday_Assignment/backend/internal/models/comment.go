package models

import (
	"time"

	"github.com/google/uuid"
)

type Comment struct {
	ID              uuid.UUID  `json:"id"`
	PostID          uuid.UUID  `json:"post_id"`
	CreatedBy       uuid.UUID  `json:"created_by"`
	ParentCommentID *uuid.UUID `json:"parent_comment_id"`
	Content         string     `json:"content"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at"`
	DeletedBy       *uuid.UUID `json:"deleted_by"`
}

type CreateCommentRequest struct {
	PostID          uuid.UUID  `json:"post_id"`
	ParentCommentID *uuid.UUID `json:"parent_comment_id"`
	Content         string     `json:"content"`
}

// PUT changes content only; the post and parent cannot be changed.
type UpdateCommentRequest struct {
	Content string `json:"content"`
}

// Deleted placeholders redact the author, content, and edit timestamp.
type CommentResponse struct {
	ID              uuid.UUID         `json:"id"`
	PostID          uuid.UUID         `json:"post_id"`
	ParentCommentID *uuid.UUID        `json:"parent_comment_id"`
	CreatedBy       *uuid.UUID        `json:"created_by"`
	Content         string            `json:"content"`
	Deleted         bool              `json:"deleted"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       *time.Time        `json:"updated_at"`
	Replies         []CommentResponse `json:"replies"`
}
