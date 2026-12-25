package main

import (
	"net/http"
	"testing"

	lib "example.com/handlerlib"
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

func setupConverted(mux *http.ServeMux, h api.Converted) {
	mux.Handle("GET /converted", asHandler(h))
}
func setupAlias(mux *http.ServeMux, h api.Alias)   { mux.Handle("GET /alias", h) }
func setupShared(mux *http.ServeMux, h lib.Shared) { mux.Handle("GET /shared", h) }

// newHandler ends with a call that returns a value.
func newHandler(h api.Two) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /returned", h)
	return auth(mux)
}

func asHandler(h api.Converted) http.Handler { return h }

type generic[T any] struct {
	h api.Generic
	v T
}

func (s *generic[T]) routes(mux *http.ServeMux) { mux.Handle("GET /generic", s.h) }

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
		_ = newHandler(h)
	}
	var unused api.Two = &api.TwoUnused{}
	_ = unused.Close()
	setupEmbedded(mux, api.EmbeddedA{})
	setupEmbedded(mux, api.EmbeddedB{})
	for _, h := range []api.Same{api.SameA{}, api.SameB{}} {
		setupSame(mux, h)
	}
	setupConverted(mux, api.SameA{})
	setupConverted(mux, api.SameB{})
	setupAlias(mux, api.SameA{})
	setupAlias(mux, api.SameB{})
	setupShared(mux, api.SameA{})
	setupShared(mux, api.SameB{})
	(&generic[int]{h: api.SameA{}}).routes(mux)
	(&generic[int]{h: api.SameB{}}).routes(mux)
	setupMocked(mux, &gen.MockMocked{})
	setupExternal(mux, http.NotFoundHandler())
	_ = http.ListenAndServe(":8080", mux)
}
