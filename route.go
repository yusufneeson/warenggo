package main

import "net/http"

func registerRoutes(mux *http.ServeMux, uh *UserHandler) {
	mux.HandleFunc("GET /api/users", uh.ListUsers)
	mux.HandleFunc("POST /api/user/register", uh.RegisterUser)
	mux.HandleFunc("POST /api/user/login", uh.LoginUser)
	mux.HandleFunc("POST /api/user/profile", uh.Profile)
}
