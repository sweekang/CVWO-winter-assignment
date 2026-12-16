package handlers

import (
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/database/ent"
)

func ListTopicPosts(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: List visible posts in an active topic; missing/deleted topics return 404.
		api.WriteError(w, http.StatusNotImplemented, "Topic post listing is not implemented")
	}
}

func GetPost(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Parse the post ID and reuse GetPostByID, including ancestor visibility.
		api.WriteError(w, http.StatusNotImplemented, "Post retrieval is not implemented")
	}
}

func CreatePost(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle POST with CreatePostRequest; validate the fields and active topic.
		// Derive the author from the principal and return PostResponse on success.
		// Requires RequireAuth.
		api.WriteError(w, http.StatusNotImplemented, "Post creation is not implemented")
	}
}

func UpdatePost(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle PUT with UpdatePostRequest; validate fields, ownership and visibility.
		// Check topic_id against the post before applying changes.
		// Requires RequireAuth. Set updated_at when saving the changes.
		api.WriteError(w, http.StatusNotImplemented, "Post update is not implemented")
	}
}

func DeletePost(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle PUT; require visibility and the owner or superadmin.
		// Record deleted_at and deleted_by together.
		// Requires RequireAuth. Comments must become unreachable after deletion.
		api.WriteError(w, http.StatusNotImplemented, "Post deletion is not implemented")
	}
}
