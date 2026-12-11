package dataaccess

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

func toTopic(row *ent.Topic) models.Topic {
	return models.Topic{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		CreatedBy:   row.CreatedBy,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
		DeletedBy:   row.DeletedBy,
	}
}
