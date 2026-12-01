package main

import (
	"net/http"

	"example.com/ifacehandler/api"
	"example.com/ifacehandler/gen"
)

func setupOne(mux *http.ServeMux, h api.One) {
	mux.HandleFunc("POST /one", h.Post)
	mux.HandleFunc("/items", h.Items)
}

func setupTwo(mux *http.ServeMux, h api.Two)       { mux.HandleFunc("POST /two", h.Post) }
func setupMocked(mux *http.ServeMux, h api.Mocked) { mux.HandleFunc("POST /mocked", h.Post) }
func setupUncalled(mux *http.ServeMux, h api.Uncalled) {
	mux.HandleFunc("POST /uncalled", h.Post)
}
func setupExternal(mux *http.ServeMux, h http.Handler) { mux.HandleFunc("/external", h.ServeHTTP) }

func main() {
	mux := http.NewServeMux()
	setupOne(mux, api.NewOne())
	setupOne(mux, &gen.MockOne{})
	setupTwo(mux, &api.TwoA{})
	setupTwo(mux, &api.TwoB{})
	setupMocked(mux, &gen.MockMocked{})
	setupExternal(mux, http.NotFoundHandler())
	_ = http.ListenAndServe(":8080", mux)
}
