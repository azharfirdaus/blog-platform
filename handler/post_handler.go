package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/azharfirdaus/blog-platform/dao"
	"github.com/azharfirdaus/blog-platform/handler/request"
	"github.com/azharfirdaus/blog-platform/model"
)

type PostHandler struct {
	UserRepo    dao.UserRepository
	PostRepo    dao.PostRepository
	CommentRepo dao.CommentRepository
	size        int
	page        int
}

func NewPostHandler(userRepo dao.UserRepository, postRepo dao.PostRepository,
	commentRepo dao.CommentRepository) *PostHandler {
	return &PostHandler{
		UserRepo:    userRepo,
		PostRepo:    postRepo,
		CommentRepo: commentRepo,
		size:        10,
		page:        1,
	}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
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

	ctxUserID := r.Context().Value("userID")
	userID, ok := ctxUserID.(int64)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized or invalid userID in context"}`))
		return
	}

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

func (h *PostHandler) GetPostsByAuthorID(w http.ResponseWriter, r *http.Request) {
	ctxUserID := r.Context().Value("userID")
	userID, ok := ctxUserID.(int64)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized or invalid userID in context"}`))
		return
	}

	q := r.URL.Query()
	if s := q.Get("size"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			h.size = n
		}
	}
	if p := q.Get("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			h.page = n
		}
	}

	posts, err := h.PostRepo.GetByAuthorID(int(userID), h.size, (h.page-1)*h.size)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"failed to fetch posts"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"posts": posts,
	})
}

func (h *PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	const prefix = "/posts/"
	if len(r.URL.Path) <= len(prefix) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"missing id in path"}`))
		return
	}
	idStr := r.URL.Path[len(prefix):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid id in path"}`))
		return
	}

	ctxUserID := r.Context().Value("userID")
	userID, ok := ctxUserID.(int64)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized or invalid userID in context"}`))
		return
	}

	post, err := h.PostRepo.GetByID(id, int(userID))
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"post not found"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"post": post,
	})
}

func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	// Extract id from path
	const prefix = "/posts/"
	if len(r.URL.Path) <= len(prefix) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"missing id in path"}`))
		return
	}
	idStr := r.URL.Path[len(prefix):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid id in path"}`))
		return
	}

	ctxUserID := r.Context().Value("userID")
	userID, ok := ctxUserID.(int64)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized or invalid userID in context"}`))
		return
	}

	var req request.CreatePostRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid request body"}`))
		return
	}

	if req.Title == "" || req.Content == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"title and content are required"}`))
		return
	}

	post := &model.Post{
		ID:       id,
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: int(userID),
	}

	err = h.PostRepo.Update(post)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"failed to update post"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "post updated",
	})
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	// Extract id from path
	const prefix = "/posts/"
	if len(r.URL.Path) <= len(prefix) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"missing id in path"}`))
		return
	}
	idStr := r.URL.Path[len(prefix):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"invalid id in path"}`))
		return
	}

	ctxUserID := r.Context().Value("userID")
	userID, ok := ctxUserID.(int64)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized or invalid userID in context"}`))
		return
	}

	err = h.PostRepo.Delete(id, int(userID))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"failed to delete post"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "post deleted",
	})
}
