package dataaccess

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

func toRefreshTokenMetadata(row *ent.RefreshToken) models.RefreshTokenMetadata {
	return models.RefreshTokenMetadata{
		ID:        row.ID,
		UserID:    row.UserID,
		ExpiresAt: row.ExpiresAt,
		RevokedAt: row.RevokedAt,
		CreatedAt: row.CreatedAt,
	}
}
