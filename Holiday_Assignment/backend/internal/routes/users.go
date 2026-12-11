package routes

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/handlers/users"
	"github.com/go-chi/chi/v5"
)

func registerUserRoutes(r chi.Router, client *ent.Client) {
	handler := users.New(client)
	r.Get("/users", handler.List)
}
