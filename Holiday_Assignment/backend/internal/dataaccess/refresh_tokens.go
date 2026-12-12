package dataaccess

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/database/ent/refreshtoken"
	"github.com/CVWO/sample-go-app/internal/models"
)

func QueryRefreshTokens(ctx context.Context, client *ent.Client) ([]models.RefreshTokenMetadata, error) {
	query := refreshTokenMetadataQuery(client)
	return QueryAll(ctx, query.All, toRefreshTokenMetadata)
}

// FindRefreshTokenByHash includes expired and revoked records for authentication
// code to validate. The stored hash is never selected or returned.
func FindRefreshTokenByHash(ctx context.Context, client *ent.Client, hash []byte) (models.RefreshTokenMetadata, error) {
	query := refreshTokenMetadataQuery(client, refreshtoken.TokenHashEQ(hash))
	return QueryOne(ctx, query.Only, toRefreshTokenMetadata)
}

func refreshTokenMetadataQuery(client *ent.Client, filters ...predicate.RefreshToken) *ent.RefreshTokenSelect {
	return client.RefreshToken.Query().Where(filters...).Select(
		refreshtoken.FieldID,
		refreshtoken.FieldUserID,
		refreshtoken.FieldExpiresAt,
		refreshtoken.FieldRevokedAt,
		refreshtoken.FieldCreatedAt,
	)
}

func toRefreshTokenMetadata(row *ent.RefreshToken) models.RefreshTokenMetadata {
	return models.RefreshTokenMetadata{
		ID:        row.ID,
		UserID:    row.UserID,
		ExpiresAt: row.ExpiresAt,
		RevokedAt: row.RevokedAt,
		CreatedAt: row.CreatedAt,
	}
}
