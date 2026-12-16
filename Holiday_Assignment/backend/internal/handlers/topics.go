package handlers

import (
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/database/ent"
)

func GetTopic(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Parse the topic ID and reuse GetTopicByID; missing/deleted topics return 404.
		api.WriteError(w, http.StatusNotImplemented, "Topic retrieval is not implemented")
	}
}

func CreateTopic(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle POST with CreateTopicRequest; derive the owner from the principal.
		// Validate the fields and return TopicResponse on success.
		// Requires RequireAuth. A conflicting name returns 409.
		api.WriteError(w, http.StatusNotImplemented, "Topic creation is not implemented")
	}
}

func UpdateTopic(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle PUT with UpdateTopicRequest; validate an active topic and ownership.
		// Requires RequireAuth. Set updated_at when saving the editable fields.
		api.WriteError(w, http.StatusNotImplemented, "Topic update is not implemented")
	}
}

func DeleteTopic(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Handle PUT; require the owner or superadmin and set both deletion fields.
		// Requires RequireAuth. Descendants must become unreachable after deletion.
		api.WriteError(w, http.StatusNotImplemented, "Topic deletion is not implemented")
	}
}
