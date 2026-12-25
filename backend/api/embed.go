// Package apidoc embeds the OpenAPI contract for the documentation UI.
package apidoc

import _ "embed"

// OpenAPISpec is backend/api/openapi.yaml, the single API contract.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
