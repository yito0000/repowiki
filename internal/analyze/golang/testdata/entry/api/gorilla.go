package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

// Gorilla returns a gorilla/mux router.
func Gorilla() *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/users", health).Methods("GET", "POST")
	s := r.PathPrefix("/api").Subrouter()
	s.HandleFunc("/v1", health)
	return r
}

type fileHandler struct{}

func (fileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {}

// GorillaRoutes registers handlers on gorilla/mux routes.
func GorillaRoutes(base string) *mux.Router {
	r := mux.NewRouter()
	r.PathPrefix("/static/").Handler(fileHandler{})
	r.PathPrefix("/assets").Handler(fileHandler{})
	r.Methods("POST").Path("/orders").HandlerFunc(health)
	r.HandleFunc("/ping", health).Name("ping").Methods("GET")
	files := r.PathPrefix("/files").Subrouter()
	get := files.Methods(http.MethodGet).Subrouter()
	get.PathPrefix("/").Handler(fileHandler{})
	get.HandleFunc("/conflict", health).Methods("POST")
	get.HandleFunc("/list", health)
	docs := r.PathPrefix("/docs/").Methods("HEAD")
	docs.Handler(fileHandler{})
	r.Host("example.com").Path("/hosted").Handler(fileHandler{})
	r.PathPrefix("/inline").Subrouter().HandleFunc("/x", health)
	r.Methods("PUT").Handler(fileHandler{})
	r.PathPrefix(base).Handler(fileHandler{})
	return r
}
