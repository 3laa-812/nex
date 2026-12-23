# 12 — Go Concurrency and Performance Guide

NEX is built in Go for specific reasons. This file says how to use those strengths on purpose, and where not to. Every rule here is checked in review and, where possible, in CI.

## 1. Why Go, and what that obliges us to do

| Go strength | How NEX uses it | What it obliges |
| --- | --- | --- |
| Cheap goroutines (a few KB each) | 100K concurrent WebSocket connections, parallel fan-out inside one request, many small background workers | Every goroutine has an owner, a stop condition and a bound |
| Fast, predictable GC and low memory | Dense `ws` nodes (about 40 KB per connection), small API replicas | Watch allocations on hot paths, set `GOMEMLIMIT` |
| Static binaries, tiny images | Fast autoscaling, quick rollbacks, a distroless image of about 15 to 25 MB per binary | `CGO_ENABLED=0`, no runtime surprises |
| Built-in tooling | `pprof`, `trace`, benchmarks, race detector, fuzzing | We use them in CI and in production |
| Strong typing, fast compile | `sqlc` and OpenAPI generated code, refactoring with confidence | Contract-first, generated code never edited |
| Excellent network stdlib | HTTP, TLS, HTTP/2 without a framework | Configure timeouts and limits explicitly |

## 2. Concurrency principles

1. **Structured concurrency.** A function that starts goroutines waits for them (`errgroup`, `sync.WaitGroup`). No fire-and-forget goroutines in request paths. Long-lived goroutines are started by `main` through a supervisor and stopped through context cancellation.
2. **Bounded everything.** Never spawn a goroutine per item of unbounded input. Use `errgroup.SetLimit(n)`, a worker pool, or a semaphore. Queues are bounded channels with a defined overflow behaviour (block, drop, or reject).
3. **Context everywhere.** Every I/O function takes `ctx` first. Every goroutine selects on `ctx.Done()`. A cancelled request must stop its work.
4. **Share by communicating, but choose the simplest tool.** Use a mutex for a small piece of shared state, a channel for ownership transfer and pipelines, and an actor (one goroutine owning the state) for stateful hubs such as rooms.
5. **Never hold a lock while doing I/O.** Copy what you need under the lock, release it, then do the work.
6. **Backpressure over buffering.** A slow consumer must slow or be dropped, never grow memory without limit.
7. **Concurrency is an optimisation.** Write the sequential version first. Add parallelism only where profiling or latency budgets say it pays, and where the work is independent.

## 3. Where NEX uses concurrency (mandatory patterns)

| Place | Pattern | Bound |
| --- | --- | --- |
| Aggregate endpoints (`GET /v1/me/dashboard`) | Parallel fan-out to module interfaces with partial results | Section deadline 800 ms, at most 4 concurrent calls |
| `ws` gateway | Two goroutines per connection (reader, writer) plus one actor goroutine per active room | Outbound buffer 256, max 25K connections per node |
| Notification delivery | Worker pool per channel with a rate limiter | Pool size and requests per second per provider |
| Outbox relay | Batch claim, bounded parallel publish, ordered mark-as-published | Batch 500, 4 workers |
| Confidence and gap recomputation | Pipeline: read events, recompute, write, partitioned by `student_id` | One worker per student key at a time, pool of 8 |
| Batch jobs (digests, rollovers, reconciliations) | Keyset chunks processed by a small pool | Chunk 1,000 rows, pool of 4, separate DB pool |
| Upload processing | Pipeline: type sniff, scan, thumbnail | Pool of 4 per worker node |
| Cache misses | `singleflight` per key | One loader per key |
| Search indexing (later) | Bulk batches with bounded concurrency | Batch size and pool size configurable |

### 3.1 Parallel fan-out with partial results (aggregate endpoints)

Independent reads run in parallel. A failing section must not fail the whole response, so we do **not** use `errgroup.WithContext` (it cancels the others on the first error). Each section writes to its own field, and failures are recorded in a `degraded` list.

