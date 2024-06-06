package fetcher

import "crypto/x509"

// Represents data that has been gathered as a result
// of the fetching process.
type FetchData struct {
	Content     string
	StatusCode  int16
	Certificate *x509.Certificate
}
