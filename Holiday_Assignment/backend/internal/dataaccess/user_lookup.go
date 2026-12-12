package dataaccess

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/database/ent/user"
	"github.com/google/uuid"
)

// Given username, retrieve credentials for a non-deleted user
// Password comparison and generic login errors handled in auth code.
func FindUserForLogin(ctx context.Context, client *ent.Client, username string) (UserCredentials, error) {

	query := client.User.Query().Select(
		user.FieldID,
		user.FieldUsername,
		user.FieldPasswordHash,
		user.FieldRole,
	).Where(
		user.UsernameEqualFold(username),
		user.DeletedAtIsNil(),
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
		user.DeletedAtIsNil(),
	)
	return QueryOne(ctx, query.Only, toActiveUser)
}
