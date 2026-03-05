// Package response provides a standardized JSON envelope for all API responses.
// Every endpoint MUST use these helpers to ensure a consistent response shape.
package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/example/gin-template/pkg/apperror"
)

// Response is the standard API response envelope.
type Response struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Success responds with 200 OK and wraps data in the envelope.
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{Success: true, Data: data})
}

// Created responds with 201 Created and wraps data in the envelope.
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Response{Success: true, Data: data})
}

// NoContent responds with 204 No Content.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Error inspects the error type:
//   - *apperror.AppError  → uses its Code and Message
//   - anything else       → 500 Internal Server Error
//
// This keeps error-to-HTTP mapping in one place.
func Error(c *gin.Context, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Code, Response{Success: false, Error: appErr.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, Response{
		Success: false,
		Error:   "internal server error",
	})
}
