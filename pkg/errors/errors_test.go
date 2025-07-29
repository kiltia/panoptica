package errors

import (
	"errors"
	"testing"
)

func TestCrawlerError(t *testing.T) {
	err := errors.New("test_error")

	i := New(
		ErrorTypeComponent,
		"aboba",
		WithErrorCode(ErrorCodeTaskExecutorError),
		WithInner(err),
	)

	t.Log(i.Error())
}
