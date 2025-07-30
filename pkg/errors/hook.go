package errors

import (
	stderrors "errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/loopfz/gadgeto/tonic"
	"go.uber.org/zap"
)

func ErrorHook(c *gin.Context, e error) (int, any) {
	zap.S().Error(e)
	var be tonic.BindError
	if stderrors.As(e, &be) {
		return http.StatusBadRequest, New(ErrorTypeBadRequest, e.Error())
	} else if cerr, ok := e.(*CrawlerError); ok {
		payload := cerr.ToMap()
		if cerr.Type == ErrorTypeUnexpected {
			return http.StatusInternalServerError, payload
		} else {
			return http.StatusOK, payload
		}
	}
	return http.StatusInternalServerError, New(
		ErrorTypeUnexpected,
		e.Error(),
	)
}
