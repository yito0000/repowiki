package api

import "net/http"

type callRecorder struct{}

func (*callRecorder) Call(receiver any, method string, args ...any) {}

// FakeHandler is a hand-written mock of http.Handler.
type FakeHandler struct{ ctrl *callRecorder }

func (m *FakeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.ctrl.Call(m, "ServeHTTP", w, r)
}

type unlistedRouter struct{}

func (*unlistedRouter) Handler(method, path string, h http.Handler) {}
func (*unlistedRouter) Handle(path string, h http.Handler)          {}

// Unlisted registers handlers on a router that is not in the definition table.
func Unlisted(h http.Handler) {
	r := &unlistedRouter{}
	r.Handler("GET", "/reports", h)
	r.Handle("/plain", h)
}
