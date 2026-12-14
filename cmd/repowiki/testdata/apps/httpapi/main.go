// Command httpapi serves the order API.
package main

import (
	"net/http"

	"example.com/httpapi/api"
	"example.com/httpapi/legacy"
	"github.com/gorilla/mux"
)

// routes registers the handlers of the API.
func routes(r *mux.Router, orders api.Orders) {
	r.HandleFunc("/orders", orders.List).Methods(http.MethodGet)
	r.HandleFunc("/orders", orders.Create).Methods(http.MethodPost)
	// #1: a subtree registered with PathPrefix and Handler
	r.PathPrefix("/legacy/").Handler(http.StripPrefix("/legacy", legacy.Handler()))
}

func main() {
	r := mux.NewRouter()
	routes(r, api.NewOrders())
	std := http.NewServeMux()
	std.Handle("/", r)
	std.HandleFunc("GET /healthz", api.Health)
	_ = http.ListenAndServe(":8080", std)
}
