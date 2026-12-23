package posts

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

var ErrForbidden = fmt.Errorf("not allowed to modify this post")

type Service struct {
	client *ent.Client
}

func NewService(client *ent.Client) *Service {
	return &Service{client: client}
}

func (s *Service) CreatePost(ctx context.Context, actor auth.Principal, request models.CreatePostRequest) (models.Post, error) {
	title, err := validatePostFields(request.TopicID, request.Title, request.Content)
	if err != nil {
		return models.Post{}, err
	}
	return dataaccess.InsertPost(ctx, s.client, request.TopicID, actor.ID, title, request.Content)
}

func (s *Service) UpdatePost(ctx context.Context, actor auth.Principal, postID uuid.UUID, request models.UpdatePostRequest) (models.Post, error) {
	title, err := validatePostFields(request.TopicID, request.Title, request.Content)
	if err != nil {
		return models.Post{}, err
	}
	current, err := dataaccess.GetPostByID(ctx, s.client, postID)
	if err != nil {
		return models.Post{}, fmt.Errorf("find post to update: %w", err)
	}
	if !actor.CanEdit(current.CreatedBy) {
		return models.Post{}, ErrForbidden
	}
	err = validateOriginalTopic(current.TopicID, request.TopicID)
	if err != nil {
		return models.Post{}, err
	}
	return dataaccess.UpdatePost(ctx, s.client, postID, current.TopicID, title, request.Content)
}

func (s *Service) DeletePost(ctx context.Context, actor auth.Principal, postID uuid.UUID) error {
	current, err := dataaccess.GetPostByID(ctx, s.client, postID)
	if err != nil {
		return fmt.Errorf("find post to delete: %w", err)
	}
	if !actor.CanDelete(current.CreatedBy) {
		return ErrForbidden
	}
	return dataaccess.SoftDeletePost(ctx, s.client, postID, current.TopicID, actor.ID)
}

func (s *Service) SetVote(ctx context.Context, actor auth.Principal, postID uuid.UUID, request models.SetPostVoteRequest) error {
	if request.Vote == nil || *request.Vote < -1 || *request.Vote > 1 {
		return &models.ValidationError{Field: "vote", Message: "must be -1, 0, or 1"}
	}
	_, err := dataaccess.GetPostByID(ctx, s.client, postID)
	if err != nil {
		return fmt.Errorf("find post to vote on: %w", err)
	}
	return dataaccess.UpsertPostVote(ctx, s.client, postID, actor.ID, *request.Vote)
}

func (s *Service) GetVote(ctx context.Context, actor auth.Principal, postID uuid.UUID) (int16, error) {
	_, err := dataaccess.GetPostByID(ctx, s.client, postID)
	if err != nil {
		return 0, fmt.Errorf("find post for vote: %w", err)
	}
	interaction, err := dataaccess.GetPostInteraction(ctx, s.client, postID, actor.ID)
	if ent.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("find own vote: %w", err)
	}
	return interaction.Vote, nil
}

func validateOriginalTopic(currentID, requestedID uuid.UUID) error {
	if currentID != requestedID {
		return &models.ValidationError{Field: "topic_id", Message: "must match the post's original topic"}
	}
	return nil
}

func validatePostFields(topicID uuid.UUID, title, content string) (string, error) {
	if topicID == uuid.Nil {
		return "", &models.ValidationError{Field: "topic_id", Message: "is required"}
	}
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 300 || strings.ContainsRune(title, 0) {
		return "", &models.ValidationError{Field: "title", Message: "must contain 1-300 characters and no null characters"}
	}
	err := models.ValidateContent(content, 10000)
	if err != nil {
		return "", err
	}
	return title, nil
}
