package router

import (
	"fmt"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/routes"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func Setup(client *ent.Client, issuer *auth.TokenIssuer, frontendOrigin string, cookieSecure bool) (chi.Router, error) {
	// set origin (write access)
	protection := http.NewCrossOriginProtection()
	err := protection.AddTrustedOrigin(frontendOrigin)
	if err != nil {
		return nil, fmt.Errorf("configure frontend origin: %w", err)
	}
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		api.WriteError(w, http.StatusForbidden, "Request origin is not allowed")
	}))

	r := chi.NewRouter()

	// set CORS (browser response access)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{frontendOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(protection.Handler)

	// Register endpoints
	setUpRoutes(r, client, issuer, cookieSecure)
	return r, nil
}

func setUpRoutes(r chi.Router, client *ent.Client, issuer *auth.TokenIssuer, cookieSecure bool) {
	r.Group(routes.GetRoutes(client, issuer, cookieSecure))
}
