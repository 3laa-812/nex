// Package api mounts the OpenAPI-generated handlers and implements the
// operations that still live in the platform shell (health, ready, ping).
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// Server implements the generated StrictServerInterface for ops routes.
type Server struct {
	log   *slog.Logger
	ready *httpx.Readiness
	deps  map[string]httpx.Pinger
}

// NewServer builds the platform ops handlers.
func NewServer(log *slog.Logger, ready *httpx.Readiness, deps map[string]httpx.Pinger) *Server {
	return &Server{log: log, ready: ready, deps: deps}
}

// Mount registers every OpenAPI operation on r.
func (s *Server) Mount(r chi.Router) {
	handler := apigen.NewStrictHandlerWithOptions(s, nil, apigen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			httpx.WriteError(s.log, w, r, apperr.BadRequest(err.Error()))
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			httpx.WriteError(s.log, w, r, err)
		},
	})
	apigen.HandlerFromMux(handler, r)
}

// Healthz is liveness: the process is up.
func (s *Server) Healthz(context.Context, apigen.HealthzRequestObject) (apigen.HealthzResponseObject, error) {
	return apigen.Healthz200JSONResponse{Status: "ok"}, nil
}

// Readyz fails while draining or when a dependency is down.
func (s *Server) Readyz(ctx context.Context, _ apigen.ReadyzRequestObject) (apigen.ReadyzResponseObject, error) {
	if s.ready != nil && !s.ready.Ready() {
		status := "draining"
		return apigen.Readyz503JSONResponse{Status: status}, nil
	}
	checks := make(map[string]string, len(s.deps))
	ok := true
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for name, d := range s.deps {
		if err := d.Ping(cctx); err != nil {
			checks[name] = "down"
			ok = false
			continue
		}
		checks[name] = "ok"
	}
	body := apigen.Health{Status: http.StatusText(http.StatusOK), Checks: &checks}
	if !ok {
		body.Status = http.StatusText(http.StatusServiceUnavailable)
		return apigen.Readyz503JSONResponse(body), nil
	}
	return apigen.Readyz200JSONResponse(body), nil
}

// Ping proves the generated /v1 surface is mounted.
func (s *Server) Ping(context.Context, apigen.PingRequestObject) (apigen.PingResponseObject, error) {
	return apigen.Ping200JSONResponse{Status: "ok"}, nil
}

// GetMe is a contract placeholder until the identity module lands.
func (s *Server) GetMe(context.Context, apigen.GetMeRequestObject) (apigen.GetMeResponseObject, error) {
	detail := "identity module is not mounted yet"
	return apigen.GetMedefaultApplicationProblemPlusJSONResponse{
		StatusCode: http.StatusNotImplemented,
		Body: apigen.Problem{
			Type:   "about:blank",
			Title:  http.StatusText(http.StatusNotImplemented),
			Status: http.StatusNotImplemented,
			Code:   "not_implemented",
			Detail: &detail,
		},
	}, nil
}
