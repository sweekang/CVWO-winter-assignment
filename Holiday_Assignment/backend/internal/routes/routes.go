package routes

import (
	"context"

	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/handlers"
	"github.com/CVWO/sample-go-app/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func GetRoutes(client *ent.Client, issuer *auth.TokenIssuer, cookieSecure bool) func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/auth/register", handlers.Register(client))
		r.Post("/auth/login", handlers.Login(client, issuer, cookieSecure))
		r.Post("/auth/refresh", handlers.Refresh(issuer, cookieSecure))
		r.Post("/auth/logout", handlers.Logout(issuer.Logout, cookieSecure))
		r.With(middleware.RequireAuth(client, issuer)).Get("/auth/me", handlers.Me)

		registerList(r, client, "users", dataaccess.QueryUsers)
		r.Get("/topics", handlers.ListTopics(client))
		r.Get("/topics/{topicID}", handlers.GetTopic(client))
		r.With(middleware.RequireAuth(client, issuer)).Post("/topics", handlers.CreateTopic(client))
		r.With(middleware.RequireAuth(client, issuer)).Put("/topics/{topicID}", handlers.UpdateTopic(client))
		r.With(middleware.RequireAuth(client, issuer)).Put("/topics/{topicID}/delete", handlers.DeleteTopic(client))
		r.Get("/posts", handlers.ListPosts(client))
		r.Get("/topics/{topicID}/posts", handlers.ListTopicPosts(client))
		r.Get("/posts/{postID}", handlers.GetPost(client))
		r.With(middleware.RequireAuth(client, issuer)).Post("/posts", handlers.CreatePost(client))
		r.With(middleware.RequireAuth(client, issuer)).Put("/posts/{postID}", handlers.UpdatePost(client))
		r.With(middleware.RequireAuth(client, issuer)).Put("/posts/{postID}/delete", handlers.DeletePost(client))
		r.With(middleware.RequireAuth(client, issuer)).Get("/posts/{postID}/vote", handlers.GetPostVote(client))
		r.With(middleware.RequireAuth(client, issuer)).Put("/posts/{postID}/vote", handlers.SetPostVote(client))
		r.Get("/comments", handlers.ListComments(client))
		r.Get("/posts/{postID}/comments", handlers.ListPostComments(client))
		r.With(middleware.RequireAuth(client, issuer)).Post("/comments", handlers.CreateComment(client))
		r.With(middleware.RequireAuth(client, issuer)).Put("/comments/{commentID}", handlers.UpdateComment(client))
		r.With(middleware.RequireAuth(client, issuer)).Put("/comments/{commentID}/delete", handlers.DeleteComment(client))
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
