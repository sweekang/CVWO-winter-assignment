package handlers

import (
	"context"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	"github.com/CVWO/sample-go-app/internal/dataaccess"
	"github.com/CVWO/sample-go-app/internal/database/ent"
	"github.com/CVWO/sample-go-app/internal/models"
	"github.com/CVWO/sample-go-app/internal/posts"
	"github.com/google/uuid"
)

func GetPostVote(client *ent.Client) http.HandlerFunc {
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
		vote, err := service.GetVote(r.Context(), principal, postID)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		response, err := loadPostVoteResponse(r.Context(), client, postID, vote)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, response, "Successfully retrieved vote")
	}
}

func SetPostVote(client *ent.Client) http.HandlerFunc {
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
		var request *models.SetPostVoteRequest
		canDecode := api.ReadJSON(w, r, &request)
		if !canDecode {
			return
		}
		if request == nil {
			api.WriteError(w, http.StatusBadRequest, "Body must contain a vote object")
			return
		}
		err := service.SetVote(r.Context(), principal, postID, *request)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		response, err := loadPostVoteResponse(r.Context(), client, postID, *request.Vote)
		if err != nil {
			writePostError(w, r, err)
			return
		}
		api.WriteResponse(w, http.StatusOK, response, "Successfully set vote")
	}
}

func loadPostVoteResponse(ctx context.Context, client *ent.Client, postID uuid.UUID, vote int16) (models.PostVoteResponse, error) {
	scores, err := dataaccess.QueryPostScores(ctx, client, postID)
	if err != nil {
		return models.PostVoteResponse{}, err
	}
	return models.PostVoteResponse{PostID: postID, Vote: vote, Score: scores[postID]}, nil
}
