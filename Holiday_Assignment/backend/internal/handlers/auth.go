package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/auth"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
)

// returns handler for registering a new user
func Register(client *ent.Client) http.HandlerFunc {
	service := auth.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		var request models.RegisterRequest
		if !api.ReadJSON(w, r, &request) {
			return
		}
		user, err := service.RegisterUser(r.Context(), request.Username, request.Password)
		if err != nil {
			var validationErr *models.ValidationError
			switch {
			case errors.As(err, &validationErr):
				api.WriteError(w, http.StatusBadRequest, validationErr.Error())
			case errors.Is(err, auth.ErrUsernameTaken):
				api.WriteError(w, http.StatusConflict, "Username is already in use")
			default:
				log.Printf("POST /auth/register: %v", err)
				api.WriteError(w, http.StatusInternalServerError, "Unable to register user")
			}
			return
		}
		api.WriteResponse(w, http.StatusCreated, user, "Successfully registered user")
	}
}
