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
	usernamePattern       = regexp.MustCompile(`^[a-zA-Z0-9_]{5,30}$`)
	ErrUsernameTaken      = dataaccess.ErrUsernameTaken
	ErrInvalidCredentials = fmt.Errorf("invalid username or password")
)

// Reduce the timing difference between unknown users and incorrect passwords.
const dummyCredentialHash = "$argon2id$v=19$m=19456,t=2,p=1$n1xwjWsZdqo17ZhMS1lDQQ$dlz/wP2Q9YzzLoD//ExjO510SOvO/EAA13w+0G3l8ms"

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

func (s *Service) AuthenticateUser(ctx context.Context, username string, password string) (dataaccess.ActiveUser, error) {
	lookup := func(ctx context.Context, username string) (dataaccess.UserCredentials, error) {
		return dataaccess.FindUserForLogin(ctx, s.client, username)
	}
	return authenticateCredentials(ctx, username, password, lookup, VerifyPassword)
}

func authenticateCredentials(
	ctx context.Context,
	username, password string,
	lookup func(context.Context, string) (dataaccess.UserCredentials, error),
	verify func(password, encodedHash string) (bool, error),
) (dataaccess.ActiveUser, error) {
	username = strings.TrimSpace(username)
	userCredentials, err := lookup(ctx, username)
	foundUser := true
	if err != nil {
		if ent.IsNotFound(err) {
			foundUser = false
		} else {
			return dataaccess.ActiveUser{}, fmt.Errorf("look up login user: %w", err)
		}
	}

	hash := userCredentials.PasswordHash
	if !foundUser {
		hash = dummyCredentialHash
	}
	match, err := verify(password, hash)
	if err != nil {
		return dataaccess.ActiveUser{}, fmt.Errorf("verify login password: %w", err)
	}

	if !foundUser || !match {
		return dataaccess.ActiveUser{}, ErrInvalidCredentials
	}
	return userCredentials.ActiveUser, nil
}
