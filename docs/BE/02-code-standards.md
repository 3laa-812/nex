# 02 — Code Standards (Clean Go)

These rules make the codebase boring, readable and safe. The reference slice in section 12 shows every rule applied once. Copy its shape for new use cases.

> Concurrency, performance and profiling rules are in `12-go-concurrency-performance.md`. They apply on top of these standards.

## 1. Principles

1. **Clarity beats cleverness.** Code is read far more than written. Prefer the obvious solution.
2. **Domain first.** Business rules live in `domain` as plain Go, testable without a database.
3. **Explicit over implicit.** No globals, no `init()` wiring, no reflection magic, no hidden I/O.
4. **Small units.** Functions do one thing. A function that needs a comment to explain its sections should be split.
5. **Fail loudly at the edge, handle errors precisely inside.**
6. **Make illegal states unrepresentable** with types, constructors and constraints.

## 2. Naming and packages

- Packages: short, lowercase, singular, no underscores, named for what they provide (`booking`, not `bookingmanager`). No `util`, `common`, `helpers`, `base`.
- Exported names carry meaning without repeating the package (`mentoring.Service`, not `mentoring.MentoringService`).
- Interfaces: named for behaviour (`BookingRepository`, `Clock`). Define them in the **consumer** package, keep them small (one to five methods).
- Constructors: `NewX(deps...) *X`. Required dependencies are parameters, optional ones use a small options struct.
- Files named for the concept they hold (`booking.go`, `availability.go`), not for the layer (`models.go`, `types.go`).
- Acronyms keep case (`ID`, `URL`, `HTTP`, `JWT`). Receivers are short (`b *Booking`), consistent per type.
- Constants and enums: typed string constants for states, with a `Valid()` method.

## 3. Errors

Three kinds of error, handled in one place.

**Domain errors** are sentinel or typed errors in `domain` (`ErrSlotTaken`, `ErrInvalidTransition`). They describe business outcomes.

**Application errors** use the shared `apperr` package, which classifies errors by kind so transport layers can map them without guessing.

```go
package apperr

type Kind int

const (
	KindInternal Kind = iota
	KindValidation       // 400/422
	KindUnauthorized     // 401
	KindForbidden        // 403
	KindNotFound         // 404
	KindConflict         // 409
	KindPreconditionFailed // 412
	KindRateLimited      // 429
	KindUnavailable      // 503
)

type Error struct {
	Kind    Kind
	Code    string // stable machine code, e.g. "slot_taken"
	Message string // safe, human readable
	Fields  map[string]string
	Err     error // wrapped cause, never shown to clients
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }
func (e *Error) Unwrap() error { return e.Err }

func Conflict(code, msg string) *Error { return &Error{Kind: KindConflict, Code: code, Message: msg} }
func Validation(fields map[string]string) *Error {
	return &Error{Kind: KindValidation, Code: "validation_failed", Message: "Invalid request", Fields: fields}
}
func Wrap(kind Kind, code, msg string, cause error) *Error {
	return &Error{Kind: kind, Code: code, Message: msg, Err: cause}
}
```

Rules:

- Wrap with context: `fmt.Errorf("insert booking: %w", err)`. Never discard the cause.
- Check with `errors.Is` and `errors.As`, never compare strings.
- The Postgres adapter translates driver errors (`23P01`, `23505`, `40001`) into domain or `apperr` errors. Raw driver errors never leave the adapter.
- The HTTP error mapper (`platform/httpx`) is the **only** place that turns errors into responses. Unknown errors become `500 internal_error` with the request id, details go to logs only.
- Do not use `panic` except for programmer errors at startup (for example a missing required embedded file).

## 4. Context, time and identity

- `ctx context.Context` is always the first parameter of functions that do I/O or can block.
- Never store a context in a struct. Never pass `nil` as a context.
- Time comes from `clock.Clock` (`Now() time.Time`), identifiers from `id.Generator` (UUIDv7). `domain` and `app` never call `time.Now()` or generate ids directly, which keeps tests deterministic.
- All timestamps are UTC internally, rendered with a time zone only at the edge.

## 5. Dependency injection

Constructor injection only. `cmd/*/main.go` builds the object graph, passes interfaces down, starts servers and workers, and handles signals. No DI framework.

```go
func main() {
	cfg := config.MustLoad()
	log := obs.NewLogger(cfg)
	pool := db.MustConnect(cfg.Database)
	tx := db.NewTxRunner(pool)
	// ... build modules ...
	srv := httpx.NewServer(cfg.HTTP, router)
	run.Until(signalContext(), srv, workers)   // graceful shutdown
}
```

## 6. Interfaces and types

