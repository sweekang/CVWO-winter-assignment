package topics

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

var (
	ErrNameTaken               = dataaccess.ErrTopicNameTaken
	ErrForbidden               = fmt.Errorf("not allowed to modify this topic")
	ErrOwnershipNotImplemented = fmt.Errorf("topic ownership checks are not implemented")
	ErrDeletionNotImplemented  = dataaccess.ErrTopicDeletionNotImplemented
)

type Service struct {
	client *ent.Client
}

func NewService(client *ent.Client) *Service {
	return &Service{client: client}
}

func (s *Service) CreateTopic(ctx context.Context, actor auth.Principal, request models.CreateTopicRequest) (models.Topic, error) {
	name, err := validateTopicFields(request.Name, request.Description)
	if err != nil {
		return models.Topic{}, err
	}
	created, err := dataaccess.InsertTopic(ctx, s.client, name, request.Description, actor.ID)
	if err != nil {
		return models.Topic{}, fmt.Errorf("create topic: %w", err)
	}
	return created, nil
}

func (s *Service) UpdateTopic(ctx context.Context, actor auth.Principal, topicID uuid.UUID, request models.UpdateTopicRequest) (models.Topic, error) {
	name, err := validateTopicFields(request.Name, request.Description)
	if err != nil {
		return models.Topic{}, err
	}
	current, err := dataaccess.GetTopicByID(ctx, s.client, topicID)
	if err != nil {
		return models.Topic{}, fmt.Errorf("find topic to update: %w", err)
	}
	err = checkEditPermission(actor, current)
	if err != nil {
		return models.Topic{}, err
	}
	updated, err := dataaccess.UpdateTopic(ctx, s.client, topicID, name, request.Description)
	if err != nil {
		return models.Topic{}, fmt.Errorf("update topic: %w", err)
	}
	return updated, nil
}

func (s *Service) DeleteTopic(ctx context.Context, actor auth.Principal, topicID uuid.UUID) error {
	current, err := dataaccess.GetTopicByID(ctx, s.client, topicID)
	if err != nil {
		return fmt.Errorf("find topic to delete: %w", err)
	}
	err = checkDeletePermission(actor, current)
	if err != nil {
		return err
	}
	err = dataaccess.SoftDeleteTopic(ctx, s.client, topicID, actor.ID)
	if err != nil {
		return fmt.Errorf("delete topic: %w", err)
	}
	return nil
}

func checkEditPermission(actor auth.Principal, current models.Topic) error {
	if actor.ID != current.CreatedBy {
		return ErrForbidden
	}
	return nil
}

func checkDeletePermission(actor auth.Principal, current models.Topic) error {
	if actor.ID != current.CreatedBy && actor.Role != models.RoleSuperadmin {
		return ErrForbidden
	}
	return nil
}

func validateTopicFields(name string, description *string) (string, error) {
	name = strings.TrimSpace(name)
	length := utf8.RuneCountInString(name)
	if length < 3 || length > 50 {
		return "", &models.ValidationError{Field: "name", Message: "must contain 3-50 characters"}
	}
	if description != nil && utf8.RuneCountInString(*description) > 500 {
		return "", &models.ValidationError{Field: "description", Message: "must contain at most 500 characters"}
	}
	return name, nil
}
