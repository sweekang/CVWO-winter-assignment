package dataaccess

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/database/ent/refreshtoken"
	"github.com/CVWO/sample-go-app/internal/models"
)

// Does not filter out expired and revoked records.
// Auth code handles validity checks
func FindRefreshTokenByHash(ctx context.Context, client *ent.Client, hash []byte) (models.RefreshTokenMetadata, error) {

	query := refreshTokenMetadataQuery(client, refreshtoken.TokenHashEQ(hash))
	return QueryOne(ctx, query.Only, toRefreshTokenMetadata)
}

// Look up not including hash for query_all and query_one
func refreshTokenMetadataQuery(client *ent.Client, filters ...predicate.RefreshToken) *ent.RefreshTokenSelect {
	return client.RefreshToken.Query().Where(filters...).Select(
		refreshtoken.FieldID,
		refreshtoken.FieldUserID,
		refreshtoken.FieldExpiresAt,
		refreshtoken.FieldRevokedAt,
		refreshtoken.FieldCreatedAt,
	)
}
