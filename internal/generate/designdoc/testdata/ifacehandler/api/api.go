// Package api は、実装が二つあるインターフェースのメソッドをハンドラに登録する（Issue #69）。
package api

import (
	"net/http"

	"example.com/ifaceshop/order"
)

// Orders は注文のハンドラ。実装はメモリと SQL の二つある。
type Orders interface {
	List(w http.ResponseWriter, r *http.Request)
}

type memOrders struct{}

func (memOrders) List(w http.ResponseWriter, r *http.Request) { _ = order.Check(order.Order{Qty: 1}) }

type sqlOrders struct{}

func (sqlOrders) List(w http.ResponseWriter, r *http.Request) { _ = order.Check(order.Order{Qty: 2}) }

// New は設定に応じて実装を選ぶ。
func New(sql bool) Orders {
	if sql {
		return sqlOrders{}
	}
	return memOrders{}
}

// Routes は注文のエンドポイントを登録する。
func Routes(mux *http.ServeMux, o Orders) {
	mux.HandleFunc("GET /orders", o.List)
}
