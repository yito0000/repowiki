package main

import (
	"net/http"

	"example.com/ifaceshop/api"
)

func main() {
	mux := http.NewServeMux()
	api.Routes(mux, api.New(false))
	http.ListenAndServe(":8080", mux)
}
