package common

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func BadRequest(c echo.Context) error {
	return c.JSON(http.StatusBadRequest, map[string]string{
		"error": "bad request",
	})
}

func Unauthorized(c echo.Context) error {
	return c.JSON(http.StatusUnauthorized, map[string]string{
		"error": "unauthorized",
	})
}

func Forbidden(c echo.Context) error {
	return c.JSON(http.StatusForbidden, map[string]string{
		"error": "forbidden",
	})
}

func NotFound(c echo.Context) error {
	return c.JSON(http.StatusNotFound, map[string]string{
		"error": "not found",
	})
}

func InternalError(c echo.Context) error {
	return c.JSON(http.StatusInternalServerError, map[string]string{
		"error": "internal server error",
	})
}

func NotImplemented(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{
		"error": "not implemented",
	})
}
