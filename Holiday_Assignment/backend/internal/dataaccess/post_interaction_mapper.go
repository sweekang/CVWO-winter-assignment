package dataaccess

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

func toPostInteraction(row *ent.PostInteraction) models.PostInteraction {
	return models.PostInteraction{
		PostID:         row.PostID,
		UserID:         row.UserID,
		Vote:           row.Vote,
		LastInteracted: row.LastInteracted,
	}
}
