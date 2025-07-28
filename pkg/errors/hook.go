package errors

import (
	stderrors "errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/loopfz/gadgeto/tonic"
	"go.uber.org/zap"
)

func ErrorHook(logger *zap.SugaredLogger) func(*gin.Context, error) (int, any) {
	return func(c *gin.Context, e error) (int, any) {
		logger.Error(e)
		if stderrors.Is(e, &tonic.BindError{}) {
			return http.StatusBadRequest, NewBadRequestError(
				ErrorCodeValidationError,
				"Incoming request is invalid",
				nil,
				e,
			)
		} else if cerr, ok := e.(*CrawlerError); ok {
			payload := cerr.ToMap()
			if cerr.Type == ErrorTypeUnexpected {
				return http.StatusInternalServerError, payload
			} else {
				return http.StatusOK, payload
			}
		}
		return http.StatusInternalServerError, NewUnexpectedError("Catched unexpected error", nil, e)
	}

}
