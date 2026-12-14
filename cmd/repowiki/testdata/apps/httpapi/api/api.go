// Package api implements the handlers of the order API.
package api

import (
	"encoding/json"
	"net/http"
)

// Orders handles the orders. #3: its methods are passed to the router through the interface.
type Orders interface {
	List(w http.ResponseWriter, r *http.Request)
	Create(w http.ResponseWriter, r *http.Request)
}

type orders struct{ items []string }

// NewOrders returns the handlers backed by memory.
func NewOrders() Orders { return &orders{} }

func (o *orders) List(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(o.items)
}

func (o *orders) Create(w http.ResponseWriter, r *http.Request) {
	var item string
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	o.items = append(o.items, item)
	w.WriteHeader(http.StatusCreated)
}

// Health reports that the server is up.
func Health(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
