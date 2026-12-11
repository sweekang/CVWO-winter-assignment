package dataaccess

import (
	"context"
	"fmt"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

func ListUsers(ctx context.Context, client *ent.Client) ([]models.User, error) {
	rows, err := client.User.Query().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}

	users := make([]models.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toUser(row))
	}

	return users, nil
}
