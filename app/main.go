package main

import (
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func listHandler(c echo.Context) error {
	res := ListResponse{}
	for _, name := range CompilerNameList {
		item := ListResponseItem{
			Language:     name,
			CompilerName: name,
			Label:        name,
		}
		res = append(res, item)
	}
	return c.JSON(http.StatusOK, res)
}

func runHandler(c echo.Context) error {
	return c.NoContent(http.StatusNotImplemented)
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
			return runHandler(c)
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
