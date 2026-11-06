// Command admin serves the admin pages.
package main

import (
	"net/http"
	"os"

	"github.com/example/lib"
)

func main() {
	_ = lib.Hello()
	_ = os.Getenv("PORT")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	http.ListenAndServe(":9090", mux)
}

func healthz(w http.ResponseWriter, r *http.Request) {}
