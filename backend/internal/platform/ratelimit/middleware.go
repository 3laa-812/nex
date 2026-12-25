package ratelimit

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// Middleware limits one route class. Mount it after authentication when the
// policy must key on the user, or before it for a coarse IP class.
//
// It always answers with RateLimit-Limit and RateLimit-Remaining, and on a
// block with 429 rate_limited plus Retry-After.
func Middleware(lim Limiter, p Policy, log *slog.Logger) func(http.Handler) http.Handler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			subject := subjectFor(r)
			decision, err := lim.Allow(r.Context(), subject, p)
			if err != nil {
				// No limiter is reachable and the policy did not fail closed:
				// allow the request rather than failing the whole API.
				log.WarnContext(r.Context(), "ratelimit: check failed, allowing request", "policy", p.Name, "err", err)
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("RateLimit-Limit", strconv.Itoa(decision.Limit))
			w.Header().Set("RateLimit-Remaining", strconv.Itoa(max(decision.Remaining, 0)))

			if !decision.Allowed {
				retry := int(decision.RetryAfter.Seconds()) + 1
				w.Header().Set("Retry-After", strconv.Itoa(retry))
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusTooManyRequests,
					Code:   "rate_limited",
					Detail: "Too many requests. Try again later.",
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SubjectFor exports subjectFor for callers that need to check a limiter directly.
func SubjectFor(r *http.Request) string { return subjectFor(r) }

// subjectFor keys the bucket on the signed-in user, else on the client IP.
// The IP comes from RemoteAddr only: forwarded headers are not trusted here,
// and the edge sets them.
func subjectFor(r *http.Request) string {
	if p, ok := auth.PrincipalFrom(r.Context()); ok && p.UserID != uuid.Nil {
		return "u:" + p.UserID.String()
	}
	return "ip:" + clientIP(r)
}

var trustedProxyNets []net.IPNet

// SetTrustedProxies configures the proxy ranges whose X-Forwarded-For header
// may be trusted. It must be called before serving traffic.
func SetTrustedProxies(cidrs []string) {
	trustedProxyNets = nil
	for _, cidr := range cidrs {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}
		if !strings.Contains(cidr, "/") {
			cidr += "/32"
		}
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		trustedProxyNets = append(trustedProxyNets, *network)
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip != nil {
		for _, network := range trustedProxyNets {
			if network.Contains(ip) {
				if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
					parts := strings.Split(xff, ",")
					if len(parts) > 0 {
						candidate := strings.TrimSpace(parts[0])
						if net.ParseIP(candidate) != nil {
							return candidate
						}
					}
				}
				break
			}
		}
	}
	return host
}

// Policies for the route classes of docs/BE/09-security-ops-ci.md. Limits are
// [ASSUMPTION] values and live here so tuning is one edit.
var (
	// PublicRead is for cacheable catalog and profile reads.
	PublicRead = Policy{Name: "public_read", Limit: 300, Window: time.Minute}
	// AuthenticatedRead is for per-user reads.
	AuthenticatedRead = Policy{Name: "auth_read", Limit: 600, Window: time.Minute}
	// Write is for normal authenticated writes.
	Write = Policy{Name: "write", Limit: 120, Window: time.Minute}
	// Auth is for login, exchange, refresh and OTP: strict and fail closed.
	Auth = Policy{Name: "auth", Limit: 10, Window: time.Minute, FailClosed: true}
	// Upload is for presign and submission endpoints.
	Upload = Policy{Name: "upload", Limit: 30, Window: time.Minute}
)

// RateLimitedError is returned by helpers that rate limit outside HTTP.
type RateLimitedError struct{ RetryAfter int }

// Error implements error.
func (e *RateLimitedError) Error() string { return "rate_limited" }

// AllowOnce is a convenience for use cases that rate limit outside HTTP.
func AllowOnce(ctx context.Context, lim Limiter, subject string, p Policy) error {
	d, err := lim.Allow(ctx, subject, p)
	if err != nil {
		if p.FailClosed {
			return err
		}
		return nil
	}
	if !d.Allowed {
		return &RateLimitedError{RetryAfter: int(d.RetryAfter.Seconds()) + 1}
	}
	return nil
}
