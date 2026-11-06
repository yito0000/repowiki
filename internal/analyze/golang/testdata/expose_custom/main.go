package main

import (
	"net/http"
	_ "net/http/pprof"
)

func main() {
	mux := http.NewServeMux()
	srv := &http.Server{Addr: ":80", Handler: mux}
	srv.ListenAndServe()
}
