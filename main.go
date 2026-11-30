package main

import (
	"fmt"
	"log"
	"net/http"
)

func apiHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Add("Accept", "application/json")

	// w.Write([]byte(`{"hai": "hai" }`))
	fmt.Fprintf(w, `{"hello" : "Hello from %s"}`, r.URL.Path[1:])
}

type WarenggoServer struct {
	router map[string]http.HandlerFunc
}

func newWarenggoServer() *WarenggoServer {
	return &WarenggoServer{router: make(map[string]http.HandlerFunc)}
}

func (was *WarenggoServer) HandlerFunc(p string, f http.HandlerFunc) {
	was.router[p] = f
}

func (was *WarenggoServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Println("New WarenggoServer")

	fmt.Println("URL PATH", r.URL.Path)
	fmt.Println("Request URI", r.RequestURI)

	if fn, ok := was.router[r.URL.Path]; ok {
		fn(w, r)
		return
	}

	http.NotFound(w, r)
}

// -- old style --

// func (ms *WarenggoServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
// 	fmt.Println("RequestURI", r.RequestURI)
//
// 	var h http.Handler
//
// 	switch r.RequestURI {
// 	case "/hello":
// 		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 			fmt.Fprintf(w, "Hello from WarenggoServer")
// 		})
// 	case "/api":
// 		h = http.HandlerFunc(apiHandler)
// 	case "/doPanic":
// 		h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 			panic("Panic deh")
// 		})
// 	default:
// 		h = http.NotFoundHandler()
// 	}
//
// 	h.ServeHTTP(w, r)
// }

func main() {

	// -- use DefaultServeMux --
	// 	http.HandleFunc("/api", apiHandler)
	// 	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
	// 		fmt.Fprintf(w, "Hello %s\n", r.Host)
	// 	})
	//
	// 	log.Fatal(http.ListenAndServe(":8000", nil))
	//

	// -- set manual ServeMux --
	// mux := &http.ServeMux{}
	// mux.HandleFunc("/api", apiHandler)
	// log.Fatal(http.ListenAndServe(":8000", mux))
	//

	// ws := &WarenggoServer{}

	was := newWarenggoServer()
	was.HandlerFunc("/api", apiHandler)
	log.Fatal(http.ListenAndServe(":8000", was))
}
