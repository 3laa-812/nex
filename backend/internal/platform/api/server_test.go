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

	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

func TestPing(t *testing.T) {
	r := chi.NewRouter()
	NewServer(slog.New(slog.NewTextHandler(io.Discard, nil)), &httpx.Readiness{}, nil).Mount(r)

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
	r := chi.NewRouter()
	NewServer(slog.New(slog.NewTextHandler(io.Discard, nil)), &httpx.Readiness{}, nil).Mount(r)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/me", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
}
