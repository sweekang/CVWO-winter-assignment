package comments

import (
	"context"
	"fmt"

	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

var ErrForbidden = fmt.Errorf("not allowed to modify this comment")

type Service struct {
	client *ent.Client
}

func NewService(client *ent.Client) *Service {
	return &Service{client: client}
}

func (s *Service) CreateComment(ctx context.Context, actor auth.Principal, request models.CreateCommentRequest) (models.Comment, error) {
	if request.PostID == uuid.Nil {
		return models.Comment{}, &models.ValidationError{Field: "post_id", Message: "is required"}
	}
	if request.ParentCommentID != nil && *request.ParentCommentID == uuid.Nil {
		return models.Comment{}, &models.ValidationError{Field: "parent_comment_id", Message: "must be a non-zero UUID or null"}
	}
	err := models.ValidateContent(request.Content, 5000)
	if err != nil {
		return models.Comment{}, err
	}
	_, err = dataaccess.GetPostByID(ctx, s.client, request.PostID)
	if err != nil {
		return models.Comment{}, fmt.Errorf("find post for comment: %w", err)
	}
	if request.ParentCommentID != nil {
		parent, err := dataaccess.GetCommentByID(ctx, s.client, *request.ParentCommentID)
		if err != nil {
			return models.Comment{}, fmt.Errorf("find parent comment: %w", err)
		}
		if parent.PostID != request.PostID {
			return models.Comment{}, &models.ValidationError{Field: "parent_comment_id", Message: "must belong to the same post"}
		}
	}
	return dataaccess.InsertComment(ctx, s.client, request.PostID, actor.ID, request.ParentCommentID, request.Content)
}

func (s *Service) UpdateComment(ctx context.Context, actor auth.Principal, commentID uuid.UUID, request models.UpdateCommentRequest) (models.Comment, error) {
	err := models.ValidateContent(request.Content, 5000)
	if err != nil {
		return models.Comment{}, err
	}
	current, err := dataaccess.GetCommentByID(ctx, s.client, commentID)
	if err != nil {
		return models.Comment{}, fmt.Errorf("find comment to update: %w", err)
	}
	if !actor.CanEdit(current.CreatedBy) {
		return models.Comment{}, ErrForbidden
	}
	return dataaccess.UpdateComment(ctx, s.client, commentID, request.Content)
}

func (s *Service) DeleteComment(ctx context.Context, actor auth.Principal, commentID uuid.UUID) error {
	current, err := dataaccess.GetCommentByID(ctx, s.client, commentID)
	if err != nil {
		return fmt.Errorf("find comment to delete: %w", err)
	}
	if !actor.CanDelete(current.CreatedBy) {
		return ErrForbidden
	}
	return dataaccess.SoftDeleteComment(ctx, s.client, commentID, actor.ID)
}
