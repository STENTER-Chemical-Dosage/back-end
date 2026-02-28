package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrorResponse standardizes API error responses.
type ErrorResponse struct {
	Error   string      `json:"error"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// RespondError is the centralized error response helper.
func RespondError(c *gin.Context, log *zap.Logger, status int, err error, message string) {
	if status >= http.StatusInternalServerError {
		log.Error("request failed", zap.Error(err))
	}
	c.AbortWithStatusJSON(status, ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
	})
}
