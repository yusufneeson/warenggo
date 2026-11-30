package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Hello")

		fmt.Fprintf(w, "Hello %s\n", r.Host)
	})

	log.Fatal(http.ListenAndServe(":8000", nil))
}
