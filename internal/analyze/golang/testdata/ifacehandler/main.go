package main

import (
	"net/http"
	"testing"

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

// fakeOne wraps testing.TB so that tests can serve it.
type fakeOne struct{ t testing.TB }

func (f fakeOne) Post(w http.ResponseWriter, r *http.Request) { f.t.Helper() }

func (fakeOne) Items(w http.ResponseWriter, r *http.Request) {}

// serveForTest serves the fake for tests.
func serveForTest(t testing.TB, mux *http.ServeMux) { setupOne(mux, fakeOne{t: t}) }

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
