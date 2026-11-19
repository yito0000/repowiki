// Package api は注文の HTTP の入口。
package api

import (
	"net/http"

	"example.com/shop/deep"
	"example.com/shop/order"
)

type handler struct{ s *order.Service }

// Routes は注文のエンドポイントを登録する。
func Routes(mux *http.ServeMux, s *order.Service) {
	h := &handler{s: s}
	mux.HandleFunc("POST /orders", h.create)
	mux.HandleFunc("PUT /orders/{id}", h.update)
	mux.HandleFunc("GET /deep", h.deep)
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	if err := h.s.Create(r.Context(), order.Order{}); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	if err := h.s.Update(r.Context(), order.Order{}); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

func (h *handler) deep(w http.ResponseWriter, r *http.Request) { deep.D1() }
