package main

import "net/http"

func registerRoutes(mux *http.ServeMux, uh *UserHandler) {
	mux.HandleFunc("GET /api/users", uh.ListUsers)
}
