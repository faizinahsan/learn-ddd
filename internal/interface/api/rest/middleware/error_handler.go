// internal/interface/api/rest/middleware/error_handler.go
package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func ErrorHandler(err error, c echo.Context) {
	code := http.StatusInternalServerError
	message := "Internal server error"

	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		message = he.Message.(string)
	}

	c.JSON(code, map[string]interface{}{
		"error":  message,
		"status": code,
		"path":   c.Request().URL.Path,
		"method": c.Request().Method,
	})
}
