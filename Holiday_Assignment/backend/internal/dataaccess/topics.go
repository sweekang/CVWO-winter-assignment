package dataaccess

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/database/ent/topic"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

func QueryTopics(ctx context.Context, client *ent.Client) ([]models.Topic, error) {
	query := client.Topic.Query().Where(visibleTopicPredicate())
	return QueryAll(ctx, query.All, toTopic)
}

func GetTopicByID(ctx context.Context, client *ent.Client, topicID uuid.UUID) (models.Topic, error) {
	query := client.Topic.Query().Where(
		visibleTopicPredicate(),
		topic.IDEQ(topicID),
	)
	return QueryOne(ctx, query.Only, toTopic)
}

func visibleTopicPredicate() predicate.Topic {
	return topic.DeletedAtIsNil()
}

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
