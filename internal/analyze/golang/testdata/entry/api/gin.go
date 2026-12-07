package api

import (
	"path"

	"github.com/gin-gonic/gin"
)

const uriAdmin = "/admin"

// GinRouter registers gin endpoints.
func GinRouter(base, method string) *gin.Engine {
	r := gin.Default()
	r.GET("/users/:id", ginGetUser)
	r.GET("/me", ginRequireLogin, ginGetMe)
	r.Handle("PUT", "/items/:id", ginPutItem)
	r.Handle(method, "/dynamic", ginPutItem)
	r.Match([]string{"GET", "POST"}, "/search", ginSearch)
	r.Any("/proxy/*path", ginProxy)
	api := r.Group("/api")
	v1 := api.Group("/v1")
	v1.GET("/users", ginListUsers)
	v1.GET("", ginListUsers)
	r.GET("version", ginGetMe)
	api.Group("").GET("current/user", ginGetMe)
	r.OPTIONS("/*any")
	r.Group(base).GET("/x", ginGetMe)
	r.GET(path.Join(uriAdmin, "/lists"), ginSearch)
	r.GET(path.Join(base, "/skipped"), ginSearch)
	r.Static("/assets", "./public")
	r.StaticFile("/favicon.ico", "./public/favicon.ico")
	return r
}

func ginGetUser(c *gin.Context)      {}
func ginGetMe(c *gin.Context)        {}
func ginRequireLogin(c *gin.Context) {}
func ginPutItem(c *gin.Context)      {}
func ginSearch(c *gin.Context)       {}
func ginProxy(c *gin.Context)        {}
func ginListUsers(c *gin.Context)    {}
