package errors

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/loopfz/gadgeto/tonic"
)

func ErrorHook(c *gin.Context, e error) (int, any) {
	if errors.Is(e, &tonic.BindError{}) {
		return http.StatusBadRequest, gin.H{
			"error":   "Invalid request parameters",
			"details": e,
		}
	} else if cerr, ok := e.(*CrawlerError); ok {
		if cerr.Type == ErrorTypeUnexpected {
			return http.StatusInternalServerError, gin.H{
				"error": e.Error(),
			}
		} else {
			return http.StatusOK, gin.H{
				"error": e.Error(),
			}
		}
	}

	return http.StatusInternalServerError, gin.H{
		"error": e.Error(),
	}
}
