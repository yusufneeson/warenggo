package main

import (
	"context"
	"encoding/json"
	"net/http"
)

type AuthMiddleware struct {
	store *UserStore
}

type contextKey string

const userIDKey contextKey = "user_id"

func NewAuthMiddleware(store *UserStore) *AuthMiddleware {
	return &AuthMiddleware{store: store}
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		uid, err := m.store.Verify(r.Context(), token)

		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]any{
				"success": false,
				"msg":     "Invalid token",
			})

			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, uid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
