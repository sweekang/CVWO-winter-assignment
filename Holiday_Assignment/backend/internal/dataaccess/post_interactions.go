package dataaccess

import (
	"context"
	"fmt"
	"time"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/postinteraction"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

// The caller checks that the post and topic are active.
func UpsertPostVote(ctx context.Context, client *ent.Client, postID, userID uuid.UUID, vote int16) error {
	err := client.PostInteraction.Create().
		SetPostID(postID).
		SetUserID(userID).
		SetVote(vote).
		SetLastInteracted(time.Now().UTC()).
		OnConflictColumns(postinteraction.FieldPostID, postinteraction.FieldUserID).
		UpdateVote().
		UpdateLastInteracted().
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("set post vote: %w", err)
	}
	return nil
}

func GetPostInteraction(ctx context.Context, client *ent.Client, postID, userID uuid.UUID) (models.PostInteraction, error) {
	query := client.PostInteraction.Query().Where(
		postinteraction.PostIDEQ(postID),
		postinteraction.UserIDEQ(userID),
		postinteraction.HasPostWith(visiblePostPredicate()),
	)
	return QueryOne(ctx, query.Only, toPostInteraction)
}

// A single grouped query handles the whole list. Missing entries have score zero.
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

func QueryPostInteractions(ctx context.Context, client *ent.Client) ([]models.PostInteraction, error) {
	query := client.PostInteraction.Query().Where(postinteraction.HasPostWith(visiblePostPredicate()))
	return QueryAll(ctx, query.All, toPostInteraction)
}

func toPostInteraction(row *ent.PostInteraction) models.PostInteraction {
	return models.PostInteraction{
		PostID:         row.PostID,
		UserID:         row.UserID,
		Vote:           row.Vote,
		LastInteracted: row.LastInteracted,
	}
}
