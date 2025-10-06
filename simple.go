package main

import (
	"flag"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/pkg/browser"
)

func main() {
	useMock := flag.Bool("mock", false, "use mocked data")
	flag.Parse()

	e := echo.New()

	e.GET("/api/data", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"temperature": 22.5,
			"humidity":    50.0,
			"pm2.5":       12.7,
			"time":        time.Now().Format(time.RFC3339),
			"status":      "mock data",
			"mock":        *useMock,
		})
	})

	e.GET("/", func(c echo.Context) error {
		return c.HTML(http.StatusOK, `
            <html>
                <head><title>URUS PM Interface</title></head>
                <body>
                    <h1>URUS PM Interface</h1>
                    <p>Mock mode: `+strconv.FormatBool(*useMock)+`</p>
                    <p>Use <a href="/api/data">/api/data</a> to get data.</p>
                </body>
            </html>
        `)
	})

	port := "8080"
	url := "http://localhost:" + port

	log.Printf("Starting server on %s", url)

	// Автооткрытие браузера
	go func() {
		time.Sleep(100 * time.Millisecond)
		browser.OpenURL(url)
	}()

	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
