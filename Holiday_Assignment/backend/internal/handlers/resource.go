package handlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Routes name UUID parameters topicID, postID, etc.
func resourceIDFromRequest(w http.ResponseWriter, r *http.Request, resource string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, resource+"ID"))
	if err != nil {
		api.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Invalid %s ID", resource))
		return uuid.Nil, false
	}
	return id, true
}

// RequireAuth called before this to supply the identity.
func principalFromRequest(w http.ResponseWriter, r *http.Request) (auth.Principal, bool) {
	principal, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		log.Printf("%s %s: authenticated principal missing from context", r.Method, r.URL.Path)
		api.WriteError(w, http.StatusInternalServerError, "Unable to authenticate user")
		return auth.Principal{}, false
	}
	return principal, true
}
