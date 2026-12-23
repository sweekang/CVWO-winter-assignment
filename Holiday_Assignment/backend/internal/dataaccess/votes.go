package dataaccess

import (
	"context"
	"fmt"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/postinteraction"
	"github.com/google/uuid"
)

// caller should check that the post and topic are not soft deleted.
func UpsertPostVote(ctx context.Context, client *ent.Client, postID, userID uuid.UUID, vote int16) error {
	err := client.PostInteraction.Create().
		SetPostID(postID).
		SetUserID(userID).
		SetVote(vote).
		OnConflictColumns(postinteraction.FieldPostID, postinteraction.FieldUserID).
		UpdateVote().
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("set post vote: %w", err)
	}
	return nil
}

func GetPostVote(ctx context.Context, client *ent.Client, postID, userID uuid.UUID) (int16, error) {
	row, err := client.PostInteraction.Query().Where(
		postinteraction.PostIDEQ(postID),
		postinteraction.UserIDEQ(userID),
		postinteraction.HasPostWith(visiblePostPredicate()),
	).Only(ctx)
	if err != nil {
		return 0, fmt.Errorf("query post vote: %w", err)
	}
	return row.Vote, nil
}

func QueryPostScores(ctx context.Context, client *ent.Client, postIDs ...uuid.UUID) (map[uuid.UUID]int64, error) {
	scores := make(map[uuid.UUID]int64, len(postIDs))
	if len(postIDs) == 0 {
		return scores, nil
	}
	var rows []struct {
		PostID uuid.UUID `json:"post_id"`
		Score  int64     `json:"score"`
	}
	err := client.PostInteraction.Query().
		Where(postinteraction.PostIDIn(postIDs...)).
		GroupBy(postinteraction.FieldPostID).
		Aggregate(ent.As(ent.Sum(postinteraction.FieldVote), "score")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("query post scores: %w", err)
	}
	for _, row := range rows {
		scores[row.PostID] = row.Score
	}
	return scores, nil
}
