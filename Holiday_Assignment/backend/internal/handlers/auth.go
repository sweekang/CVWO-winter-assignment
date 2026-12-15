package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

const (
	refreshCookieName = "refresh_token"
	refreshCookiePath = "/auth"
)

// cookies: https://privacysandbox.google.com/cookies/basics/cookie-attributes

// returns handler for registering a new user
func Register(client *ent.Client) http.HandlerFunc {
	service := auth.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		var request models.RegisterRequest
		if !api.ReadJSON(w, r, &request) {
			return
		}
		user, err := service.RegisterUser(r.Context(), request.Username, request.Password)
		if err != nil {
			var validationErr *models.ValidationError
			switch {
			case errors.As(err, &validationErr):
				api.WriteError(w, http.StatusBadRequest, validationErr.Error())
			case errors.Is(err, auth.ErrUsernameTaken):
				api.WriteError(w, http.StatusConflict, "Username is already in use")
			default:
				log.Printf("POST /auth/register: %v", err)
				api.WriteError(w, http.StatusInternalServerError, "Unable to register user")
			}
			return
		}
		api.WriteResponse(w, http.StatusCreated, user, "Successfully registered user")
	}
}

// returns handler for logging in an existing user
func Login(client *ent.Client, issuer *auth.TokenIssuer, cookieSecure bool) http.HandlerFunc {
	service := auth.NewService(client)
	return login(service.AuthenticateUser, issuer.IssueTokens, cookieSecure)
}

// returns handler for refreshing an existing session
func Refresh(issuer *auth.TokenIssuer, cookieSecure bool) http.HandlerFunc {
	return refresh(issuer.RefreshTokens, cookieSecure)
}

// returns handler for logging out the current session
func Logout(revoke func(context.Context, string) error, cookieSecure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		refreshCookie, err := r.Cookie(refreshCookieName)
		if err == nil && refreshCookie.Value != "" {
			err = revoke(r.Context(), refreshCookie.Value)
			if err != nil {
				log.Printf("POST /auth/logout: %v", err)
				api.WriteError(w, http.StatusInternalServerError, "Unable to log out")
				return
			}
		}

		deletionCookie := &http.Cookie{
			Name:  refreshCookieName,
			Value: "",
			Path:  refreshCookiePath,
			// Expired cookie and negative MaxAge request immediate deletion.
			Expires:  time.Unix(1, 0).UTC(),
			MaxAge:   -1,
			Secure:   cookieSecure,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		}
		http.SetCookie(w, deletionCookie)
		api.WriteResponse(w, http.StatusOK, nil, "Successfully logged out")
	}
}

// Current public user (accessed by authentication middleware)
func Me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		log.Print("GET /auth/me: authenticated user missing from context")
		api.WriteError(w, http.StatusInternalServerError, "Unable to retrieve user")
		return
	}
	user := models.User{ID: principal.ID, Username: principal.Username}
	api.WriteResponse(w, http.StatusOK, user, "Successfully retrieved user")
}

func login(
	authenticate func(context.Context, string, string) (dataaccess.ActiveUser, error),
	issue func(context.Context, uuid.UUID) (auth.TokenPair, error),
	cookieSecure bool,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		// decode request
		var loginRequest *models.LoginRequest
		canDecode := api.ReadJSON(w, r, &loginRequest)
		if !canDecode {
			return
		}
		if loginRequest == nil {
			api.WriteError(w, http.StatusBadRequest, "Error parsing LoginRequest")
			return
		}

		// authenticate user
		activeUser, err := authenticate(r.Context(), loginRequest.Username, loginRequest.Password)
		if err != nil {
			if errors.Is(err, auth.ErrInvalidCredentials) {
				api.WriteError(w, http.StatusUnauthorized, "Invalid username or password")
			} else {
				log.Printf("POST /auth/login: authenticate user: %v", err)
				api.WriteError(w, http.StatusInternalServerError, "Unable to log in")
			}
			return
		}

		// issue token
		token, err := issue(r.Context(), activeUser.ID)
		if err != nil {
			log.Printf("POST /auth/login: issue tokens: %v", err)
			api.WriteError(w, http.StatusInternalServerError, "Unable to log in")
			return
		}

		err = writeSessionResponse(w, activeUser, token, cookieSecure, "Successfully logged in")
		if err != nil {
			log.Printf("POST /auth/login: %v", err)
			api.WriteError(w, http.StatusInternalServerError, "Unable to log in")
		}
	}
}

func refresh(
	rotate func(context.Context, string) (dataaccess.ActiveUser, auth.TokenPair, error),
	cookieSecure bool,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		refreshCookie, err := r.Cookie(refreshCookieName)
		if err != nil || refreshCookie.Value == "" {
			api.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		user, tokenPair, err := rotate(r.Context(), refreshCookie.Value)
		if err != nil {
			if errors.Is(err, auth.ErrUnauthenticated) {
				api.WriteError(w, http.StatusUnauthorized, "Authentication required")
			} else {
				log.Printf("POST /auth/refresh: %v", err)
				api.WriteError(w, http.StatusInternalServerError, "Unable to refresh session")
			}
			return
		}

		err = writeSessionResponse(w, user, tokenPair, cookieSecure, "Successfully refreshed session")
		if err != nil {
			log.Printf("POST /auth/refresh: %v", err)
			api.WriteError(w, http.StatusInternalServerError, "Unable to refresh session")
		}
	}
}

// Sends the tokens and public user after login or refresh.
func writeSessionResponse(w http.ResponseWriter, user dataaccess.ActiveUser, token auth.TokenPair, cookieSecure bool, message string) error {
	now := time.Now().UTC().Truncate(time.Second)
	expiresIn := int64(token.AccessExpiresAt.Sub(now) / time.Second)
	if expiresIn <= 0 {
		return fmt.Errorf("issued access token has expired")
	}
	cookie, err := newRefreshCookie(token.RefreshToken, token.RefreshExpiresAt, now, cookieSecure)
	if err != nil {
		return err
	}
	response := models.SessionResponse{
		User: models.User{
			ID:       user.ID,
			Username: user.Username,
		},
		AccessToken: token.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   expiresIn,
	}
	http.SetCookie(w, cookie)
	api.WriteResponse(w, http.StatusOK, response, message)
	return nil
}

func newRefreshCookie(raw string, expiresAt, now time.Time, secure bool) (*http.Cookie, error) {
	if raw == "" {
		return nil, fmt.Errorf("refresh cookie token is empty")
	}

	// MaxAge in seconds (0 omits attribute)
	maxAge := int(expiresAt.Sub(now) / time.Second)
	if maxAge <= 0 {
		return nil, fmt.Errorf("refresh cookie lifetime must be at least one second")
	}

	cookie := &http.Cookie{
		Name:     refreshCookieName,
		Value:    raw,
		Path:     refreshCookiePath,
		Expires:  expiresAt.UTC(),
		MaxAge:   maxAge,
		Secure:   secure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	err := cookie.Valid()
	if err != nil {
		return nil, fmt.Errorf("validate refresh cookie: %w", err)
	}
	return cookie, nil
}
