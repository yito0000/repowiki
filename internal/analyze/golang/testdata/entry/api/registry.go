package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-chi/chi/v5"
)

// GinRegistry passes groups to registration functions and wraps handlers.
func GinRegistry() *gin.Engine {
	r := gin.New()
	registerUsers(r.Group("/users"))
	registerCRUD(r.Group("/a"))
	registerCRUD(r.Group("/b"))
	api := r.Group("/api")
	registerNested(api)
	pm := permit
	r.GET("/api/lists/:id", pm(hasID(ginListUsers), "lists:get"))
	r.GET("/login", loginHandler())
	r.GET("/either", pick(ginGetMe, ginGetUser))
	return r
}

func registerUsers(g *gin.RouterGroup) { g.GET("/:id", ginGetUser) }

func registerCRUD(g *gin.RouterGroup) { g.GET("/", ginSearch) }

// registerNested は、引数で受けたルータの Group をさらに別の関数に渡す（二段め）。
func registerNested(g *gin.RouterGroup) {
	g.GET("/nested", ginGetMe)
	registerDeep(g.Group("/v2"))
}

func registerDeep(g *gin.RouterGroup) { g.GET("/deep", ginGetMe) }

func permit(h gin.HandlerFunc, perm string) gin.HandlerFunc { return h }
func hasID(h gin.HandlerFunc) gin.HandlerFunc                { return h }
func loginHandler() gin.HandlerFunc                          { return ginGetMe }
func pick(a, b gin.HandlerFunc) gin.HandlerFunc              { return a }

// ChiArgs passes a chi router with a prefix to a registration function.
func ChiArgs() http.Handler {
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		registerChi(r)
	})
	return r
}

func registerChi(r chi.Router) { r.Get("/ping", health) }

// NetWrapped registers a net/http handler wrapped by middleware.
func NetWrapped() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/wrapped", auth(http.HandlerFunc(health)))
	return mux
}

func auth(h http.Handler) http.Handler { return h }

// plug は、インターフェースを通してだけ呼ばれる登録関数を持つ。呼び出し元が静的に見つからない。
type plug struct{}

func (plug) RegisterWebhook(g *gin.RouterGroup) { g.GET("/echo", ginGetMe) }
