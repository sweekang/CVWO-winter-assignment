package dataaccess

import (
	"context"
	"fmt"
	"time"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/comment"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

// Include deleted comments so the handler can preserve reply placeholders.
func QueryComments(ctx context.Context, client *ent.Client) ([]models.Comment, error) {
	query := client.Comment.Query().
		Where(comment.HasPostWith(visiblePostPredicate())).
		Order(ent.Asc(comment.FieldCreatedAt, comment.FieldID))
	return QueryAll(ctx, query.All, toComment)
}

func QueryCommentsByPost(ctx context.Context, client *ent.Client, postID uuid.UUID) ([]models.Comment, error) {
	_, err := GetPostByID(ctx, client, postID)
	if err != nil {
		return nil, fmt.Errorf("find post for comments: %w", err)
	}
	query := client.Comment.Query().Where(
		comment.PostIDEQ(postID),
		comment.HasPostWith(visiblePostPredicate()),
	).Order(ent.Asc(comment.FieldCreatedAt, comment.FieldID))
	return QueryAll(ctx, query.All, toComment)
}

func GetCommentByID(ctx context.Context, client *ent.Client, commentID uuid.UUID) (models.Comment, error) {
	query := client.Comment.Query().Where(comment.IDEQ(commentID), visibleCommentPredicate())
	return QueryOne(ctx, query.Only, toComment)
}

// The service checks the post and optional parent's visibility before inserting.
func InsertComment(ctx context.Context, client *ent.Client, postID, createdBy uuid.UUID, parentID *uuid.UUID, content string) (models.Comment, error) {
	row, err := client.Comment.Create().
		SetPostID(postID).
		SetCreatedBy(createdBy).
		SetNillableParentCommentID(parentID).
		SetContent(content).
		Save(ctx)
	if err != nil {
		return models.Comment{}, fmt.Errorf("insert comment: %w", err)
	}
	return toComment(row), nil
}

// The service checks ownership. Post and parent stay unchanged.
func UpdateComment(ctx context.Context, client *ent.Client, commentID uuid.UUID, content string) (models.Comment, error) {
	row, err := client.Comment.UpdateOneID(commentID).
		Where(visibleCommentPredicate()).
		SetContent(content).
		SetUpdatedAt(time.Now().UTC()).
		Save(ctx)
	if err != nil {
		return models.Comment{}, fmt.Errorf("update comment: %w", err)
	}
	return toComment(row), nil
}

func SoftDeleteComment(ctx context.Context, client *ent.Client, commentID, deletedBy uuid.UUID) error {
	_, err := client.Comment.UpdateOneID(commentID).
		Where(visibleCommentPredicate()).
		SetDeletedAt(time.Now().UTC()).
		SetDeletedBy(deletedBy).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("soft delete comment: %w", err)
	}
	return nil
}

func visibleCommentPredicate() predicate.Comment {
	return comment.And(
		comment.DeletedAtIsNil(),
		comment.HasPostWith(visiblePostPredicate()),
	)
}

func toComment(row *ent.Comment) models.Comment {
	return models.Comment{
		ID:              row.ID,
		PostID:          row.PostID,
		CreatedBy:       row.CreatedBy,
		ParentCommentID: row.ParentCommentID,
		Content:         row.Content,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		DeletedAt:       row.DeletedAt,
		DeletedBy:       row.DeletedBy,
	}
}
