package dataaccess

import (
	"context"
	"fmt"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/refreshtoken"
	"github.com/CVWO/sample-go-app/internal/database/ent/user"
	"github.com/CVWO/sample-go-app/internal/models"
)

func QueryAll[E, D any](
	ctx context.Context,
	query func(context.Context) ([]E, error),
	mapRow func(E) D,
) ([]D, error) {
	rows, err := query(ctx)
	if err != nil {
		return nil, fmt.Errorf("query rows: %w", err)
	}

	result := make([]D, 0, len(rows))
	for _, row := range rows {
		result = append(result, mapRow(row))
	}
	return result, nil
}

func QueryUsers(ctx context.Context, client *ent.Client) ([]models.User, error) {
	// do not retrieve user passwords
	query := client.User.Query().Select(
		user.FieldID,
		user.FieldUsername,
	)
	return QueryAll(ctx, query.All, toUser)
}

func QueryTopics(ctx context.Context, client *ent.Client) ([]models.Topic, error) {
	return QueryAll(ctx, client.Topic.Query().All, toTopic)
}

func QueryPosts(ctx context.Context, client *ent.Client) ([]models.Post, error) {
	return QueryAll(ctx, client.Post.Query().All, toPost)
}

func QueryComments(ctx context.Context, client *ent.Client) ([]models.Comment, error) {
	return QueryAll(ctx, client.Comment.Query().All, toComment)
}

func QueryRefreshTokens(ctx context.Context, client *ent.Client) ([]models.RefreshTokenMetadata, error) {
	// do not retrieve token hashes.\
	query := client.RefreshToken.Query().Select(
		refreshtoken.FieldID,
		refreshtoken.FieldUserID,
		refreshtoken.FieldExpiresAt,
		refreshtoken.FieldRevokedAt,
		refreshtoken.FieldCreatedAt,
	)
	return QueryAll(ctx, query.All, toRefreshTokenMetadata)
}

func QueryPostInteractions(ctx context.Context, client *ent.Client) ([]models.PostInteraction, error) {
	return QueryAll(ctx, client.PostInteraction.Query().All, toPostInteraction)
}
