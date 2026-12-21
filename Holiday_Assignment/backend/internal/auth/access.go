package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

var ErrUnauthenticated = fmt.Errorf("authentication required")

// Current user and session (after auth)
type Principal struct {
	dataaccess.ActiveUser `json:"-"`
	SessionID             uuid.UUID `json:"-"`
}

// CanEdit applies the owner-only rule to an authenticated principal.
func (p Principal) CanEdit(ownerID uuid.UUID) bool {
	return p.ID == ownerID
}

// CanDelete also allows superadmins to delete another user's resource.
func (p Principal) CanDelete(ownerID uuid.UUID) bool {
	return p.CanEdit(ownerID) || p.Role == models.RoleSuperadmin
}

type principalContextKey struct{}

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok
}

// Call only with identity from VerifyAccessToken.
func (s *Service) AuthenticateSession(ctx context.Context, identity AccessIdentity) (Principal, error) {
	findSession := func(ctx context.Context, sessionID uuid.UUID) (models.RefreshTokenMetadata, error) {
		return dataaccess.GetRefreshTokenByID(ctx, s.client, sessionID)
	}
	findUser := func(ctx context.Context, userID uuid.UUID) (dataaccess.ActiveUser, error) {
		return dataaccess.GetActiveUserByID(ctx, s.client, userID)
	}
	return authenticateSession(ctx, identity, time.Now().UTC(), findSession, findUser)
}

func authenticateSession(
	ctx context.Context,
	identity AccessIdentity,
	now time.Time,
	findSession func(context.Context, uuid.UUID) (models.RefreshTokenMetadata, error),
	findUser func(context.Context, uuid.UUID) (dataaccess.ActiveUser, error),
) (Principal, error) {

	if identity.SessionID == uuid.Nil || identity.UserID == uuid.Nil {
		return Principal{}, ErrUnauthenticated
	}

	refreshToken, err := findSession(ctx, identity.SessionID)
	if err != nil {
		if ent.IsNotFound(err) {
			return Principal{}, ErrUnauthenticated
		} else {
			return Principal{}, fmt.Errorf("authenticate session: %w", err)
		}
	}

	if identity.SessionID != refreshToken.ID || identity.UserID != refreshToken.UserID {
		return Principal{}, ErrUnauthenticated
	}

	if refreshToken.RevokedAt != nil || !refreshToken.ExpiresAt.After(now) {
		return Principal{}, ErrUnauthenticated
	}

	user, err := findUser(ctx, identity.UserID)
	if err != nil {
		if ent.IsNotFound(err) {
			return Principal{}, ErrUnauthenticated
		} else {
			return Principal{}, fmt.Errorf("authenticate session: %w", err)
		}
	}
	if user.ID != identity.UserID {
		return Principal{}, ErrUnauthenticated
	}

	return Principal{
		ActiveUser: user,
		SessionID:  identity.SessionID,
	}, nil
}
