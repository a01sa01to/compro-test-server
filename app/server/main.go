package main

import (
	"bytes"
	"context"
	"encoding/json"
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
	registeredRunners = []models.RunnerRegisterRequest{}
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

	registeredRunners = append(registeredRunners, *req)
	log.Printf("Runner Registered: %s [%s] on %s", req.Language, req.CompilerName, req.Entrypoint)

	return c.String(http.StatusCreated, req.CompilerName)
}

func apiHandler(c echo.Context) error {
	// auth
	if c.QueryParam("s") != os.Getenv(common.ApiSecretEnvKey) {
		return common.Forbidden(c)
	}

	body := new(models.Query)
	if err := c.Bind(body); err != nil {
		return common.BadRequest(c)
	}

	if body.Mode == ModeList {
		var res models.ListResponse
		for _, runner := range registeredRunners {
			res = append(res, models.ListResponseItem{
				Language:     runner.Language,
				CompilerName: runner.CompilerName,
				Label:        runner.Label,
			})
		}
		return c.JSON(http.StatusOK, res)
	}

	if body.Mode == ModeRun {
		var runner *models.RunnerRegisterRequest = nil
		for _, r := range registeredRunners {
			if r.CompilerName == body.CompilerName {
				runner = &r
				break
			}
		}
		if runner == nil {
			return common.BadRequest(c)
		}

		client := &http.Client{}
		reqBody, _ := json.Marshal(body.RunQueryRequest)
		resp, err := client.Post("http://"+runner.Entrypoint+"/run", "application/json", bytes.NewReader(reqBody))

		if err != nil {
			return c.JSON(http.StatusOK, models.RunResponse{
				Status: common.RunResultInternalError,
				Stderr: err.Error(),
			})
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return c.JSON(http.StatusOK, models.RunResponse{
				Status: common.RunResultInternalError,
				Stderr: "Runner returned status " + resp.Status,
			})
		}

		var result models.RunnerResult
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return common.InternalError(c)
		}

		if result.ServerTiming != "" {
			c.Response().Header().Set("Access-Control-Expose-Headers", "Server-Timing")
			c.Response().Header().Set("Timing-Allow-Origin", "*")
			c.Response().Header().Set("Server-Timing", result.ServerTiming)
		}

		res := models.RunResponse{
			Status:   result.RunResponse.Status,
			ExitCode: result.RunResponse.ExitCode,
			Time:     result.RunResponse.Time,
			Memory:   result.RunResponse.Memory,
			Stdout:   result.RunResponse.Stdout,
			Stderr:   result.RunResponse.Stderr,
		}

		return c.JSON(http.StatusOK, res)
	}

	return common.BadRequest(c)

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
	e.POST("/", apiHandler)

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
