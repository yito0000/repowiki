package api

import (
	"net/http"

	"github.com/gorilla/mux"
)

// StripMounts mounts sub-muxes under a prefix with http.StripPrefix (#35).
func StripMounts() {
	r := mux.NewRouter()
	r.PathPrefix("/legacy/").Handler(http.StripPrefix("/legacy", legacyMux()))

	std := http.NewServeMux()
	std.Handle("/v1/", http.StripPrefix("/v1", v1Mux()))
}

func legacyMux() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/orders", legacyOrders)
	m.HandleFunc("GET /items/{id}", legacyItem)
	return m
}

func v1Mux() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/users", v1Users)
	return m
}

func legacyOrders(w http.ResponseWriter, r *http.Request) {}
func legacyItem(w http.ResponseWriter, r *http.Request)   {}
func v1Users(w http.ResponseWriter, r *http.Request)      {}
