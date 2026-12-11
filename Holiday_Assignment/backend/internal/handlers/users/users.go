package users

import (
	"log"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
)

type Handler struct {
	client *ent.Client
}

func New(client *ent.Client) *Handler {
	return &Handler{client: client}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	// The request context cancels database work if the client disconnects.
	users, err := dataaccess.ListUsers(r.Context(), h.client)
	if err != nil {
		log.Printf("GET /users: %v", err)
		api.WriteError(w, http.StatusInternalServerError, "Unable to retrieve users")
		return
	}

	api.WriteResponse(w, http.StatusOK, users, "Successfully listed users")
}
