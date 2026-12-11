package dataaccess

import (
	"context"
	"fmt"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

func ListTopics(ctx context.Context, client *ent.Client) ([]models.Topic, error) {
	rows, err := client.Topic.Query().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query topics: %w", err)
	}

	topics := make([]models.Topic, 0, len(rows))
	for _, row := range rows {
		topics = append(topics, toTopic(row))
	}

	return topics, nil
}
