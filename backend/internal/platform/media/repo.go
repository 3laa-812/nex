package media

import (
	"context"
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

// ScanState is the result of the type check and scan.
type ScanState string

// Scan states the check constraint allows.
const (
	ScanPending ScanState = "pending"
	ScanPassed  ScanState = "passed"
	ScanFailed  ScanState = "failed"
	ScanSkipped ScanState = "skipped"
)

// Object is one row of platform.media_objects.
type Object struct {
	ID           uuid.UUID
	OwnerID      uuid.UUID
	Kind         Kind
	ObjectKey    string
	ContentType  string
	SizeBytes    int64
	State        State
	ScanState    ScanState
	ThumbnailKey *string
	CreatedAt    time.Time
	AvailableAt  *time.Time
}

// CreateInput is a new upload the API registered before presigning it.
type CreateInput struct {
	ID          uuid.UUID
	OwnerID     uuid.UUID
	ObjectKey   string
	ContentType string
	SizeBytes   int64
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

// LockOwner serialises uploads for one owner, so a quota check and its insert
// see the same rows. The lock ends with the transaction.
func (r *Repository) LockOwner(ctx context.Context, tx db.Tx, ownerID uuid.UUID) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", ownerID.String()); err != nil {
		return fmt.Errorf("media: lock owner %s: %w", ownerID, err)
	}
	return nil
}

// CountCreatedSince counts the owner's uploads created at or after since.
func (r *Repository) CountCreatedSince(ctx context.Context, tx db.Tx, ownerID uuid.UUID, since time.Time) (int64, error) {
	n, err := platformdb.New(tx).CountMediaCreatedSince(ctx, platformdb.CountMediaCreatedSinceParams{
		OwnerID: ownerID,
		Since:   since.UTC(),
	})
	if err != nil {
		return 0, fmt.Errorf("media: count uploads of %s: %w", ownerID, err)
	}
	return n, nil
}

// SumStagedBytes totals the owner's pending and available uploads.
func (r *Repository) SumStagedBytes(ctx context.Context, tx db.Tx, ownerID uuid.UUID) (int64, error) {
	n, err := platformdb.New(tx).SumStagedMediaBytes(ctx, ownerID)
	if err != nil {
		return 0, fmt.Errorf("media: sum uploads of %s: %w", ownerID, err)
	}
	return n, nil
}

// AttachToSubmission links available uploads of owner to a submission inside
// the caller's transaction and returns the total bytes. It locks each row, so
// two submissions cannot claim the same upload, and it rejects a row that is
// missing, not available, already linked or owned by someone else.
func (r *Repository) AttachToSubmission(ctx context.Context, tx db.Tx, ownerID, submissionID uuid.UUID, ids []uuid.UUID) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	q := platformdb.New(tx)
	var total int64
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			return 0, fmt.Errorf("%w: upload id is required", ErrInvalidUpload)
		}
		if _, dup := seen[id]; dup {
			return 0, fmt.Errorf("%w: upload %s is listed twice", ErrInvalidUpload, id)
		}
		seen[id] = struct{}{}
		row, err := q.LockMediaForSubmission(ctx, platformdb.LockMediaForSubmissionParams{ID: id, OwnerID: ownerID})
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%w: upload %s", ErrMediaUnavailable, id)
		}
		if err != nil {
			return 0, fmt.Errorf("media: lock %s: %w", id, err)
		}
		n, err := q.AttachMediaToSubmission(ctx, platformdb.AttachMediaToSubmissionParams{
			SubmissionID: &submissionID,
			ID:           id,
		})
		if err != nil {
			return 0, fmt.Errorf("media: attach %s: %w", id, err)
		}
		if n == 0 {
			return 0, fmt.Errorf("%w: upload %s was linked by another request", ErrMediaUnavailable, id)
		}
		total += row.SizeBytes
	}
	return total, nil
}

// MarkAvailable flips a pending row to available and reports whether it
// changed. A replayed job reads false and does nothing.
func (r *Repository) MarkAvailable(ctx context.Context, id uuid.UUID, scan ScanState) (bool, error) {
	n, err := platformdb.New(r.pool).MarkMediaAvailable(ctx, platformdb.MarkMediaAvailableParams{ID: id, ScanState: string(scan)})
	if err != nil {
		return false, fmt.Errorf("media: mark %s available: %w", id, err)
	}
	return n > 0, nil
}

// UpdateSizeBytes corrects the stored size after the processing job re-encodes
// an object (metadata strip). It is safe to call on any state.
func (r *Repository) UpdateSizeBytes(ctx context.Context, id uuid.UUID, size int64) error {
	if err := platformdb.New(r.pool).UpdateMediaSizeBytes(ctx, platformdb.UpdateMediaSizeBytesParams{
		ID:        id,
		SizeBytes: size,
	}); err != nil {
		return fmt.Errorf("media: update size %s: %w", id, err)
	}
	return nil
}

// SetThumbnail records the key of the thumbnail written next to the original
// object. It is safe to call on any state.
func (r *Repository) SetThumbnail(ctx context.Context, id uuid.UUID, key string) error {
	if err := platformdb.New(r.pool).SetMediaThumbnail(ctx, platformdb.SetMediaThumbnailParams{
		ID:           id,
		ThumbnailKey: &key,
	}); err != nil {
		return fmt.Errorf("media: set thumbnail %s: %w", id, err)
	}
	return nil
}

// MarkRejected rejects a pending row and reports whether it changed.
func (r *Repository) MarkRejected(ctx context.Context, id uuid.UUID, scan ScanState) (bool, error) {
	n, err := platformdb.New(r.pool).MarkMediaRejected(ctx, platformdb.MarkMediaRejectedParams{ID: id, ScanState: string(scan)})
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

// ListByOwner returns all non-deleted media objects owned by ownerID inside tx.
// Used by the user.purge consumer (D-05).
func (r *Repository) ListByOwner(ctx context.Context, tx db.Tx, ownerID uuid.UUID) ([]Object, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, owner_id, object_key, thumbnail_key, state
		FROM platform.media_objects
		WHERE owner_id = $1 AND state <> 'deleted'
	`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("media: list by owner: %w", err)
	}
	defer rows.Close()
	var out []Object
	for rows.Next() {
		var o Object
		if err := rows.Scan(&o.ID, &o.OwnerID, &o.ObjectKey, &o.ThumbnailKey, &o.State); err != nil {
			return nil, fmt.Errorf("media: scan by owner: %w", err)
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// MarkDeletedTx marks an object deleted inside the caller's transaction.
func (r *Repository) MarkDeletedTx(ctx context.Context, tx db.Tx, id uuid.UUID) error {
	_, err := tx.Exec(ctx, `UPDATE platform.media_objects SET state = 'deleted', updated_at = now() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("media: mark deleted tx: %w", err)
	}
	return nil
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
		ID:           row.ID,
		OwnerID:      row.OwnerID,
		Kind:         Kind(row.Kind),
		ObjectKey:    row.ObjectKey,
		ContentType:  row.ContentType,
		SizeBytes:    row.SizeBytes,
		State:        State(row.State),
		ScanState:    ScanState(row.ScanState),
		ThumbnailKey: row.ThumbnailKey,
		CreatedAt:    row.CreatedAt.UTC(),
	}
	if row.AvailableAt.Valid {
		t := row.AvailableAt.Time.UTC()
		o.AvailableAt = &t
	}
	return o
}
