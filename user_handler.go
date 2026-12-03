package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
)

type UserHandler struct {
	store *UserStore
}

func NewUserHandler(store *UserStore) *UserHandler {
	return &UserHandler{store: store}
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.List(r.Context())
	if err != nil {
		http.Error(w, "Failed to load users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("Error", "err", err)
	}
}

type userRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *UserHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req userRequest
	if err := dec.Decode(&req); err != nil {
		slog.Error("Error json decode", "err", err)
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"msg":     "Failed to read JSON, error: " + err.Error(),
		})
		return
	}

	errs := map[string]any{}

	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)

	if len(name) < 3 {
		errs["name"] = "Field name is required and min length 3 character"
	}

	if _, err := mail.ParseAddress(email); err != nil {
		errs["email"] = "Email are invalid"
	}

	if len(req.Password) < 8 {
		errs["password"] = "Field password are min length 8 character"
	}

	if len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"success": false,
			"errors":  errs,
		})

		return
	}

	if err := h.store.Register(r.Context(), &User{Email: req.Email, Name: req.Name, Password: req.Password}); err != nil {
		slog.Error("Error store register", "err", err)

		if errors.Is(err, ErrEmailExists) {
			writeJSON(w, http.StatusConflict, map[string]any{
				"success": false,
				"msg":     "Email already registered",
			})

			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"msg":     "Failed to register user",
		})

		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"msg":     "User successfully register",
	})
}
