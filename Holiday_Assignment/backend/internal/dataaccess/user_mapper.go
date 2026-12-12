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

func toUserCredentials(row *ent.User) UserCredentials {
	return UserCredentials{
		ID:           row.ID,
		Username:     row.Username,
		PasswordHash: row.PasswordHash,
		Role:         row.Role,
	}
}

func toActiveUser(row *ent.User) ActiveUser {
	return ActiveUser{
		ID:       row.ID,
		Username: row.Username,
		Role:     row.Role,
	}
}
