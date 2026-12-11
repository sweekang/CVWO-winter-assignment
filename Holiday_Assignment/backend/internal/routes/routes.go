package routes

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/go-chi/chi/v5"
)

func GetRoutes(client *ent.Client) func(r chi.Router) {
	return func(r chi.Router) {
		registerUserRoutes(r, client)
		registerTopicRoutes(r, client)
	}
}
