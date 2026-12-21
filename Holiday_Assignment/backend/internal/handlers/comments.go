package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/comments"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/google/uuid"
)

func ListComments(client *ent.Client) http.HandlerFunc {
	load := func(ctx context.Context, client *ent.Client) ([]models.CommentResponse, error) {
		rows, err := dataaccess.QueryComments(ctx, client)
		if err != nil {
			return nil, err
		}
		return toCommentTree(rows), nil
	}
	return List(client, "comments", load)
}

func ListPostComments(client *ent.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		postID, ok := resourceIDFromRequest(w, r, "post")
		if !ok {
			return
		}
		rows, err := dataaccess.QueryCommentsByPost(r.Context(), client, postID)
		if err != nil {
			writeCommentError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, toCommentTree(rows), "Successfully listed comments")
	}
}

func CreateComment(client *ent.Client) http.HandlerFunc {
	service := comments.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		var request *models.CreateCommentRequest
		canDecode := api.ReadJSON(w, r, &request)
		if !canDecode {
			return
		}
		if request == nil {
			api.WriteError(w, http.StatusBadRequest, "Body must contain a comment object")
			return
		}
		created, err := service.CreateComment(r.Context(), principal, *request)
		if err != nil {
			writeCommentError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusCreated, toCommentResponse(created), "Successfully created comment")
	}
}

func UpdateComment(client *ent.Client) http.HandlerFunc {
	service := comments.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		commentID, ok := resourceIDFromRequest(w, r, "comment")
		if !ok {
			return
		}
		var request *models.UpdateCommentRequest
		canDecode := api.ReadJSON(w, r, &request)
		if !canDecode {
			return
		}
		if request == nil {
			api.WriteError(w, http.StatusBadRequest, "Body must contain a comment object")
			return
		}
		updated, err := service.UpdateComment(r.Context(), principal, commentID, *request)
		if err != nil {
			writeCommentError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, toCommentResponse(updated), "Successfully updated comment")
	}
}

func DeleteComment(client *ent.Client) http.HandlerFunc {
	service := comments.NewService(client)
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := principalFromRequest(w, r)
		if !ok {
			return
		}
		commentID, ok := resourceIDFromRequest(w, r, "comment")
		if !ok {
			return
		}
		err := service.DeleteComment(r.Context(), principal, commentID)
		if err != nil {
			writeCommentError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, nil, "Successfully deleted comment")
	}
}

func writeCommentError(w http.ResponseWriter, r *http.Request, err error) {
	var validationErr *models.ValidationError
	switch {
	case errors.As(err, &validationErr):
		api.WriteError(w, http.StatusBadRequest, validationErr.Error())
	case ent.IsNotFound(err):
		api.WriteError(w, http.StatusNotFound, "Comment, post, or topic not found")
	case errors.Is(err, comments.ErrForbidden):
		api.WriteError(w, http.StatusForbidden, "You are not allowed to modify this comment")
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		api.WriteError(w, http.StatusInternalServerError, "Unable to process comment request")
	}
}

func toCommentResponse(row models.Comment) models.CommentResponse {
	response := models.CommentResponse{
		ID:              row.ID,
		PostID:          row.PostID,
		ParentCommentID: row.ParentCommentID,
		CreatedBy:       &row.CreatedBy,
		Content:         row.Content,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		Replies:         make([]models.CommentResponse, 0),
	}
	if row.DeletedAt != nil {
		response.Deleted = true
		response.CreatedBy = nil
		response.Content = "[deleted]"
		response.UpdatedAt = nil
	}
	return response
}

// Rows arrive oldest first; grouping them preserves the order at every level.
func toCommentTree(rows []models.Comment) []models.CommentResponse {
	children := make(map[uuid.UUID][]models.Comment)
	for _, row := range rows {
		parentID := uuid.Nil
		if row.ParentCommentID != nil {
			parentID = *row.ParentCommentID
		}
		children[parentID] = append(children[parentID], row)
	}
	return buildCommentReplies(uuid.Nil, children)
}

func buildCommentReplies(parentID uuid.UUID, children map[uuid.UUID][]models.Comment) []models.CommentResponse {
	result := make([]models.CommentResponse, 0, len(children[parentID]))
	for _, row := range children[parentID] {
		// Stored replies count even when those replies are themselves deleted leaves.
		if row.DeletedAt != nil && len(children[row.ID]) == 0 {
			continue
		}
		response := toCommentResponse(row)
		response.Replies = buildCommentReplies(row.ID, children)
		result = append(result, response)
	}
	return result
}
