package obs

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// Telemetry is the process-wide tracer and Prometheus registry.
// Metrics that have no source yet (outbox, River, WebSocket) are added with those features.
type Telemetry struct {
	reg        *prometheus.Registry
	provider   *sdktrace.TracerProvider
	tracer     trace.Tracer
	requests   *prometheus.CounterVec
	duration   *prometheus.HistogramVec
	dbDuration *prometheus.HistogramVec
}

// New builds a tracer provider and a Prometheus registry for service.
// Spans are sampled and then dropped. An OTLP exporter waits until a collector exists.
func New(service string) (*Telemetry, error) {
	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_server_requests_total",
		Help: "HTTP requests handled by this process.",
	}, []string{"method", "route", "status"})
	duration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_server_duration_seconds",
		Help:    "HTTP request latency.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route"})
	dbDuration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "db_query_duration_seconds",
		Help:    "Database query latency.",
		Buckets: prometheus.DefBuckets,
	}, []string{"status"})
	reg.MustRegister(requests, duration, dbDuration)

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sdktrace.NewSimpleSpanProcessor(discardExporter{})),
	)
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	return &Telemetry{
		reg:        reg,
		provider:   provider,
		tracer:     provider.Tracer(service),
		requests:   requests,
		duration:   duration,
		dbDuration: dbDuration,
	}, nil
}

// Shutdown flushes the tracer provider.
func (t *Telemetry) Shutdown(ctx context.Context) error {
	if t == nil || t.provider == nil {
		return nil
	}
	return t.provider.Shutdown(ctx)
}

// Handler serves the Prometheus registry.
func (t *Telemetry) Handler() http.Handler {
	return promhttp.HandlerFor(t.reg, promhttp.HandlerOpts{})
}

// Middleware records a span and RED metrics for the request.
func (t *Telemetry) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := t.tracer.Start(r.Context(), r.Method)
		defer span.End()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(ww, r.WithContext(ctx))

		pattern := "unmatched"
		if rc := chi.RouteContext(r.Context()); rc != nil && rc.RoutePattern() != "" {
			pattern = rc.RoutePattern()
		}
		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}
		span.SetName(r.Method + " " + pattern)
		span.SetAttributes(attribute.Int("http.status_code", status))
		t.requests.WithLabelValues(r.Method, pattern, strconv.Itoa(status)).Inc()
		t.duration.WithLabelValues(r.Method, pattern).Observe(time.Since(start).Seconds())
	})
}

// RegisterPool exports live pool gauges. Call it once per pool.
func (t *Telemetry) RegisterPool(pool *pgxpool.Pool) {
	t.reg.MustRegister(poolCollector{pool: pool})
}

type queryStartKey struct{}

// TraceQueryStart implements pgx.QueryTracer.
func (t *Telemetry) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	ctx, _ = t.tracer.Start(ctx, "db.query")
	return context.WithValue(ctx, queryStartKey{}, time.Now())
}

// TraceQueryEnd implements pgx.QueryTracer.
func (t *Telemetry) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	status := "ok"
	if data.Err != nil {
		status = "error"
	}
	if start, ok := ctx.Value(queryStartKey{}).(time.Time); ok {
		t.dbDuration.WithLabelValues(status).Observe(time.Since(start).Seconds())
	}
	trace.SpanFromContext(ctx).End()
}

type poolCollector struct {
	pool *pgxpool.Pool
}

func (c poolCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- acquiredDesc
	ch <- waitDesc
}

func (c poolCollector) Collect(ch chan<- prometheus.Metric) {
	stat := c.pool.Stat()
	ch <- prometheus.MustNewConstMetric(acquiredDesc, prometheus.GaugeValue, float64(stat.AcquiredConns()))
	ch <- prometheus.MustNewConstMetric(waitDesc, prometheus.GaugeValue, stat.EmptyAcquireWaitTime().Seconds())
}

var (
	acquiredDesc = prometheus.NewDesc("db_pool_acquired_conns", "Connections currently checked out of the pool.", nil, nil)
	waitDesc     = prometheus.NewDesc("db_pool_wait_seconds", "Total time spent waiting for a pool connection.", nil, nil)
)

type discardExporter struct{}

func (discardExporter) ExportSpans(context.Context, []sdktrace.ReadOnlySpan) error { return nil }
func (discardExporter) Shutdown(context.Context) error                             { return nil }
