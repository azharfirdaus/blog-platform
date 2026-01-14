package handler

import (
	"net/http"
)

type PostValidationHandler struct{}

func NewPostValidationHandler() *PostValidationHandler {
	return &PostValidationHandler{}
}

func (h *PostValidationHandler) Validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte(`{"error":"method not allowed"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

type GetValidationHandler struct{}

func NewGetValidationHandler() *GetValidationHandler {
	return &GetValidationHandler{}
}

func (h *GetValidationHandler) Validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte(`{"error":"method not allowed"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

type PutValidationHandler struct{}

func NewPutValidationHandler() *PutValidationHandler {
	return &PutValidationHandler{}
}

func (h *PutValidationHandler) Validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte(`{"error":"method not allowed"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

type DeleteValidationHandler struct{}

func NewDeleteValidationHandler() *DeleteValidationHandler {
	return &DeleteValidationHandler{}
}

func (h *DeleteValidationHandler) Validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			w.WriteHeader(http.StatusMethodNotAllowed)
			w.Write([]byte(`{"error":"method not allowed"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
