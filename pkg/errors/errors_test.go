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

func TestInner(t *testing.T) {
	err := errors.New("test_error")
	e1 := New(
		ErrorTypeComponent,
		"aboba",
		WithErrorCode(ErrorCodeTaskExecutorError),
		WithInner(err),
	)
	e2 := New(
		ErrorTypeComponent,
		"aboba",
		WithErrorCode(ErrorCodeTaskExecutorError),
		WithInner(e1),
	)
	e3 := New(
		ErrorTypeComponent,
		"aboba",
		WithErrorCode(ErrorCodeTaskExecutorError),
		WithInner(e2),
	)
	t.Log(e3.Error())
}
