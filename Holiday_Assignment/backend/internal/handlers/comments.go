package handlers

import (
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/database/ent"
)

func ListPostComments(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Require a visible post and topic; build the tree with deleted placeholders.
		// Hide deleted leaves while preserving replies under deleted ancestors.
		// Return CommentResponse trees with empty replies as []; redact deleted content.
		api.WriteError(w, http.StatusNotImplemented, "Post comment listing is not implemented")
	}
}

func CreateComment(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle POST with CreateCommentRequest; validate content and visibility.
		// Derive the author from the principal and return CommentResponse on success.
		// Requires RequireAuth. A reply's parent must belong to the same post.
		api.WriteError(w, http.StatusNotImplemented, "Comment creation is not implemented")
	}
}

func UpdateComment(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle PUT with UpdateCommentRequest; require ownership and visibility.
		// Validate content before saving.
		// Requires RequireAuth. Set updated_at when saving the changes.
		api.WriteError(w, http.StatusNotImplemented, "Comment update is not implemented")
	}
}

func DeleteComment(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle PUT; require visibility and the owner or superadmin.
		// Record deleted_at and deleted_by together.
		// Requires RequireAuth. Preserve replies when soft-deleting the comment.
		api.WriteError(w, http.StatusNotImplemented, "Comment deletion is not implemented")
	}
}
