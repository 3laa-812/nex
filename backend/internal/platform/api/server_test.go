package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

func testRouter(jwks *apigen.Jwks) chi.Router {
	r := chi.NewRouter()
	NewServer(slog.New(slog.NewTextHandler(io.Discard, nil)), &httpx.Readiness{}, nil, jwks).Mount(r)
	return r
}

func TestPing(t *testing.T) {
	r := testRouter(nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/ping", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("body = %v", body)
	}
}

func TestGetMeNotImplemented(t *testing.T) {
	r := testRouter(nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/me", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
}

func TestGetJwks(t *testing.T) {
	jwks := &apigen.Jwks{Keys: []apigen.Jwk{{
		Kty: "OKP", Crv: "Ed25519", X: "cHVibGlj", Kid: "test-1", Use: "sig", Alg: "EdDSA",
	}}}
	r := testRouter(jwks)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/.well-known/jwks.json", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var body apigen.Jwks
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Keys) != 1 || body.Keys[0].Kid != "test-1" || body.Keys[0].Alg != "EdDSA" {
		t.Fatalf("body = %+v", body)
	}
}

func TestGetJwksUnavailableWithoutKeys(t *testing.T) {
	r := testRouter(nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/.well-known/jwks.json", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
}
