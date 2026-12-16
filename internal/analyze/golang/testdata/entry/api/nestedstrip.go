package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// ChiThenStrip mounts a router with chi's Mount, and that router strips the full path with http.StripPrefix.
// chi's Mount leaves URL.Path alone, so StripPrefix is given the whole prefix.
func ChiThenStrip() http.Handler {
	r := chi.NewRouter()
	r.Mount("/api", chiThenStripInner())
	return r
}

func chiThenStripInner() http.Handler {
	r := chi.NewRouter()
	r.Handle("/v2/*", http.StripPrefix("/api/v2", chiThenStripMux()))
	return r
}

func chiThenStripMux() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/accounts", health)
	return m
}

// StripThenChi strips a prefix with http.StripPrefix, and the router behind it mounts a ServeMux with chi's Mount.
// The ServeMux sees the path with /old removed, and writes the rest in full.
func StripThenChi() {
	std := http.NewServeMux()
	std.Handle("/old/", http.StripPrefix("/old", stripThenChiInner()))
}

func stripThenChiInner() http.Handler {
	r := chi.NewRouter()
	r.Mount("/rep", stripThenChiMux())
	return r
}

func stripThenChiMux() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("/rep/daily", health)
	return m
}
