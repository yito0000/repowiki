package api

import echo5 "github.com/labstack/echo/v5"

// Echo5Router registers echo v5 endpoints.
func Echo5Router() *echo5.Echo {
	e := echo5.New()
	e.GET("/health", echo5Health)
	g := e.Group("/api")
	g.GET("/lists", echo5Lists)
	return e
}

func echo5Health(c *echo5.Context) error { return nil }
func echo5Lists(c *echo5.Context) error  { return nil }
