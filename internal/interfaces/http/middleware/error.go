// Package middleware contains cross-cutting Gin middlewares.
package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"mundoinvest/internal/domain/apperr"
)

// ErrorResponse is the uniform JSON body returned for any error.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ErrorHandler is a centralised Gin middleware that maps errors attached by
// handlers via c.Error to the proper HTTP status code and a uniform JSON body.
// Handlers must NOT write a response on the error path: they only call c.Error
// and return.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})
	}
}

// statusForError maps domain sentinel errors to HTTP status codes (SPEC §8).
func statusForError(err error) int {
	switch {
	case errors.Is(err, apperr.ErrValidation):
		return http.StatusBadRequest
	case errors.Is(err, apperr.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, apperr.ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
