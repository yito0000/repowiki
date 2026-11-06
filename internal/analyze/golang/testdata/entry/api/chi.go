package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// ChiRouter returns a chi router.
func ChiRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/health", health)
	r.Route("/orders", func(r chi.Router) {
		r.Get("/{id}", getOrder)
	})
	r.Mount("/admin", adminRouter())
	r.Mount("/legacy", legacyRouter())
	return r
}

func adminRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/stats", health)
	return r
}

func legacyRouter() http.Handler {
	r := innerRouter()
	r.Get("/old", health)
	return r
}

func innerRouter() *chi.Mux { return chi.NewRouter() }
