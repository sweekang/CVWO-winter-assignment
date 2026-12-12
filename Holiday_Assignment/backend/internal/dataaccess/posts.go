package dataaccess

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/post"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

func QueryPosts(ctx context.Context, client *ent.Client) ([]models.Post, error) {
	query := client.Post.Query().Where(visiblePostPredicate())
	return QueryAll(ctx, query.All, toPost)
}

// GetPostByID returns a post only while both it and its topic remain visible.
func GetPostByID(ctx context.Context, client *ent.Client, postID uuid.UUID) (models.Post, error) {
	query := client.Post.Query().Where(
		post.IDEQ(postID),
		visiblePostPredicate(),
	)
	return QueryOne(ctx, query.Only, toPost)
}

func visiblePostPredicate() predicate.Post {
	return post.And(
		post.DeletedAtIsNil(),
		post.HasTopicWith(visibleTopicPredicate()),
	)
}

func toPost(row *ent.Post) models.Post {
	return models.Post{
		TopicID:   row.TopicID,
		ID:        row.ID,
		Title:     row.Title,
		Content:   row.Content,
		CreatedBy: row.CreatedBy,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		DeletedAt: row.DeletedAt,
		DeletedBy: row.DeletedBy,
	}
}