```go
package dashboard

type View struct {
	Progress  *learning.ProgressSummary `json:"progress,omitempty"`
	Streak    *learning.StreakView      `json:"streak,omitempty"`
	Sessions  []mentoring.UpcomingItem  `json:"sessions,omitempty"`
	Actions   []mentoring.ActionItem    `json:"actionItems,omitempty"`
	Degraded  []string                  `json:"degraded,omitempty"`
}

func (s *Service) Build(ctx context.Context, student id.ID) View {
	ctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
	defer cancel()

	var (
		v   View
		mu  sync.Mutex // guards v.Degraded only; each section owns its own field
		g   errgroup.Group
	)
	g.SetLimit(4)

	degrade := func(section string, err error) {
		s.log.WarnContext(ctx, "dashboard section failed", "section", section, "err", err)
		mu.Lock()
		v.Degraded = append(v.Degraded, section)
		mu.Unlock()
	}

	g.Go(func() error {
		p, err := s.learning.ProgressSummary(ctx, student)
		if err != nil { degrade("progress", err); return nil }
		v.Progress = &p
		return nil
	})
	g.Go(func() error {
		st, err := s.learning.Streak(ctx, student)
		if err != nil { degrade("streak", err); return nil }
		v.Streak = &st
		return nil
	})
	g.Go(func() error {
		items, err := s.mentoring.Upcoming(ctx, student, 5)
		if err != nil { degrade("sessions", err); return nil }
		v.Sessions = items
		return nil
	})
	g.Go(func() error {
		items, err := s.mentoring.OpenActionItems(ctx, student, 10)
		if err != nil { degrade("actionItems", err); return nil }
		v.Actions = items
		return nil
	})
	_ = g.Wait() // every goroutine returns nil by design
	return v
}
```

Rules for this pattern: the concurrency limit stays **below** the DB pool size per instance (a request must never wait for a connection held by its own sibling goroutine); do not run parallel queries inside one transaction (a pgx connection is not safe for concurrent use); keep each section's own timeout shorter than the endpoint deadline.

### 3.2 Room hub as an actor (no locks)

One goroutine owns a room's member set. All changes arrive over channels, so there is no mutex and no data race.

```go
package wsgateway

type Hub struct {
	join    chan *Client
	leave   chan *Client
	publish chan Event
	clients map[*Client]struct{}
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case c := <-h.join:
			h.clients[c] = struct{}{}
		case c := <-h.leave:
			h.remove(c)
		case ev := <-h.publish:
			for c := range h.clients {
				select {
				case c.send <- ev: // buffered, size 256
				default: // slow consumer: drop it and tell it to resync
					c.markResync()
					h.remove(c)
				}
			}
		case <-ctx.Done():
			for c := range h.clients { h.remove(c) }
			return
		}
	}
}

func (h *Hub) remove(c *Client) {
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
}
```

Hubs are created lazily per room on a node, destroyed when empty, and subscribe to the Redis channel only while they have local members (reference-counted).

### 3.3 Bounded worker pool

```go
func (p *Processor) RunChunks(ctx context.Context, chunks []Chunk) error {
	g, ctx := errgroup.WithContext(ctx) // here a failure SHOULD stop the batch
	g.SetLimit(p.cfg.Workers)
	for _, ch := range chunks {
		g.Go(func() error { return p.processChunk(ctx, ch) })
	}
	return g.Wait()
}
```

### 3.4 Single-flight cache fill

```go
func (c *Cache[T]) Get(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	if v, ok := c.local.Get(key); ok { return v, nil }
	res, err, _ := c.sf.Do(key, func() (any, error) {
		// the shared load must not depend on one caller's cancellation
		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		v, err := load(lctx)
		if err == nil { c.local.Set(key, v, c.ttlWithJitter()) }
		return v, err
	})
	if err != nil { var zero T; return zero, err }
	return res.(T), nil
}
```

## 4. Concurrency anti-patterns (rejected in review)

- A goroutine per request item without a limit, or `go func()` with no owner and no stop condition.
- `time.After` inside a loop (leaks timers). Use `time.NewTimer` with `Reset`/`Stop` or a `Ticker`.
- Sending on a channel with no receiver guarantee and no `select` on `ctx.Done()`.
- Holding a mutex across a database call, an HTTP call or a channel send.
- Sharing a `pgx.Tx` or `pgx.Conn` between goroutines.
- Using channels as unbounded queues. Use a bounded channel and decide what happens when it is full.
- Ignoring the result of `errgroup.Wait()` where errors matter.
- Using `sync.Pool` or lock-free tricks without a benchmark proving the need.
- Reading and writing a map from several goroutines (use an actor, a mutex, or `sync.Map` for the narrow cases it fits).

## 5. Database performance rules

1. **Pool sizing.** `pgxpool` max connections per instance is `min(4 x vCPU, 25)` by default, configurable. Total across all instances must stay below the PgBouncer or database limit. Separate pools for `api`, `ws`, `worker` and `batch` (bulkhead).
2. **Round trips are the cost.** Use `pgx.Batch` to send several statements in one round trip, `= ANY($1)` to load many rows by id (never one query per id), and `COPY` for bulk loads.
3. **Prepared statements.** pgx's statement cache is on. With PgBouncer in transaction mode use version 1.21+ with `max_prepared_statements` set, or switch the exec mode to `QueryExecModeCacheDescribe`.
4. **Select only what you need.** Explicit column lists, projections of JSONB fields, no `SELECT *`.
5. **Keyset pagination** on an indexed, unique ordering `(created_at, id)`. No `OFFSET`.
6. **Indexes tied to queries.** Every new query ships with its index and an `EXPLAIN (ANALYZE, BUFFERS)` result in the PR description when it touches a table expected to exceed 100K rows.
7. **Short transactions.** No network call, no sleeping, no user wait inside a transaction. Take locks in the documented order.
8. **Read replicas** are used through an explicit `ReadOnly` repository method set, never by accident.
9. **Counters and aggregates** that are read often are projections updated by events, not computed per request.

