package main

import (
	"log"
	"net/http"
)

func main() {

	userStore := NewUserStore()
	userHandler := NewUserHandler(userStore)

	mux := http.NewServeMux()
	registerRoutes(mux, userHandler)

	if err := http.ListenAndServe(":8000", mux); err != nil {
		log.Fatal(err)
	}
}
