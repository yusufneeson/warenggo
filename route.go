package main

import (
	"net/http"
)

func registerRoutes(mux *http.ServeMux, uh *UserHandler, am *AuthMiddleware) {
	mux.HandleFunc("GET /api/users", uh.ListUsers)
	mux.HandleFunc("POST /api/user/register", uh.RegisterUser)
	mux.HandleFunc("POST /api/user/login", uh.LoginUser)
	mux.Handle("POST /api/user/profile", am.RequireAuth(http.HandlerFunc(uh.Profile)))
}
