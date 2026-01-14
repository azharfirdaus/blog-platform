package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/azharfirdaus/blog-platform/util"
	"github.com/golang-jwt/jwt/v5"
)

type JWTHandler struct {
	jwtSecret string
}

func NewJWTHandler(jwtSecret string) *JWTHandler {
	return &JWTHandler{
		jwtSecret: jwtSecret,
	}
}

func (h *JWTHandler) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"error":"missing token"}`))
			return
		}

		parts := strings.Split(auth, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"error":"invalid token format"}`))
			return
		}

		tokenStr := parts[1]

		token, err := jwt.ParseWithClaims(tokenStr,
			&util.JWTClaims{},
			func(token *jwt.Token) (interface{}, error) {
				return h.jwtSecret, nil
			},
		)

		if err != nil || !token.Valid {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"error":"invalid or expired token"}`))
			return
		}

		claims := token.Claims.(*util.JWTClaims)
		ctx := context.WithValue(r.Context(), "userID", claims.UserID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
