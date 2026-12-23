package main

import (
	"net/http"
	"testing"

	"example.com/handlervalue/api"
	"example.com/handlervalue/gen"
)

type server struct{ two api.Two }

func (s *server) routes(mux *http.ServeMux) { mux.Handle("GET /field", s.two) }

func setupOne(mux *http.ServeMux, h api.One)           { mux.Handle("/one", h) }
func setupTwo(mux *http.ServeMux, h api.Two)           { mux.Handle("GET /two", h) }
func setupWrapped(mux *http.ServeMux, h api.Two)       { mux.Handle("GET /wrapped", auth(h)) }
func setupSame(mux *http.ServeMux, h api.Same)         { mux.Handle("GET /same", h) }
func setupEmbedded(mux *http.ServeMux, h api.Embedded) { mux.Handle("GET /embedded", h) }
func setupMocked(mux *http.ServeMux, h api.Mocked)     { mux.Handle("GET /mocked", h) }
func setupUncalled(mux *http.ServeMux, h api.Uncalled) { mux.Handle("GET /uncalled", h) }
func setupExternal(mux *http.ServeMux, h http.Handler) { mux.Handle("GET /external", h) }

func auth(h http.Handler) http.Handler { return h }

// fakeOne wraps testing.TB so that tests can serve it.
type fakeOne struct{ t testing.TB }

func (f fakeOne) ServeHTTP(w http.ResponseWriter, r *http.Request) { f.t.Helper() }

// serveForTest serves the fake for tests.
func serveForTest(t testing.TB, mux *http.ServeMux) { setupOne(mux, fakeOne{t: t}) }

func main() {
	mux := http.NewServeMux()
	setupOne(mux, api.NewOne())
	setupOne(mux, &gen.MockOne{})
	for _, h := range []api.Two{&api.TwoA{}, &api.TwoB{}} {
		setupTwo(mux, h)
		setupWrapped(mux, h)
		(&server{two: h}).routes(mux)
	}
	var unused api.Two = &api.TwoUnused{}
	_ = unused.Close()
	setupSame(mux, api.SameA{})
	setupSame(mux, api.SameB{})
	setupEmbedded(mux, api.EmbeddedA{})
	setupEmbedded(mux, api.EmbeddedB{})
	setupMocked(mux, &gen.MockMocked{})
	setupExternal(mux, http.NotFoundHandler())
	_ = http.ListenAndServe(":8080", mux)
}
