package dataaccess

import (
	"context"
	"fmt"
	"time"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/database/ent/refreshtoken"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

// Insert input.
type NewRefreshToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	TokenHash []byte    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func InsertRefreshToken(ctx context.Context, client *ent.Client, record NewRefreshToken) (models.RefreshTokenMetadata, error) {
	row, err := client.RefreshToken.Create().
		SetID(record.ID).
		SetUserID(record.UserID).
		SetTokenHash(record.TokenHash).
		SetCreatedAt(record.CreatedAt).
		SetExpiresAt(record.ExpiresAt).
		Save(ctx)

	if err != nil {
		return models.RefreshTokenMetadata{}, fmt.Errorf("insert refresh token: %w", err)
	}

	return toRefreshTokenMetadata(row), nil
}

func QueryRefreshTokens(ctx context.Context, client *ent.Client) ([]models.RefreshTokenMetadata, error) {
	query := refreshTokenMetadataQuery(client)
	return QueryAll(ctx, query.All, toRefreshTokenMetadata)
}

// Includes expired and revoked rows
// auth checks validity of token
func FindRefreshTokenByHash(ctx context.Context, client *ent.Client, hash []byte) (models.RefreshTokenMetadata, error) {
	query := refreshTokenMetadataQuery(client, refreshtoken.TokenHashEQ(hash))
	return QueryOne(ctx, query.Only, toRefreshTokenMetadata)
}

// Includes expired/revoked metadata. Does not select the token hash.
func GetRefreshTokenByID(ctx context.Context, client *ent.Client, id uuid.UUID) (models.RefreshTokenMetadata, error) {
	query := refreshTokenMetadataQuery(client, refreshtoken.IDEQ(id))
	return QueryOne(ctx, query.Only, toRefreshTokenMetadata)
}

// Returns false if the session no longer matches or is no longer active.
func RotateRefreshToken(ctx context.Context, client *ent.Client, sessionID uuid.UUID, oldHash []byte, newHash []byte, now, newExpiresAt time.Time) (bool, error) {
	rowsAffected, err := client.RefreshToken.Update().
		Where(
			refreshtoken.IDEQ(sessionID),
			refreshtoken.TokenHashEQ(oldHash),
			refreshtoken.RevokedAtIsNil(),
			refreshtoken.ExpiresAtGT(now),
		).
		SetTokenHash(newHash).
		SetExpiresAt(newExpiresAt).
		Save(ctx)

	if err != nil {
		return false, fmt.Errorf("rotate refresh token: %w", err)
	}

	return rowsAffected == 1, nil
}

// does not return error if already revoked.
func RevokeRefreshTokenByHash(ctx context.Context, client *ent.Client, hash []byte, now time.Time) error {
	_, err := client.RefreshToken.Update().
		Where(
			refreshtoken.TokenHashEQ(hash),
			refreshtoken.RevokedAtIsNil(),
		).
		SetRevokedAt(now).
		Save(ctx)

	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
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
