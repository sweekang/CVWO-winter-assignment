package dataaccess

import (
	"context"
	"fmt"
	"time"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/post"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

func QueryPosts(ctx context.Context, client *ent.Client) ([]models.Post, error) {
	query := client.Post.Query().Where(visiblePostPredicate()).Order(ent.Desc(post.FieldCreatedAt, post.FieldID))
	return QueryAll(ctx, query.All, toPost)
}

func QueryPostsByTopic(ctx context.Context, client *ent.Client, topicID uuid.UUID) ([]models.Post, error) {
	_, err := GetTopicByID(ctx, client, topicID)
	if err != nil {
		return nil, fmt.Errorf("find topic for posts: %w", err)
	}
	query := client.Post.Query().Where(
		post.TopicIDEQ(topicID),
		visiblePostPredicate(),
	).Order(ent.Desc(post.FieldCreatedAt, post.FieldID))
	return QueryAll(ctx, query.All, toPost)
}

func InsertPost(ctx context.Context, client *ent.Client, topicID, createdBy uuid.UUID, title, content string) (models.Post, error) {
	_, err := GetTopicByID(ctx, client, topicID)
	if err != nil {
		return models.Post{}, fmt.Errorf("find topic for post: %w", err)
	}
	row, err := client.Post.Create().
		SetTopicID(topicID).
		SetCreatedBy(createdBy).
		SetTitle(title).
		SetContent(content).
		Save(ctx)
	if err != nil {
		return models.Post{}, fmt.Errorf("insert post: %w", err)
	}
	return toPost(row), nil
}

// The service checks ownership; topicID is the post's existing topic.
func UpdatePost(ctx context.Context, client *ent.Client, postID, topicID uuid.UUID, title, content string) (models.Post, error) {
	row, err := client.Post.UpdateOneID(postID).
		Where(visiblePostPredicate(), post.TopicIDEQ(topicID)).
		SetTitle(title).
		SetContent(content).
		SetUpdatedAt(time.Now().UTC()).
		Save(ctx)
	if err != nil {
		return models.Post{}, fmt.Errorf("update post: %w", err)
	}
	return toPost(row), nil
}

func SoftDeletePost(ctx context.Context, client *ent.Client, postID, topicID, deletedBy uuid.UUID) error {
	_, err := client.Post.UpdateOneID(postID).
		Where(visiblePostPredicate(), post.TopicIDEQ(topicID)).
		SetDeletedAt(time.Now().UTC()).
		SetDeletedBy(deletedBy).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("soft delete post: %w", err)
	}
	return nil
}

// post and topic must not be deleted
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
