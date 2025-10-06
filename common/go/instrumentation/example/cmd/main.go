package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"

	"urus.city/common/go/instrumentation/debugsrv"
	h "urus.city/common/go/instrumentation/http/echo/middleware/request"
)

func main() {
	go func() {
		d := debugsrv.New("testapp", "0.0.1", ":1234")
		d.ListenAndServe()
	}()

	e := echo.New()

	e.Logger.SetLevel(log.DEBUG)

	e.Use(h.Metrics())

	// Routes
	e.GET("/", hello)

	// Start server
	e.Logger.Fatal(e.Start(":8080"))
}

// Handler
func hello(c echo.Context) error {
	return c.String(http.StatusOK, "Hello, World!")
}
