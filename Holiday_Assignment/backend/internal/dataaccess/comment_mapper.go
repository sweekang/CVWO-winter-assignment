package dataaccess

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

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
