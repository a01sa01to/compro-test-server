package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/a01sa01to/compro-test-server/common"
	"github.com/a01sa01to/compro-test-server/models"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

const (
	ModeList = "list"
	ModeRun  = "run"
)

var (
	registeredRunners = make(map[string]models.RunnerRegisterRequest)
)

func registerRunner(c echo.Context) error {
	// validation
	req := new(models.RunnerRegisterRequest)
	if err := c.Bind(req); err != nil {
		return common.BadRequest(c)
	}
	if req.Language == "" || req.CompilerName == "" || req.Label == "" || req.Entrypoint == "" || req.Secret == "" {
		return common.BadRequest(c)
	}
	if req.Secret != os.Getenv(common.RegisterTokenEnvKey) {
		return common.Forbidden(c)
	}

	registeredRunners[req.CompilerName] = *req
	log.Printf("Runner Registered: %s [%s] on %s", req.Language, req.CompilerName, req.Entrypoint)

	return c.String(http.StatusCreated, req.CompilerName)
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
