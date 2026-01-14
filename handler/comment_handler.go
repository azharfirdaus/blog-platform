package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/azharfirdaus/blog-platform/dao"
	"github.com/azharfirdaus/blog-platform/model"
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

func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	type CreateCommentRequest struct {
		PostID  int    `json:"post_id"`
		Author  string `json:"author"`
		Content string `json:"content"`
	}

	var req CreateCommentRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid request body"}`))
		return
	}

	if req.PostID == 0 || req.Author == "" || req.Content == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"post_id, author, and content are required"}`))
		return
	}

	comment := &model.Comment{
		PostID:  req.PostID,
		Author:  req.Author,
		Content: req.Content,
	}

	err := h.CommentRepo.Create(comment)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"failed to create comment"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "comment created",
	})
}

func (h *CommentHandler) GetCommentsByPostID(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	postIDStr := q.Get("post_id")
	if postIDStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"missing post_id parameter"}`))
		return
	}
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid post_id parameter"}`))
		return
	}

	comments, err := h.CommentRepo.GetByPostID(postID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"failed to fetch comments"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"comments": comments,
	})
}
