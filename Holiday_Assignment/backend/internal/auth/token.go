package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	AccessTokenLifetime  = 15 * time.Minute
	RefreshTokenLifetime = 7 * 24 * time.Hour

	refreshTokenBytes = 32
)

// Internal use only.
type TokenPair struct {
	AccessToken      string    `json:"-"`
	AccessExpiresAt  time.Time `json:"-"`
	RefreshToken     string    `json:"-"`
	RefreshExpiresAt time.Time `json:"-"`
}

type accessTokenClaims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

// IDs taken from a verified access token.
type AccessIdentity struct {
	UserID    uuid.UUID `json:"-"`
	SessionID uuid.UUID `json:"-"`
}

type TokenIssuer struct {
	client     *ent.Client
	signingKey []byte
	// Replaced in tests to simulate database errors.
	insertRefreshToken func(context.Context, dataaccess.NewRefreshToken) (models.RefreshTokenMetadata, error)
}

// Signing secret is standard base64 with at least 32 decoded bytes.
func NewTokenIssuer(client *ent.Client, encodedSigningKey string) (*TokenIssuer, error) {
	signingKey, err := base64.StdEncoding.DecodeString(encodedSigningKey)
	if err != nil {
		return nil, fmt.Errorf("access token secret must be valid standard base64")
	}
	if len(signingKey) < 32 {
		return nil, fmt.Errorf("access token secret must contain at least 32 decoded bytes")
	}

	insert := func(ctx context.Context, record dataaccess.NewRefreshToken) (models.RefreshTokenMetadata, error) {
		return dataaccess.InsertRefreshToken(ctx, client, record)
	}
	return &TokenIssuer{client: client, signingKey: signingKey, insertRefreshToken: insert}, nil
}

// Creates a session for an already authenticated user.
func (issuer *TokenIssuer) IssueTokens(ctx context.Context, userID uuid.UUID) (TokenPair, error) {
	if userID == uuid.Nil {
		return TokenPair{}, fmt.Errorf("issue tokens: user ID is empty")
	}

	sessionID := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)
	accessExpiry := now.Add(AccessTokenLifetime)
	refreshExpiry := now.Add(RefreshTokenLifetime)

	// access token
	signedAccessToken, err := issuer.signAccessToken(userID, sessionID, accessExpiry)
	if err != nil {
		return TokenPair{}, fmt.Errorf("issue tokens: %w", err)
	}

	// refresh token
	refreshToken, tokenHash, err := newRefreshToken()
	if err != nil {
		return TokenPair{}, fmt.Errorf("issue tokens: %w", err)
	}

	// insert session before returning tokens
	_, err = issuer.insertRefreshToken(ctx, dataaccess.NewRefreshToken{
		ID:        sessionID,
		UserID:    userID,
		TokenHash: tokenHash,
		CreatedAt: now,
		ExpiresAt: refreshExpiry,
	})
	if err != nil {
		return TokenPair{}, fmt.Errorf("issue tokens: %w", err)
	}

	return TokenPair{
		AccessToken:      signedAccessToken,
		AccessExpiresAt:  accessExpiry,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: refreshExpiry,
	}, nil
}

