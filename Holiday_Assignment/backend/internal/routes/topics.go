package routes

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/handlers/topics"
	"github.com/go-chi/chi/v5"
)

func registerTopicRoutes(r chi.Router, client *ent.Client) {
	handler := topics.New(client)
	r.Get("/topics", handler.List)
}
