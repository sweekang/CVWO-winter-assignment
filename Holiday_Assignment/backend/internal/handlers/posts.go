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
	"github.com/CVWO/sample-go-app/internal/posts"
	"github.com/google/uuid"
)

func ListPosts(client *ent.Client) http.HandlerFunc {
	load := func(ctx context.Context, client *ent.Client) ([]models.PostResponse, error) {
		rows, err := dataaccess.QueryPosts(ctx, client)
		if err != nil {
			return nil, err
		}
		return loadPostResponses(ctx, client, rows...)
	}
	return List(client, "posts", load)
}

func ListTopicPosts(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		topicID, ok := resourceIDFromRequest(w, r, "topic")
		if !ok {
			return
		}
		rows, err := dataaccess.QueryPostsByTopic(r.Context(), client, topicID)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		response, err := loadPostResponses(r.Context(), client, rows...)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, response, "Successfully listed posts")
	}
}

func GetPost(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postID, ok := resourceIDFromRequest(w, r, "post")
		if !ok {
			return
		}
		row, err := dataaccess.GetPostByID(r.Context(), client, postID)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		response, err := loadPostResponses(r.Context(), client, row)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, response[0], "Successfully retrieved post")
	}
}

func CreatePost(client *ent.Client) http.HandlerFunc {
	service := posts.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		var request *models.CreatePostRequest
		canDecode := api.ReadJSON(w, r, &request)
		if !canDecode {
			return
		}
		if request == nil {
			api.WriteError(w, http.StatusBadRequest, "Body must contain a post object")
			return
		}
		created, err := service.CreatePost(r.Context(), principal, *request)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusCreated, toPostResponse(created), "Successfully created post")
	}
}

func UpdatePost(client *ent.Client) http.HandlerFunc {
	service := posts.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		postID, ok := resourceIDFromRequest(w, r, "post")
		if !ok {
			return
		}
		var request *models.UpdatePostRequest
		canDecode := api.ReadJSON(w, r, &request)
		if !canDecode {
			return
		}
		if request == nil {
			api.WriteError(w, http.StatusBadRequest, "Body must contain a post object")
			return
		}
		updated, err := service.UpdatePost(r.Context(), principal, postID, *request)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		response, err := loadPostResponses(r.Context(), client, updated)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, response[0], "Successfully updated post")
	}
}

func DeletePost(client *ent.Client) http.HandlerFunc {
	service := posts.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		postID, ok := resourceIDFromRequest(w, r, "post")
		if !ok {
			return
		}
		err := service.DeletePost(r.Context(), principal, postID)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, nil, "Successfully deleted post")
	}
}

func writePostError(w http.ResponseWriter, r *http.Request, err error) {
	var validationErr *models.ValidationError
	switch {
	case errors.As(err, &validationErr):
		api.WriteError(w, http.StatusBadRequest, validationErr.Error())
	case ent.IsNotFound(err):
		api.WriteError(w, http.StatusNotFound, "Post or topic not found")
	case errors.Is(err, posts.ErrForbidden):
		api.WriteError(w, http.StatusForbidden, "You are not allowed to modify this post")
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		api.WriteError(w, http.StatusInternalServerError, "Unable to process post request")
	}
}

func toPostResponse(row models.Post) models.PostResponse {
	return models.PostResponse{
		ID:        row.ID,
		TopicID:   row.TopicID,
		Title:     row.Title,
		Content:   row.Content,
		CreatedBy: row.CreatedBy,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func loadPostResponses(ctx context.Context, client *ent.Client, rows ...models.Post) ([]models.PostResponse, error) {
	postIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		postIDs = append(postIDs, row.ID)
	}
	scores, err := dataaccess.QueryPostScores(ctx, client, postIDs...)
	if err != nil {
		return nil, err
	}
	result := make([]models.PostResponse, 0, len(rows))
	for _, row := range rows {
		response := toPostResponse(row)
		response.Score = scores[row.ID]
		result = append(result, response)
	}
	return result, nil
}
