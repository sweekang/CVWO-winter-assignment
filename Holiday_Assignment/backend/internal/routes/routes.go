package routes

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/handlers"
	"github.com/go-chi/chi/v5"
)

func GetRoutes(client *ent.Client) func(r chi.Router) {
	return func(r chi.Router) {
		// Each resource is declared once: its name supplies the URL and messages.
		registerList(r, client, "users", dataaccess.QueryUsers)
		registerList(r, client, "topics", dataaccess.QueryTopics)
		registerList(r, client, "posts", dataaccess.QueryPosts)
		registerList(r, client, "comments", dataaccess.QueryComments)
		registerList(r, client, "refresh-tokens", dataaccess.QueryRefreshTokens)
		registerList(r, client, "post-interactions", dataaccess.QueryPostInteractions)
	}
}

func registerList[T any](
	r chi.Router,
	client *ent.Client,
	resource string,
	load func(context.Context, *ent.Client) ([]T, error),
) {
	r.Get("/"+resource, handlers.List(client, resource, load))
}
