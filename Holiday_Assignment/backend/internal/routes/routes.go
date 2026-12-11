package routes

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/handlers/users"
	"github.com/go-chi/chi/v5"
)

func GetRoutes(client *ent.Client) func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/users", func(w http.ResponseWriter, req *http.Request) {
			response, err := users.HandleList(w, req, client)
			if err != nil {
				log.Printf("GET /users: %v", err)
				http.Error(w, "Unable to retrieve users", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(response); err != nil {
				log.Printf("encode GET /users response: %v", err)
			}
		})
	}
}
