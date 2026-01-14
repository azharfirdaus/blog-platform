package handler

import (
	"encoding/json"
	"net/http"

	"github.com/azharfirdaus/blog-platform/dao"
)

type CommentHandler struct {
	UserRepo    dao.UserRepository
	PostRepo    dao.PostRepository
	CommentRepo dao.CommentRepository
}

func NewCommentHandler(userRepo dao.UserRepository, postRepo dao.PostRepository,
	commentRepo dao.CommentRepository) *CommentHandler {
	return &CommentHandler{
		UserRepo:    userRepo,
		PostRepo:    postRepo,
		CommentRepo: commentRepo,
	}
}

func (*CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "comment created",
	})
}

func (*CommentHandler) GetCommentsByPostID(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"comments": []any{},
	})
}
