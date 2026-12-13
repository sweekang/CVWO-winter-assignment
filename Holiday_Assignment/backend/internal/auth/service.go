package auth

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

var (
	usernamePattern  = regexp.MustCompile(`^[a-zA-Z0-9_]{5,30}$`)
	ErrUsernameTaken = dataaccess.ErrUsernameTaken
)

type Service struct {
	client *ent.Client
}

func NewService(client *ent.Client) *Service {
	return &Service{client: client}
}

// Normalises the username, validates input, hashes the password, and inserts an ordinary user
func (s *Service) RegisterUser(ctx context.Context, username, password string) (models.User, error) {
	// normalise
	username = strings.TrimSpace(username)
	if !usernamePattern.MatchString(username) {
		return models.User{}, &models.ValidationError{
			Field:   "username",
			Message: "must contain 5-30 letters, digits, or underscores",
		}
	}

	// validate
	err := ValidatePassword(password)
	if err != nil {
		return models.User{}, &models.ValidationError{Field: "password", Message: err.Error()}
	}

	// hash
	hash, err := HashPassword(password)
	if err != nil {
		return models.User{}, fmt.Errorf("register user: %w", err)
	}

	// insert
	created, err := dataaccess.InsertUser(ctx, s.client, username, hash)
	if err != nil {
		return models.User{}, fmt.Errorf("register user: %w", err)
	}
	return created, nil
}
