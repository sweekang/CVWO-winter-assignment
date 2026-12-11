package router

import (
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/routes"
	"github.com/go-chi/chi/v5"
)

func Setup(client *ent.Client) chi.Router {
	r := chi.NewRouter()
	setUpRoutes(r, client)
	return r
}

func setUpRoutes(r chi.Router, client *ent.Client) {
	r.Group(routes.GetRoutes(client))
}
