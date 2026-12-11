package dataaccess

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

func toUser(row *ent.User) models.User {
	return models.User{
		ID:       row.ID,
		Username: row.Username,
	}
}
