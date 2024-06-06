package contparser

import "io"

type ContentParser interface {
	ParseBody(
		body io.ReadCloser,
		url string,
	) (ParsedData, error)
}
