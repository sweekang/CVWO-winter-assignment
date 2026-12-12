package dataaccess

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

func QueryPostInteractions(ctx context.Context, client *ent.Client) ([]models.PostInteraction, error) {
	return QueryAll(ctx, client.PostInteraction.Query().All, toPostInteraction)
}

func toPostInteraction(row *ent.PostInteraction) models.PostInteraction {
	return models.PostInteraction{
		PostID:         row.PostID,
		UserID:         row.UserID,
		Vote:           row.Vote,
		LastInteracted: row.LastInteracted,
	}
}
