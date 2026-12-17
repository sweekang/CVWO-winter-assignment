package dataaccess

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/comment"
	"github.com/CVWO/sample-go-app/internal/models"
)

func QueryComments(ctx context.Context, client *ent.Client) ([]models.Comment, error) {
	query := client.Comment.Query().Where(comment.HasPostWith(visiblePostPredicate()))
	return QueryAll(ctx, query.All, toComment)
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
