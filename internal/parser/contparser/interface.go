package contparser

import "io"

type ContentParser interface {
	ParseBody(
		body io.ReadCloser,
		baseUrl string,
	) (ParsedData, error)
}
