// Package chi is a stub of the chi router for tests.
package chi

import "net/http"

type Router interface {
	http.Handler
	Get(pattern string, h http.HandlerFunc)
	Post(pattern string, h http.HandlerFunc)
	Handle(pattern string, h http.Handler)
	Route(pattern string, fn func(r Router)) Router
	Mount(pattern string, h http.Handler)
}

type Mux struct{}

func NewRouter() *Mux { return &Mux{} }

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {}
func (m *Mux) Get(pattern string, h http.HandlerFunc)           {}
func (m *Mux) Post(pattern string, h http.HandlerFunc)          {}
func (m *Mux) Handle(pattern string, h http.Handler)            {}
func (m *Mux) Route(pattern string, fn func(r Router)) Router   { fn(m); return m }
func (m *Mux) Mount(pattern string, h http.Handler)             {}
