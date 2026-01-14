package handler

import (
	"encoding/json"
	"net/http"

	"github.com/azharfirdaus/blog-platform/dao"
	"github.com/azharfirdaus/blog-platform/handler/request"
	"github.com/azharfirdaus/blog-platform/model"
)

type PostHandler struct {
	UserRepo    dao.UserRepository
	PostRepo    dao.PostRepository
	CommentRepo dao.CommentRepository
}

func NewPostHandler(userRepo dao.UserRepository, postRepo dao.PostRepository,
	commentRepo dao.CommentRepository) *PostHandler {
	return &PostHandler{
		UserRepo:    userRepo,
		PostRepo:    postRepo,
		CommentRepo: commentRepo,
	}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"method not allowed"}`))
		return
	}

	var req request.CreatePostRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"invalid request body"}`))
		return
	}

	if req.Title == "" || req.Content == "" {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"title and content are required"}`))
		return
	}

	userID := int64(1)

	post := &model.Post{
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: int(userID),
	}

	err := h.PostRepo.Create(post)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"failed to create post"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "post created",
	})
}

func (*PostHandler) GetMyPosts(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"posts": []any{},
	})
}

func (*PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"post": nil,
	})
}

func (*PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "post updated",
	})
}

func (*PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "post deleted",
	})
}