## 6. HTTP and serialization

- Configure the `http.Server` explicitly: `ReadHeaderTimeout` 5 s, `ReadTimeout` 15 s, `WriteTimeout` 30 s, `IdleTimeout` 60 s, `MaxHeaderBytes` 1 MiB. Cap request bodies with `http.MaxBytesReader` (default 1 MiB, uploads go to object storage instead).
- One shared `http.Client` per outside dependency with timeouts, connection pooling and a circuit breaker. Never use `http.DefaultClient`.
- Use `encoding/json` from the standard library first. Pre-size slices, stream large lists, avoid building intermediate maps. Do not add a third-party JSON library without a benchmark and an ADR.
- Compression and HTTP/2 or HTTP/3 are handled at the edge (CDN or load balancer), not in the application.
- Response shapes are designed for the client's screen (aggregate endpoints) to remove round trips, which is the biggest latency win on mobile networks.

## 7. Memory and runtime tuning

| Setting | Value |
| --- | --- |
| `GOMEMLIMIT` | 80 to 90% of the container memory limit, so the GC works harder before the container is killed |
| `GOGC` | Default (100). Tune only with profiles |
| `GOMAXPROCS` | Respects container CPU limits on Go 1.25 and newer. On older versions use `automaxprocs` |
| Build flags | `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` |
| PGO | Keep a `default.pgo` (CPU profile from a realistic load test) in `cmd/api` and `cmd/ws`, refreshed each quarter |
| Hot-path allocations | Pre-size slices and maps, use `strings.Builder`, avoid `fmt.Sprintf` and reflection in hot loops, avoid needless interface boxing, reuse buffers only after profiling |
| In-process caches | Small, bounded, TTL with jitter, sharded locks. Used only for catalog and flags |

## 8. Profiling, benchmarks and regression control

- `net/http/pprof` is exposed on an **internal-only** port (`:6060`), never on the public listener.
- Every hot function has a `testing.B` benchmark with `-benchmem` (confidence scoring, availability computation, advisor scoring, JSON encoding of the dashboard, outbox batch build). CI runs them and compares with `benchstat` against the main branch. A regression over 10% in time or any growth in allocations per operation fails the check unless justified.
- Load tests (k6) run the traffic model from the system design against the budgets below, in staging, before every release and after any performance-related change.
- Use `go test -race ./...` in CI for every package, and `goleak.VerifyTestMain` in packages that start goroutines, so leaks fail tests.
- Use execution traces (`go tool trace`) to investigate latency spikes and scheduler contention. Use `fuzz` tests for parsers and validators.

## 9. Performance budgets (server side, excluding network)

| Operation | p95 target | Notes |
| --- | --- | --- |
| `GET` catalog or roadmap (cache hit) | under 30 ms | In-process or Redis hit |
| `GET /v1/me/dashboard` | under 150 ms | Parallel fan-out, partial results |
| `PUT` topic progress | under 80 ms | Single guarded update plus outbox |
| `POST /v1/bookings` | under 120 ms | One transaction, exclusion constraint |
| `POST /v1/submissions` | under 150 ms | One transaction, outbox event |
| `GET /v1/mentors` (search v1) | under 250 ms | GIN plus filters |
| WebSocket message to local subscribers | under 5 ms | In-process hub |
| WebSocket message across nodes | under 50 ms | Via Redis pub/sub |
| Outbox event to consumer start | under 2 s | Polling interval and batch size tuned |
| Confidence recompute for one student and skill | under 20 ms | Pure function over a few rows |

Budgets are enforced by k6 thresholds in CI for the staging run, and by Prometheus alerts in production.

## 10. Review checklist for concurrent or performance-sensitive code

- [ ] Every goroutine has an owner, a bound and a stop condition tied to `ctx`.
- [ ] No lock is held across I/O. No shared mutable state without an owner.
- [ ] Concurrency limit is below the DB pool size. No parallel use of one connection or transaction.
- [ ] A benchmark exists if the code is on a hot path, and `-race` and `goleak` pass.
- [ ] Queries use indexes, batch where possible, return only needed columns.
- [ ] Failure of one part degrades gracefully instead of failing everything (where the product allows).
- [ ] Timeouts, limits and bounded buffers are explicit.
