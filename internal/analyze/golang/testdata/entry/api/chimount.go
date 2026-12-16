package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// ChiMountMux mounts a ServeMux with chi's Mount, which keeps the full URL path.
func ChiMountMux() http.Handler {
	r := chi.NewRouter()
	r.Mount("/std", stdMux())
	return r
}

func stdMux() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("/std/report", health)
	return m
}
