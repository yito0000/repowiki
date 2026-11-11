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
	r.Mount("/v2", v2Router())
	return r
}

// v2Router の中でさらに Mount する（Mount が二段になる）。
func v2Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/ping", health)
	r.Mount("/users", usersRouter())
	return r
}

func usersRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/list", health)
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
