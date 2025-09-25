// Package openapi provides utils for accessing OpenAPI docs through interactive UI.
package openapi

import (
	"fmt"
	"net/http"
)

var docsTemplate = `
<!doctype html>
<html>
  <head>
    <title>Scalar API Reference</title>
    <meta charset="utf-8" />
    <meta
      name="viewport"
	  content="width=device-width, initial-scale=1"
	<link rel="icon" type="image/svg+xml" href="/static/favicon.svg" />
  </head>

  <body>
    <div id="app"></div>

    <!-- Load the Script -->
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>

    <!-- Initialize the Scalar API Reference -->
    <script>
      Scalar.createApiReference('#app', {
        // The URL of the OpenAPI/Swagger document
        url: '%s',
		favicon: '/static/favicon.svg',
      })
    </script>
  </body>
</html>`

func ScalarHandler(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		html := fmt.Sprintf(docsTemplate, path)
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(html))
	}
}
