package dataaccess

import (
	"context"
	"fmt"
	"time"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/database/ent/topic"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

var (
	ErrTopicNameTaken              = fmt.Errorf("topic name is already in use")
	ErrTopicDeletionNotImplemented = fmt.Errorf("topic soft deletion is not implemented")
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

func InsertTopic(ctx context.Context, client *ent.Client, name string, description *string, createdBy uuid.UUID) (models.Topic, error) {
	row, err := client.Topic.Create().
		SetName(name).
		SetNillableDescription(description).
		SetCreatedBy(createdBy).
		Save(ctx)
	if err != nil {
		return models.Topic{}, topicWriteError("insert topic", err)
	}
	return toTopic(row), nil
}

// The caller must check ownership before calling UpdateTopic.
func UpdateTopic(ctx context.Context, client *ent.Client, topicID uuid.UUID, name string, description *string) (models.Topic, error) {
	update := client.Topic.UpdateOneID(topicID).
		Where(visibleTopicPredicate()).
		SetName(name).
		SetUpdatedAt(time.Now().UTC())
	if description == nil {
		update.ClearDescription()
	} else {
		update.SetDescription(*description)
	}
	row, err := update.Save(ctx)
	if err != nil {
		return models.Topic{}, topicWriteError("update topic", err)
	}
	return toTopic(row), nil
}

func SoftDeleteTopic(ctx context.Context, client *ent.Client, topicID, deletedBy uuid.UUID) error {
	_, err := client.Topic.UpdateOneID(topicID).
		Where(visibleTopicPredicate()).
		SetDeletedAt(time.Now().UTC()).
		SetDeletedBy(deletedBy).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("soft delete topic: %w", err)
	}
	return nil
}

func topicWriteError(operation string, err error) error {
	if isUniqueViolation(err, "topics_name_lower_key") {
		return fmt.Errorf("%s: %w", operation, ErrTopicNameTaken)
	}
	return fmt.Errorf("%s: %w", operation, err)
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
