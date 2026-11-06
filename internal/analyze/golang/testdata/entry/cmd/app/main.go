// Command app serves the API.
package main

import (
	"flag"
	"net/http"
	_ "net/http/pprof"
	"os"
	"time"

	"example.com/entry/api"
	"example.com/entry/pb"
)

var addr = flag.String("addr", ":8080", "listen address")

type orderServer struct{}

func main() {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	var timeout time.Duration
	fs.DurationVar(&timeout, "timeout", 5*time.Second, "request timeout")
	_ = os.Getenv("PORT")
	pb.RegisterOrderServiceServer(&pb.Registrar{}, &orderServer{})
	http.ListenAndServe(*addr, api.NewRouter())
}
