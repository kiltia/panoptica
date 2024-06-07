package fetcher

import (
	"crypto/x509"
	"net/http"
)

// Represents data that has been gathered as a result
// of the fetching process.
type FetchData struct {
	Content      string
	Header       http.Header
	StatusCode   int16
	Certificate  *x509.Certificate
	Redirects    []string
	ResponseSize int64
}