- Accept interfaces, return concrete types. Define an interface only where a second implementation or a test double is needed.
- Use value objects for validated concepts (`Handle`, `TimeRange`, `Money`) with constructors that validate.
- Prefer composition over inheritance-like embedding. Embed only to promote behaviour intentionally.
- Zero values should be useful or clearly invalid. Use pointers for optional fields in DTOs, not sentinel values.
- Generics sparingly: for containers, pagination helpers and typed caches, not to hide domain logic.

## 7. Logging

- `log/slog` JSON. Pass `*slog.Logger` through constructors. Use `InfoContext(ctx, ...)` so trace and request ids attach automatically.
- Log events and outcomes with ids (`booking_id`, `student_id`), never personal data, tokens or request bodies.
- Levels: `Debug` for developer detail, `Info` for state changes worth auditing, `Warn` for degraded but handled, `Error` for failures needing attention. One log per failure at the place it is handled, not at every layer it passes through.

## 8. SQL and persistence

- SQL lives in `.sql` files under the module's adapter, compiled by `sqlc`. Query names state intent: `InsertBooking`, `ListUpcomingByStudent`.
- Explicit column lists. Parameters only, never string concatenation.
- Repositories expose domain-oriented methods, not table-oriented ones, and accept a transaction handle.
- Map between sqlc rows and domain entities in the adapter. Domain types never carry `db` tags.
- Every list query is keyset-paginated with a stable `(created_at, id)` or domain-specific ordering.
- Optimistic locking: `UPDATE ... WHERE id = $1 AND version = $2` and check rows affected.

## 9. HTTP

- Handlers implement the interface generated by `oapi-codegen` from `api/openapi.yaml`. The contract is written first.
- A handler does four things: decode and validate, build a command, call one use case, encode the response or error.
- DTOs are separate from domain entities. Mapping functions are explicit and tested.
- Validation: structural checks in the handler layer, business validation in the domain.
- Authorization: role check at the route, ownership or policy check inside the use case through a `Policy` function, covered by table tests.

## 10. Comments and documentation

- Comment **why**, not what. Exported identifiers get a one-line doc comment starting with the name.
- No commented-out code. No TODO without an issue id (`TODO(M10-T4): ...`).
- Architecture-level decisions go to ADRs. Behavioural rules go to `05-domain-rules.md`.

## 11. Style and lint

- `gofmt`, `goimports`. Line length is not enforced, but keep functions under about 40 lines and cyclomatic complexity under 12.
- Linters enabled (see `10-scaffold-configs.md`): `govet`, `staticcheck`, `errcheck`, `errorlint`, `gosec`, `revive`, `gocritic`, `bodyclose`, `sqlclosecheck`, `contextcheck`, `noctx`, `depguard`, `exhaustive`, `testifylint`, `unparam`, `ineffassign`, `unused`.
- Tests are table-driven, named by behaviour (`TestBooking_Confirm_RejectsExpiredHold`).

## 12. Reference slice: place a booking hold

One use case across every layer. New use cases follow this shape.

**domain/booking.go**

```go
package domain

import (
	"errors"
	"time"

	"github.com/ORG/nex-backend/internal/platform/id"
)

type BookingState string

const (
	BookingHeld      BookingState = "held"
	BookingConfirmed BookingState = "confirmed"
	BookingExpired   BookingState = "expired"
	BookingCancelled BookingState = "cancelled"
)

var (
	ErrSlotTaken         = errors.New("slot already taken")
	ErrInvalidTransition = errors.New("invalid booking state transition")
	ErrHoldExpired       = errors.New("booking hold expired")
	ErrInvalidWindow     = errors.New("invalid booking window")
)

// TimeRange is a half-open interval [Start, End). Back-to-back ranges do not overlap.
type TimeRange struct{ Start, End time.Time }

func NewTimeRange(start, end time.Time) (TimeRange, error) {
	if !end.After(start) {
		return TimeRange{}, ErrInvalidWindow
	}
	return TimeRange{Start: start.UTC(), End: end.UTC()}, nil
}

type Booking struct {
	ID            id.ID
	MentorID      id.ID
	StudentID     id.ID
	Window        TimeRange
	State         BookingState
	HoldExpiresAt *time.Time
	Version       int
}

var allowed = map[BookingState][]BookingState{
	BookingHeld:      {BookingConfirmed, BookingExpired, BookingCancelled},
	BookingConfirmed: {BookingCancelled},
}

func (b *Booking) transition(to BookingState) error {
	for _, s := range allowed[b.State] {
		if s == to {
			b.State = to
			return nil
		}
	}
	return ErrInvalidTransition
}

func NewHeldBooking(newID, mentor, student id.ID, w TimeRange, now time.Time, ttl time.Duration) Booking {
	exp := now.Add(ttl)
	return Booking{ID: newID, MentorID: mentor, StudentID: student, Window: w, State: BookingHeld, HoldExpiresAt: &exp}
}

func (b *Booking) Confirm(now time.Time) error {
	if b.State == BookingHeld && b.HoldExpiresAt != nil && !now.Before(*b.HoldExpiresAt) {
		return ErrHoldExpired
	}
	return b.transition(BookingConfirmed)
}
```

