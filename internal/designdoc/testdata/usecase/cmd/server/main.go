package main

import (
	"net/http"

	"example.com/shop/api"
	"example.com/shop/order"
	"example.com/shop/store"
)

func main() {
	mux := http.NewServeMux()
	api.Routes(mux, &order.Service{Store: store.New(nil, false)})
	http.ListenAndServe(":8080", mux)
}
