package middleware

import (
	"fmt"
	"net/http"

	"crawler/internal/errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Middleware to perform custom error-handling logic, and to
// return uniform responses, whenever error happens.
//
// Use [gin.Context.Error] to register a new error during
// the request processing.
func ErrorHandler(c *gin.Context) {
	c.Next()

	// check if there were any errors
	for _, err := range c.Errors {
        zap.S().Debugw("Error type", "type", err.Type)
		if err.Type == gin.ErrorTypeBind {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"detail": fmt.Sprintf(
					"Request parameter binding error: %s",
					err.Error(),
				),
			})
		} else if cerr, ok := err.Err.(*errors.CrawlerError); ok {
			if cerr.Type == errors.ErrorTypeUnexpected {
				c.JSON(http.StatusInternalServerError, gin.H{
					"detail": "Unexpected error",
					"error":  cerr,
				})
			} else {
				c.JSON(http.StatusOK, cerr)
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"detail": "Unexpected error",
				"error":  err.Error(),
			})
		}
	}
}
