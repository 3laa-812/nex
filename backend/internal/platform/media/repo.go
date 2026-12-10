package media

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
)

// State is a media_objects.state value.
type State string

// States the check constraint allows.
const (
	StatePending   State = "pending"
	StateAvailable State = "available"
	StateRejected  State = "rejected"
	StateDeleted   State = "deleted"
)

// Object is one row of platform.media_objects.
type Object struct {
	ID          uuid.UUID
	OwnerID     uuid.UUID
	Kind        Kind
	ObjectKey   string
	ContentType string
	SizeBytes   int64
	SHA256      []byte
	State       State
	CreatedAt   time.Time
	AvailableAt *time.Time
}

// CreateInput is a new upload the API registered before presigning it.
type CreateInput struct {
	ID          uuid.UUID
	OwnerID     uuid.UUID
	ObjectKey   string
	ContentType string
	SizeBytes   int64
	SHA256      []byte
	Kind        Kind
}

// Validate checks the row before it reaches the database.
func (in CreateInput) Validate() error {
	switch {
	case in.ID == uuid.Nil:
		return fmt.Errorf("%w: id is required", ErrInvalidUpload)
	case in.OwnerID == uuid.Nil:
		return fmt.Errorf("%w: owner id is required", ErrInvalidUpload)
	case !ValidObjectKey(in.ObjectKey):
		return fmt.Errorf("%w: object key %q must look like u/{user}/{yyyy}/{mm}/{uuid}", ErrInvalidUpload, in.ObjectKey)
	case in.SHA256 != nil && len(in.SHA256) != sha256.Size:
		return fmt.Errorf("%w: sha256 must be %d bytes", ErrInvalidUpload, sha256.Size)
	}
	return Upload{Kind: in.Kind, ContentType: in.ContentType, SizeBytes: in.SizeBytes}.Validate()
}

// Repository reads and writes platform.media_objects. It never owns a
// transaction: the API passes its own, the worker job runs standalone writes.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository returns a repository over pool.
func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

// Create inserts a pending row inside the caller's transaction.
func (r *Repository) Create(ctx context.Context, tx db.Tx, in CreateInput) (Object, error) {
	if err := in.Validate(); err != nil {
		return Object{}, err
	}
	row, err := platformdb.New(tx).InsertMediaObject(ctx, platformdb.InsertMediaObjectParams{
		ID:          in.ID,
		OwnerID:     in.OwnerID,
		Kind:        string(in.Kind),
		ObjectKey:   in.ObjectKey,
		ContentType: in.ContentType,
		SizeBytes:   in.SizeBytes,
		Sha256:      in.SHA256,
	})
	if err != nil {
		return Object{}, fmt.Errorf("media: insert %s: %w", in.ID, err)
	}
	return fromRow(row), nil
}

// Get returns one row, or ErrNotFound.
func (r *Repository) Get(ctx context.Context, id uuid.UUID) (Object, error) {
	row, err := platformdb.New(r.pool).GetMediaObject(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Object{}, ErrNotFound
	}
	if err != nil {
		return Object{}, fmt.Errorf("media: get %s: %w", id, err)
	}
	return fromRow(row), nil
}

// MarkAvailable flips a pending row to available and reports whether it
// changed. A replayed job reads false and does nothing.
func (r *Repository) MarkAvailable(ctx context.Context, id uuid.UUID) (bool, error) {
	n, err := platformdb.New(r.pool).MarkMediaAvailable(ctx, id)
	if err != nil {
		return false, fmt.Errorf("media: mark %s available: %w", id, err)
	}
	return n > 0, nil
}

// MarkRejected rejects a pending row and reports whether it changed.
func (r *Repository) MarkRejected(ctx context.Context, id uuid.UUID) (bool, error) {
	n, err := platformdb.New(r.pool).MarkMediaRejected(ctx, id)
	if err != nil {
		return false, fmt.Errorf("media: mark %s rejected: %w", id, err)
	}
	return n > 0, nil
}

// MarkDeleted hides a row that never became available. The sweep job deletes
// the object first, then calls this.
func (r *Repository) MarkDeleted(ctx context.Context, id uuid.UUID) (bool, error) {
	n, err := platformdb.New(r.pool).MarkMediaDeleted(ctx, id)
	if err != nil {
		return false, fmt.Errorf("media: mark %s deleted: %w", id, err)
	}
	return n > 0, nil
}

// ListPendingBefore returns pending uploads created before the cutoff, oldest
// first. platform.media.sweep uses it with a 24 h cutoff.
func (r *Repository) ListPendingBefore(ctx context.Context, before time.Time, limit int32) ([]Object, error) {
	if limit < 1 || limit > 1000 {
		return nil, fmt.Errorf("media: page size %d must be between 1 and 1000", limit)
	}
	rows, err := platformdb.New(r.pool).ListPendingMediaBefore(ctx, platformdb.ListPendingMediaBeforeParams{
		Before:   before.UTC(),
		PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("media: list pending: %w", err)
	}
	out := make([]Object, 0, len(rows))
	for _, row := range rows {
		out = append(out, fromRow(row))
	}
	return out, nil
}

func fromRow(row platformdb.PlatformMediaObject) Object {
	o := Object{
		ID:          row.ID,
		OwnerID:     row.OwnerID,
		Kind:        Kind(row.Kind),
		ObjectKey:   row.ObjectKey,
		ContentType: row.ContentType,
		SizeBytes:   row.SizeBytes,
		SHA256:      row.Sha256,
		State:       State(row.State),
		CreatedAt:   row.CreatedAt.UTC(),
	}
	if row.AvailableAt.Valid {
		t := row.AvailableAt.Time.UTC()
		o.AvailableAt = &t
	}
	return o
}
