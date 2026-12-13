package dataaccess

import (
	"context"
	"fmt"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/predicate"
	"github.com/CVWO/sample-go-app/internal/database/ent/user"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

var ErrUsernameTaken = fmt.Errorf("username is already in use")

// UserCredentials used only internally.
// Password hash is excluded from JSON.
type UserCredentials struct {
	ID           uuid.UUID `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Role         int       `json:"role"`
}

type ActiveUser struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Role     int       `json:"role"`
}

func InsertUser(ctx context.Context, client *ent.Client, username, passwordHash string) (models.User, error) {
	row, err := client.User.Create().
		SetUsername(username).
		SetPasswordHash(passwordHash).
		SetRole(0).
		Save(ctx)

	if err != nil {
		if isUniqueViolation(err, "users_username_lower_key") {
			return models.User{}, ErrUsernameTaken
		}
		return models.User{}, fmt.Errorf("insert user: %w", err)
	}
	return toUser(row), nil
}

func QueryUsers(ctx context.Context, client *ent.Client) ([]models.User, error) {
	// Public user reads do not load password hashes.
	query := client.User.Query().Where(activeUserPredicate()).Select(
		user.FieldID,
		user.FieldUsername,
	)
	return QueryAll(ctx, query.All, toUser)
}

// FindUserForLogin retrieves credentials for a non-deleted user.
// Password comparison and generic login errors belong in authentication code.
func FindUserForLogin(ctx context.Context, client *ent.Client, username string) (UserCredentials, error) {
	query := client.User.Query().Select(
		user.FieldID,
		user.FieldUsername,
		user.FieldPasswordHash,
		user.FieldRole,
	).Where(
		user.UsernameEqualFold(username),
		activeUserPredicate(),
	)
	return QueryOne(ctx, query.Only, toUserCredentials)
}

// GetActiveUserByID retrieves identity and role without loading the password hash.
func GetActiveUserByID(ctx context.Context, client *ent.Client, userID uuid.UUID) (ActiveUser, error) {
	query := client.User.Query().Select(
		user.FieldID,
		user.FieldUsername,
		user.FieldRole,
	).Where(
		user.IDEQ(userID),
		activeUserPredicate(),
	)
	return QueryOne(ctx, query.Only, toActiveUser)
}

func activeUserPredicate() predicate.User {
	return user.DeletedAtIsNil()
}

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
