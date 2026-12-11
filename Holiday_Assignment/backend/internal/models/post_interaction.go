package models

import (
	"time"

	"github.com/google/uuid"
)

// No ID for PostInteraction. PK is postID and userID
type PostInteraction struct {
	PostID         uuid.UUID `json:"post_id"`
	UserID         uuid.UUID `json:"user_id"`
	Vote           int16     `json:"vote"`
	LastInteracted time.Time `json:"last_interacted"`
}
