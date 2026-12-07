package api

import "github.com/labstack/echo/v4"

type echoUsers struct{}

func (h *echoUsers) CreateUser(c echo.Context) error { return nil }

// EchoRouter registers echo v4 endpoints.
func EchoRouter(h *echoUsers) *echo.Echo {
	e := echo.New()
	e.POST("/users", h.CreateUser)
	e.GET("/me", echoGetMe, echoRequireLogin)
	e.Add("PATCH", "/users/:id", echoPatch)
	e.Group("/admin").DELETE("/users/:id", echoDelete)
	e.Any("/proxy/*", echoProxy)
	e.File("/favicon.ico", "static/favicon.ico")
	e.Static("/static/", "public")
	return e
}

func echoGetMe(c echo.Context) error  { return nil }
func echoPatch(c echo.Context) error  { return nil }
func echoDelete(c echo.Context) error { return nil }
func echoProxy(c echo.Context) error  { return nil }

func echoRequireLogin(next echo.HandlerFunc) echo.HandlerFunc { return next }
