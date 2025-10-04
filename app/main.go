package main

import (
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func listHandler(c echo.Context) error {
	res := ListResponse{}

	res = append(res, ListResponseItem{
		Language:     "C++",
		CompilerName: CompilerNameCpp,
		Label:        CompilerNameCpp,
	})
	// For Codeforces
	res = append(res, ListResponseItem{
		Language:     "GNU G++23",
		CompilerName: CompilerNameCpp,
		Label:        CompilerNameCpp,
	})
	res = append(res, ListResponseItem{
		Language:     "Rust",
		CompilerName: CompilerNameRust,
		Label:        CompilerNameRust,
	})
	res = append(res, ListResponseItem{
		Language:     "Python",
		CompilerName: CompilerNameCpp,
		Label:        CompilerNameCpp,
	})
	res = append(res, ListResponseItem{
		Language:     "dc",
		CompilerName: CompilerNameDc,
		Label:        CompilerNameDc,
	})

	return c.JSON(http.StatusOK, res)
}

func runHandler(c echo.Context, body RunQueryRequest) error {
	// validation
	if !slices.Contains(CompilerNameList, body.CompilerName) {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Bad Request",
			"info":  "unknown compilerName",
		})
	}

	result := RunnerResult{}
	var err error

	if body.CompilerName == CompilerNameCpp {
		result, err = cppRunner(RunnerParams{
			SourceCode: body.SourceCode,
			Stdin:      body.Stdin,
		})
	}
	if body.CompilerName == CompilerNameRust {
		result, err = rustRunner(RunnerParams{
			SourceCode: body.SourceCode,
			Stdin:      body.Stdin,
		})
	}

	if err != nil {
		res := RunResponse{
			Status: RunResultInternalError,
			Stderr: err.Error(),
		}
		return c.JSON(http.StatusOK, res)
	}

	res := RunResponse{
		Status:   result.Status,
		ExitCode: result.ExitCode,
		Time:     result.Time,
		Memory:   result.Memory,
		Stdout:   result.Stdout,
		Stderr:   result.Stderr,
	}

	if result.ServerTiming != "" {
		c.Response().Header().Set("Access-Control-Expose-Headers", "Server-Timing")
		c.Response().Header().Set("Timing-Allow-Origin", "*")
		c.Response().Header().Set("Server-Timing", result.ServerTiming)
	}

	return c.JSON(http.StatusOK, res)
}

func errorHandler(err error, c echo.Context) error {
	res := RunResponse{
		Status: RunResultInternalError,
		Stderr: err.Error(),
	}
	return c.JSON(http.StatusOK, res)
}

func main() {
	e := echo.New()

	e.Use(middleware.CORS())
	e.Use(middleware.ContextTimeoutWithConfig(middleware.ContextTimeoutConfig{
		Timeout:      30 * time.Second,
		ErrorHandler: errorHandler,
	}))

	e.POST("/", func(c echo.Context) error {
		// Auth
		if c.QueryParam("s") != os.Getenv("SECRET") {
			return c.JSON(http.StatusForbidden, map[string]string{
				"error": "Forbidden",
			})
		}

		body := new(Query)
		if err := c.Bind(body); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Bad Request",
				"info":  err.Error(),
			})
		}

		if body.Mode == ModeList {
			return listHandler(c)
		}

		if body.Mode == ModeRun {
			return runHandler(c, body.RunQueryRequest)
		}

		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Bad Request",
			"info":  "mode must be 'list' or 'run'",
		})
	})

	e.GET("/ping", func(c echo.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	e.Logger.Fatal(e.Start(":8080"))
}
