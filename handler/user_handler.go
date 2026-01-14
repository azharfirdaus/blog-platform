package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/azharfirdaus/blog-platform/dao"
	"github.com/azharfirdaus/blog-platform/handler/request"
	"github.com/azharfirdaus/blog-platform/model"
	"github.com/azharfirdaus/blog-platform/util"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	jwtSecret   string
	UserRepo    dao.UserRepository
	PostRepo    dao.PostRepository
	CommentRepo dao.CommentRepository
}

func NewUserHandler(jwtSecret string, userRepo dao.UserRepository, postRepo dao.PostRepository,
	commentRepo dao.CommentRepository) *UserHandler {
	return &UserHandler{
		UserRepo:    userRepo,
		PostRepo:    postRepo,
		CommentRepo: commentRepo,
	}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req request.RegisterRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// basic validation
	if req.Email == "" || req.Password == "" || req.Name == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}

	hashed, err := util.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "failed to process password", http.StatusInternalServerError)
		return
	}

	user := &model.User{
		Email:        req.Email,
		PasswordHash: hashed,
		Name:         req.Name,
	}

	if err := h.UserRepo.Create(user); err != nil {
		http.Error(w, "failed to register user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message":"registered successfully"}`))
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"method not allowed"}`))
		return
	}

	var req request.LoginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"invalid request body"}`))
		return
	}

	if req.Email == "" || req.Password == "" {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"email and password required"}`))
		return
	}

	user, err := h.UserRepo.GetByEmail(req.Email)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"invalid credentials"}`))
		return
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	); err != nil {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"invalid credentials"}`))
		return
	}

	claims := util.JWTClaims{
		UserID: int64(user.ID),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"error":"failed to generate token"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`{"token":"%s"}`, signedToken)))
}

func (*UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "user logged out",
	})
}
