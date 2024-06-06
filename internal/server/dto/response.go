package dto

import (
	"crawler/internal/parser/certparser"
	"crawler/internal/parser/contparser"
)

// The main Crawler response that a client should expect to get from it.
type CrawlerResponse struct {
	OriginalUrl string `json:"original_url"`
	// Request     CrawlerRequest `json:"request"` // NOTE(evgenymng): Let's not do that
	Cache            CacheInfo                   `json:"cache"`
	Parser           string                      // NOTE(evgenymng): redundant
	FinalUrl         string                      `json:"final_url"`
	Status           *int16                      `json:"status"`
	ResponseSize     *int                        `json:"response_size"`
	Headers          *map[string]string          `json:"headers"`
	Encoding         *string                     `json:"encoding"`
	Certificate      *certparser.CertificateInfo `json:"certificate"`
	HeadlessUsed     bool                        `json:"headless_used"`
	RequestUserAgent string                      `json:"request_user_agent"`
	Error            *ErrorInfo                  `json:"error"`
	Parsed           *contparser.ParsedData      `json:"parsed"`
	TriedUrlOptions  []string                    `json:"tried_url_options"`
}

// Additional information sent on error.
type ErrorInfo struct {
	ErrorType string         `json:"error_type"`
	Code      string         `json:"timed_out"`
	Reason    string         `json:"reason"`
	ErrorRepr *string        `json:"error_repr"`
	Context   map[string]any `json:"context"` // NOTE(evgenymng): not sure about the type
}
