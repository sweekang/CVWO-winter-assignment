package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/CVWO/sample-go-app/internal/topics"
)

func ListTopics(client *ent.Client) http.HandlerFunc {
	load := func(ctx context.Context, client *ent.Client) ([]models.TopicResponse, error) {
		rows, err := dataaccess.QueryTopics(ctx, client)
		if err != nil {
			return nil, err
		}
		result := make([]models.TopicResponse, 0, len(rows))
		for _, row := range rows {
			result = append(result, toTopicResponse(row))
		}
		return result, nil
	}
	return List(client, "topics", load)
}

func GetTopic(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		topicID, ok := resourceIDFromRequest(w, r, "topic")
		if !ok {
			return
		}
		row, err := dataaccess.GetTopicByID(r.Context(), client, topicID)
		if err != nil {
			writeTopicError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, toTopicResponse(row), "Successfully retrieved topic")
	}
}

func CreateTopic(client *ent.Client) http.HandlerFunc {
	service := topics.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		var request *models.CreateTopicRequest
		canDecode := api.ReadJSON(w, r, &request)
		if !canDecode {
			return
		}
		if request == nil {
			api.WriteError(w, http.StatusBadRequest, "Body must contain a topic object")
			return
		}
		created, err := service.CreateTopic(r.Context(), principal, *request)
		if err != nil {
			writeTopicError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusCreated, toTopicResponse(created), "Successfully created topic")
	}
}

func UpdateTopic(client *ent.Client) http.HandlerFunc {
	service := topics.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		topicID, ok := resourceIDFromRequest(w, r, "topic")
		if !ok {
			return
		}
		var request *models.UpdateTopicRequest
		canDecode := api.ReadJSON(w, r, &request)
		if !canDecode {
			return
		}
		if request == nil {
			api.WriteError(w, http.StatusBadRequest, "Body must contain a topic object")
			return
		}
		updated, err := service.UpdateTopic(r.Context(), principal, topicID, *request)
		if err != nil {
			writeTopicError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, toTopicResponse(updated), "Successfully updated topic")
	}
}

func DeleteTopic(client *ent.Client) http.HandlerFunc {
	service := topics.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		topicID, ok := resourceIDFromRequest(w, r, "topic")
		if !ok {
			return
		}
		err := service.DeleteTopic(r.Context(), principal, topicID)
		if err != nil {
			writeTopicError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, nil, "Successfully deleted topic")
	}
}

func writeTopicError(w http.ResponseWriter, r *http.Request, err error) {
	var validationErr *models.ValidationError
	switch {
	case errors.As(err, &validationErr):
		api.WriteError(w, http.StatusBadRequest, validationErr.Error())
	case ent.IsNotFound(err):
		api.WriteError(w, http.StatusNotFound, "Topic not found")
	case errors.Is(err, topics.ErrNameTaken):
		api.WriteError(w, http.StatusConflict, "Topic name is already in use")
	case errors.Is(err, topics.ErrForbidden):
		api.WriteError(w, http.StatusForbidden, "You are not allowed to modify this topic")
	case errors.Is(err, topics.ErrOwnershipNotImplemented):
		api.WriteError(w, http.StatusNotImplemented, "Topic ownership checks are not implemented")
	case errors.Is(err, topics.ErrDeletionNotImplemented):
		api.WriteError(w, http.StatusNotImplemented, "Topic soft deletion is not implemented")
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		api.WriteError(w, http.StatusInternalServerError, "Unable to process topic request")
	}
}

func toTopicResponse(row models.Topic) models.TopicResponse {
	return models.TopicResponse{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		CreatedBy:   row.CreatedBy,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}
