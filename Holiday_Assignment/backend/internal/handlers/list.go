package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/database/ent"
)

func List[T any](
	client *ent.Client,
	resource string,
	load func(context.Context, *ent.Client) ([]T, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := load(r.Context(), client)
		if err != nil {
			log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
			api.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("Unable to retrieve %s", resource))
			return
		}

		api.WriteResponse(w, http.StatusOK, rows, "Successfully listed "+resource)
	}
}
