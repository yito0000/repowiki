package api

import "github.com/gorilla/mux"

// Gorilla returns a gorilla/mux router.
func Gorilla() *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/users", health).Methods("GET", "POST")
	s := r.PathPrefix("/api").Subrouter()
	s.HandleFunc("/v1", health)
	return r
}
