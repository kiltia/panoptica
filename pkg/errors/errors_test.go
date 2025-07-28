package errors

import (
	"errors"
	"testing"
)

func TestCrawlerError(t *testing.T) {
	err := errors.New("test_error")

	i := NewTaskExecutorError("aboba", nil, err)

	t.Log(i.Error())
}
