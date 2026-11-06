package main

import (
	"net/http"
	_ "net/http/pprof"
)

func serve(h http.Handler) error {
	srv := &http.Server{Addr: ":80", Handler: h}
	return srv.ListenAndServe()
}

func main() { serve(http.NewServeMux()) }
