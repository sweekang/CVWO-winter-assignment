package models

import "github.com/google/uuid"

type SetPostVoteRequest struct {
	// Zero removes a vote; omitted or null input is rejected.
	Vote *int16 `json:"vote"`
}

type PostVoteResponse struct {
	PostID uuid.UUID `json:"post_id"`
	Vote   int16     `json:"vote"`
	Score  int64     `json:"score"`
}
