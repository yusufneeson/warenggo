package main

import (
	"encoding/json"
	"fmt"
	"net/http"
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

func (h *UserHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	defer r.Body.Close()

	w.Header().Set("Content-Type", "application/json")

	var u User
	if err := decoder.Decode(&u); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `{"success": false, "msg":"Failed to read JSON, error: %s"}`, strings.ReplaceAll(err.Error(), "\"", ""))
		return
	}

	if u.Name == "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"success": false, "msg" : "Field Name are required"}`))
		return
	} else if u.Email == "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"success": false, "msg" : "Field Email are required"}`))
		return
	} else if u.Password == "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"success": false, "msg" : "Field Password are required"}`))
		return
	}

	if err := h.store.Register(r.Context(), &u); err != nil {
		fmt.Println(err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"success": false, "msg" : "Failed to register user"}`))
		return
	}

	w.Write([]byte(`{"success": true}`))
}
