package dataaccess

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/postinteraction"
	"github.com/CVWO/sample-go-app/internal/models"
)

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
