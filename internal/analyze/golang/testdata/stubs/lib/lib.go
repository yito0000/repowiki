// Package lib registers a status page and pulls in pprof.
package lib

import (
	"net/http"
	_ "net/http/pprof"
)

func init() {
	http.HandleFunc("/lib/status", status)
}

func status(w http.ResponseWriter, r *http.Request) {}

// Hello says hello.
func Hello() string { return "hello" }
