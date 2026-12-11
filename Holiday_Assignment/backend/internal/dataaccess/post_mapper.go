package dataaccess

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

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
