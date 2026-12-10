package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

func TestDecodeJSON(t *testing.T) {
	body := bytes.NewBufferString(`{"name":"nex"}`)
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", body)
	var dst struct {
		Name string `json:"name"`
	}
	if err := DecodeJSON(req, &dst); err != nil {
		t.Fatal(err)
	}
	if dst.Name != "nex" {
		t.Fatalf("name = %q", dst.Name)
	}
}

func TestDecodeJSONRejectsEmptyAndHuge(t *testing.T) {
	empty := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", bytes.NewBuffer(nil))
	if err := DecodeJSON(empty, &struct{}{}); err == nil {
		t.Fatal("empty body: expected error")
	}
	huge := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", io.NopCloser(strings.NewReader(strings.Repeat("a", MaxJSONBody+10))))
	err := DecodeJSON(huge, &struct{}{})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != "payload_too_large" {
		t.Fatalf("huge body: %v", err)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	type key struct {
		ID string `json:"id"`
	}
	in := key{ID: "019b"}
	cur, err := EncodeCursor(in)
	if err != nil {
		t.Fatal(err)
	}
	var out key
	if err := DecodeCursor(cur, &out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("got %+v", out)
	}
	if err := DecodeCursor("", &out); err != nil {
		t.Fatal(err)
	}
	if err := DecodeCursor("@@@", &out); err == nil {
		t.Fatal("invalid cursor accepted")
	}
}

func TestNormalizeLimit(t *testing.T) {
	if got := NormalizeLimit(0); got != 20 {
		t.Fatalf("zero = %d", got)
	}
	if got := NormalizeLimit(500); got != 100 {
		t.Fatalf("max = %d", got)
	}
	if got := NormalizeLimit(7); got != 7 {
		t.Fatalf("keep = %d", got)
	}
}

func TestWriteErrorMapsKinds(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	WriteError(nil, rec, req, apperr.Validation(map[string]string{"name": "required"}))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
	var p Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Code != "validation_failed" || len(p.Errors) != 1 || p.Errors[0].Field != "name" {
		t.Fatalf("problem = %+v", p)
	}
}

func BenchmarkEncodeCursor(b *testing.B) {
	key := struct {
		ID string `json:"id"`
		At string `json:"at"`
	}{ID: "019b0000-0000-7000-8000-000000000001", At: "2026-12-09T00:00:00Z"}
	for b.Loop() {
		if _, err := EncodeCursor(key); err != nil {
			b.Fatal(err)
		}
	}
}

func TestSkipPaths(t *testing.T) {
	var limited int
	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			limited++
			next.ServeHTTP(w, r)
		})
	}
	handler := SkipPaths(mw, "/readyz")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil))
	if limited != 0 {
		t.Fatalf("readyz was limited %d times", limited)
	}
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/ping", nil))
	if limited != 1 {
		t.Fatalf("ping limited %d times, want 1", limited)
	}
}
