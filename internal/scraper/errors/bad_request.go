package errors

import "crawler/pkg/errors"

// Base constructor for all bad request errors.
func NewBadRequestError(
	code errors.ErrorCode,
	reason string,
	debugInfo map[string]any,
	inner ...error,
) *errors.CrawlerError {
	return errors.New(
		ErrorTypeBadRequest,
		code,
		reason,
		false,
		true,
		debugInfo,
		inner...,
	)
}
