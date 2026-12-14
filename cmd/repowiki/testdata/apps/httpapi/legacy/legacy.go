// Package legacy serves the old API under /legacy/.
package legacy

import "net/http"

// Handler returns the handler of the old API.
func Handler() http.Handler {
	m := http.NewServeMux()
	// #35 (open): served at /legacy/orders, but design/api.md lists it as /orders today.
	m.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusGone) })
	return m
}
