package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	apidoc "github.com/3laa-812/nex/backend/api"
)

// swaggerUIVersion pins the Swagger UI assets served from unpkg. Upgrade it
// on purpose and update docs/VERSIONS.md in the same change.
const swaggerUIVersion = "5.36.0"

// docsCSP opens the strict global policy only for the Swagger UI page. The UI
// loads its scripts and styles from unpkg and calls the API on this origin.
const docsCSP = "default-src 'self'; " +
	"script-src 'self' 'unsafe-inline' https://unpkg.com; " +
	"style-src 'self' 'unsafe-inline' https://unpkg.com; " +
	"img-src 'self' data: https://unpkg.com; " +
	"font-src 'self' https://unpkg.com; " +
	"connect-src 'self'; " +
	"frame-ancestors 'none'"

const swaggerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>NEX API - Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@` + swaggerUIVersion + `/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@` + swaggerUIVersion + `/swagger-ui-bundle.js" crossorigin></script>
  <script src="https://unpkg.com/swagger-ui-dist@` + swaggerUIVersion + `/swagger-ui-standalone-preset.js" crossorigin></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: "/docs/openapi.yaml",
        dom_id: "#swagger-ui",
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
        plugins: [SwaggerUIBundle.plugins.DownloadUrl],
        layout: "StandaloneLayout",
        requestInterceptor: function (req) {
          if (req.url.indexOf("http://localhost:8080") === 0) {
            req.url = req.url.replace("http://localhost:8080", window.location.origin);
          }
          return req;
        }
      });
    };
  </script>
</body>
</html>
`

// MountDocs registers the Swagger UI page and its OpenAPI document on r. Both
// routes are public, so they must be listed in isPublicPath.
func MountDocs(r chi.Router) {
	r.Get("/docs", serveDocs)
	r.Get("/docs/", serveDocs)
	r.Get("/docs/openapi.yaml", serveOpenAPISpec)
}

func serveDocs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", docsCSP)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(swaggerHTML))
}

func serveOpenAPISpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(apidoc.OpenAPISpec)
}
