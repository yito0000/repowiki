package lib

import "net/http"

// Shared is declared in another module of the repository.
type Shared interface {
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}
