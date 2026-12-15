// Package legacy serves the old API under /legacy/.
package legacy

import "net/http"

// Handler returns the handler of the old API.
func Handler() http.Handler {
	m := http.NewServeMux()
	// #35: main strips /legacy with http.StripPrefix, so design/api.md lists this as /legacy/orders.
	m.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusGone) })
	return m
}
