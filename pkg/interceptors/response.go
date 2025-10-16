package interceptors

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"strings"

	"crawler/pkg/errors"
)

type recorder struct {
	http.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func ResponseMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &recorder{
			ResponseWriter: w,
			body:           &bytes.Buffer{},
		}

		next.ServeHTTP(rec, r)

		statusCode := rec.statusCode
		body := rec.body.Bytes()

		defer func() {
			maps.Copy(w.Header(), rec.Header())
			w.WriteHeader(statusCode)
			_, _ = w.Write(body)
		}()

		if rec.statusCode > 399 {
			var err errors.CrawlerError
			if err := json.Unmarshal(body, &err); err == nil {
				return
			}

			var errResp map[string]any
			if err := json.Unmarshal(body, &errResp); err != nil {
				return
			}
			// Gargabe, but the only way
			msg, ok := errResp["message"]
			if !ok {
				err := errors.New(
					errors.ErrorTypeUnexpected,
					"Unexpected error",
				)
				body, _ = json.Marshal(err)
				return
			}
			if strings.Contains(
				msg.(string),
				"does not correspond to any field of type",
			) {
				statusCode = http.StatusBadRequest
				err := errors.New(
					errors.ErrorTypeBadRequest,
					"Unexpected field in request",
					errors.WithErrorCode(errors.ErrorCodeValidationError),
				)
				body, _ = json.Marshal(err)
			}
		}
	})
}

func (r *recorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
}

func (r *recorder) Write(b []byte) (int, error) {
	return r.body.Write(b)
}

// Добавляем реализацию Flusher
func (r *recorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}