// Rotates the refresh token and extends the existing session.
func (issuer *TokenIssuer) RefreshTokens(ctx context.Context, raw string) (dataaccess.ActiveUser, TokenPair, error) {
	if raw == "" {
		return dataaccess.ActiveUser{}, TokenPair{}, ErrUnauthenticated
	}

	hashedRefreshToken := hashRefreshToken(raw)
	token, err := dataaccess.FindRefreshTokenByHash(ctx, issuer.client, hashedRefreshToken)
	if err != nil {
		if ent.IsNotFound(err) {
			return dataaccess.ActiveUser{}, TokenPair{}, ErrUnauthenticated
		}
		return dataaccess.ActiveUser{}, TokenPair{}, fmt.Errorf("refresh tokens: %w", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	if token.RevokedAt != nil || !token.ExpiresAt.After(now) {
		return dataaccess.ActiveUser{}, TokenPair{}, ErrUnauthenticated
	}

	user, err := dataaccess.GetActiveUserByID(ctx, issuer.client, token.UserID)
	if err != nil {
		if ent.IsNotFound(err) {
			return dataaccess.ActiveUser{}, TokenPair{}, ErrUnauthenticated
		}
		return dataaccess.ActiveUser{}, TokenPair{}, fmt.Errorf("refresh tokens: %w", err)
	}

	newAccessExpiry := now.Add(AccessTokenLifetime)
	newRefreshExpiry := now.Add(RefreshTokenLifetime)

	newAccessToken, err := issuer.signAccessToken(user.ID, token.ID, newAccessExpiry)
	if err != nil {
		return dataaccess.ActiveUser{}, TokenPair{}, fmt.Errorf("refresh tokens: %w", err)
	}
	refreshToken, newHashedRefreshToken, err := newRefreshToken()
	if err != nil {
		return dataaccess.ActiveUser{}, TokenPair{}, fmt.Errorf("refresh tokens: %w", err)
	}

	canRotate, err := dataaccess.RotateRefreshToken(ctx, issuer.client, token.ID, hashedRefreshToken, newHashedRefreshToken, now, newRefreshExpiry)
	if err != nil {
		return dataaccess.ActiveUser{}, TokenPair{}, fmt.Errorf("refresh tokens: %w", err)
	}
	if !canRotate {
		return dataaccess.ActiveUser{}, TokenPair{}, ErrUnauthenticated
	}

	return user, TokenPair{
		AccessToken:      newAccessToken,
		AccessExpiresAt:  newAccessExpiry,
		RefreshToken:     refreshToken,
		RefreshExpiresAt: newRefreshExpiry,
	}, nil
}

// Revokes the session identified by the current refresh token.
func (issuer *TokenIssuer) Logout(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}
	now := time.Now().UTC().Truncate(time.Second)
	err := dataaccess.RevokeRefreshTokenByHash(ctx, issuer.client, hashRefreshToken(raw), now)
	if err != nil {
		return fmt.Errorf("logout: %w", err)
	}
	return nil
}

func (issuer *TokenIssuer) signAccessToken(userID, sessionID uuid.UUID, expiresAt time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sid": sessionID.String(),
		"sub": userID.String(),
		"exp": jwt.NewNumericDate(expiresAt),
	})

	signed, err := token.SignedString(issuer.signingKey)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

func (issuer *TokenIssuer) VerifyAccessToken(raw string) (AccessIdentity, error) {
	return verifyAccessToken(raw, issuer.signingKey)
}

func verifyAccessToken(raw string, signingKey []byte) (AccessIdentity, error) {
	claims := &accessTokenClaims{}
	token, err := jwt.ParseWithClaims(raw, claims,
		func(*jwt.Token) (any, error) {
			return signingKey, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired())

	if err != nil {
		return AccessIdentity{}, ErrUnauthenticated
	}

	if !token.Valid {
		return AccessIdentity{}, ErrUnauthenticated
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil || userID == uuid.Nil {
		return AccessIdentity{}, ErrUnauthenticated
	}
	sessionID, err := uuid.Parse(claims.SessionID)
	if err != nil || sessionID == uuid.Nil {
		return AccessIdentity{}, ErrUnauthenticated
	}

	return AccessIdentity{
		UserID:    userID,
		SessionID: sessionID,
	}, nil
}

// Create new random refresh token and its hash (to be stored).
func newRefreshToken() (string, []byte, error) {
	secret := make([]byte, refreshTokenBytes)
	_, err := rand.Read(secret)
	if err != nil {
		return "", nil, fmt.Errorf("generate refresh token: %w", err)
	}

	raw := base64.RawURLEncoding.EncodeToString(secret)
	return raw, hashRefreshToken(raw), nil
}

func hashRefreshToken(raw string) []byte {
	hash := sha256.Sum256([]byte(raw))
	return hash[:]
}
