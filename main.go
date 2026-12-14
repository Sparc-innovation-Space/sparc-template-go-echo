// A minimal Echo (v5) web app for SPARC Cloud: /healthz for the platform, / for a page.
package main

import (
	"os"

	"github.com/labstack/echo/v5"
)

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Go + Echo on SPARC Cloud</title></head>
<body><h1>Hello from Go and Echo</h1><p>Edit main.go, commit, and push to deploy.</p></body></html>`

func main() {
	e := echo.New()
	e.GET("/healthz", func(c *echo.Context) error { return c.String(200, "ok") })
	e.GET("/", func(c *echo.Context) error { return c.HTML(200, page) })

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := e.Start(":" + port); err != nil {
		e.Logger.Error(err.Error())
		os.Exit(1)
	}
}
