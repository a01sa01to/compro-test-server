package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/a01sa01to/compro-test-server/common"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

const (
	ModeList = "list"
	ModeRun  = "run"
)

func registerRunner(c echo.Context) error {
	return common.NotImplemented(c)
}

func main() {
	e := echo.New()

	e.Use(middleware.CORS())
	e.Use(middleware.ContextTimeoutWithConfig(middleware.ContextTimeoutConfig{
		Timeout: 30 * time.Second,
		ErrorHandler: func(err error, c echo.Context) error {
			return common.InternalError(c)
		},
	}))

	e.GET("/ping", func(c echo.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	e.POST("/register", registerRunner)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("shutting down the server")
		}
	}()

	<-ctx.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}
}