**app/service.go** (use case, transaction boundary, outbox)

```go
package app

type BookingRepository interface {
	ExpireHolds(ctx context.Context, tx db.Tx, mentor id.ID, w domain.TimeRange) error
	Insert(ctx context.Context, tx db.Tx, b domain.Booking) error // returns domain.ErrSlotTaken on overlap
}

type Service struct {
	tx    db.TxRunner
	repo  BookingRepository
	out   outbox.Appender
	clock clock.Clock
	ids   id.Generator
	cfg   Config // HoldTTL, MaxSessionMinutes, MinNotice
	log   *slog.Logger
}

type HoldCommand struct {
	Principal auth.Principal
	MentorID  id.ID
	Start     time.Time
	Minutes   int
}

func (s *Service) Hold(ctx context.Context, cmd HoldCommand) (BookingView, error) {
	now := s.clock.Now()
	if err := s.validate(cmd, now); err != nil {
		return BookingView{}, err
	}
	w, err := domain.NewTimeRange(cmd.Start, cmd.Start.Add(time.Duration(cmd.Minutes)*time.Minute))
	if err != nil {
		return BookingView{}, apperr.Validation(map[string]string{"start": "invalid window"})
	}
	b := domain.NewHeldBooking(s.ids.New(), cmd.MentorID, cmd.Principal.UserID, w, now, s.cfg.HoldTTL)

	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.repo.ExpireHolds(ctx, tx, b.MentorID, b.Window); err != nil {
			return fmt.Errorf("expire holds: %w", err)
		}
		if err := s.repo.Insert(ctx, tx, b); err != nil {
			return fmt.Errorf("insert booking: %w", err)
		}
		return s.out.Append(ctx, tx, events.BookingHeld(b, now))
	})
	switch {
	case errors.Is(err, domain.ErrSlotTaken):
		return BookingView{}, apperr.Conflict("slot_taken", "This time is no longer available")
	case err != nil:
		return BookingView{}, err
	}
	s.log.InfoContext(ctx, "booking held", "booking_id", b.ID, "mentor_id", b.MentorID)
	return toView(b), nil
}
```

**adapters/postgres/repo.go** (translates the constraint violation)

```go
func (r *Repo) Insert(ctx context.Context, tx db.Tx, b domain.Booking) error {
	err := r.q(tx).InsertBooking(ctx, sqlcgen.InsertBookingParams{
		ID: b.ID.UUID(), MentorID: b.MentorID.UUID(), StudentID: b.StudentID.UUID(),
		During: toRange(b.Window), State: string(b.State), HoldExpiresAt: b.HoldExpiresAt,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23P01" { // exclusion_violation
		return domain.ErrSlotTaken
	}
	return err
}
```

**adapters/http/handler.go** (thin)

```go
func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request, params api.CreateBookingParams) {
	var body api.CreateBookingRequest
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	view, err := h.svc.Hold(r.Context(), app.HoldCommand{
		Principal: auth.MustPrincipal(r.Context()),
		MentorID:  id.FromUUID(body.MentorId),
		Start:     body.Start,
		Minutes:   body.Minutes,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toBookingResponse(view))
}
```

**Test (table-driven, domain)**

```go
func TestBooking_Confirm(t *testing.T) {
	now := time.Date(2027, 1, 10, 10, 0, 0, 0, time.UTC)
	held := func(exp time.Time) domain.Booking {
		return domain.Booking{State: domain.BookingHeld, HoldExpiresAt: &exp}
	}
	tests := []struct {
		name    string
		booking domain.Booking
		wantErr error
	}{
		{"confirms an active hold", held(now.Add(5 * time.Minute)), nil},
		{"rejects an expired hold", held(now.Add(-time.Second)), domain.ErrHoldExpired},
		{"rejects confirming a cancelled booking", domain.Booking{State: domain.BookingCancelled}, domain.ErrInvalidTransition},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := tc.booking
			err := b.Confirm(now)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
```

## 13. Anti-patterns that fail review

- Business rules in handlers or SQL triggers (other than the documented invariant triggers).
- Repositories that return database models to the app layer.
- `interface{}` or `any` in domain signatures.
- Fat service structs with many unrelated methods. Split by use case or sub-domain.
- Returning `(nil, nil)`. Return a typed not-found error instead.
- Boolean flags that change a function's behaviour. Make two functions.
- Mocking everything. Prefer real Postgres integration tests for repositories and in-memory fakes for ports.
