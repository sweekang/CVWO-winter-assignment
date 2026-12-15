package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/CVWO/sample-go-app/internal/database/ent"
)

func RequireAuth(client *ent.Client, issuer *auth.TokenIssuer) func(http.Handler) http.Handler {
	service := auth.NewService(client)
	return requireAuth(issuer.VerifyAccessToken, service.AuthenticateSession)
}

func requireAuth(
	verify func(string) (auth.AccessIdentity, error),
	authenticate func(context.Context, auth.AccessIdentity) (auth.Principal, error),
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")

			token, found := bearerToken(r)
			if !found {
				writeUnauthorized(w)
				return
			}

			identity, err := verify(token)
			if err != nil {
				if errors.Is(err, auth.ErrUnauthenticated) {
					writeUnauthorized(w)
					return
				}
				log.Printf("%s %s: verify access token: %v", r.Method, r.URL.Path, err)
				api.WriteError(w, http.StatusInternalServerError, "Unable to authenticate user")
				return
			}

			principal, err := authenticate(r.Context(), identity)
			if err != nil {
				if errors.Is(err, auth.ErrUnauthenticated) {
					writeUnauthorized(w)
					return
				}
				log.Printf("%s %s: authenticate session: %v", r.Method, r.URL.Path, err)
				api.WriteError(w, http.StatusInternalServerError, "Unable to authenticate user")
				return
			}

			ctx := auth.WithPrincipal(r.Context(), principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// extract bearer token from headers
func bearerToken(r *http.Request) (string, bool) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 || strings.ContainsAny(values[0], "\r\n") {
		return "", false
	}
	parts := strings.Fields(values[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.Contains(parts[1], ",") {
		return "", false
	}
	return parts[1], true
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="cvwo"`)
	api.WriteError(w, http.StatusUnauthorized, "Authentication required")
}
