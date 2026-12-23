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

type SetPostVoteRequest struct {
	// 0 vote to remove vote
	// null vote means not voting
	Vote *int16 `json:"vote"`
}

type PostVoteResponse struct {
	PostID uuid.UUID `json:"post_id"`
	Vote   int16     `json:"vote"`
	Score  int64     `json:"score"`
}
