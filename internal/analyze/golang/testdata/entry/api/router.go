// Package api builds the HTTP routers.
package api

import "net/http"

// NewRouter returns the router of the API server.
func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", getOrder)
	mux.Handle("/orders", &ordersHandler{})
	mux.HandleFunc("/items", items)
	mux.HandleFunc("/healthz", health)
	mux.Handle("/static/", http.FileServer(http.Dir(".")))
	other := http.NewServeMux()
	other.HandleFunc("/healthz", health)
	return mux
}

func getOrder(w http.ResponseWriter, r *http.Request) {}

func health(w http.ResponseWriter, r *http.Request) {}

type ordersHandler struct{}

func (h *ordersHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listOrders(w)
	case "POST":
		createOrder(w)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func listOrders(w http.ResponseWriter)  {}
func createOrder(w http.ResponseWriter) {}

func items(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPut {
		putItem()
	} else if r.Method == "DELETE" {
		deleteItem()
	} else {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func putItem()    {}
func deleteItem() {}
