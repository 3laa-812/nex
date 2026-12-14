package app

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// SnapshotRepository reads a submission and stores its snapshot key.
type SnapshotRepository interface {
	GetSubmission(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Submission, error)
	SetSnapshotKey(ctx context.Context, tx db.Tx, id uuid.UUID, key string) (bool, error)
}

// RepoArchiver downloads the repository at one commit and returns the archive.
// The caller closes the reader.
type RepoArchiver interface {
	Archive(ctx context.Context, repoURL, commitSHA string) (io.ReadSeekCloser, int64, error)
}

// SnapshotStore writes the archive into object storage.
type SnapshotStore interface {
	Put(ctx context.Context, key, contentType string, body io.ReadSeeker, size int64) error
}

// SnapshotSubmission copies the repository at the submitted commit into object
// storage and records the key on the submission. It reports whether it wrote a
// key. A submission that already has one is left alone, so a retried job
// changes nothing.
func (s *Service) SnapshotSubmission(ctx context.Context, id uuid.UUID) (bool, error) {
	if s.opts.Tx == nil || s.opts.Snapshots == nil {
		return false, apperr.Wrap(apperr.KindInternal, "internal_error", "snapshots are not configured", nil)
	}
	var sub domain.Submission
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		sub, err = s.opts.Snapshots.GetSubmission(ctx, tx, id)
		return err
	})
	if err != nil {
		return false, err
	}
	if sub.SnapshotKey != nil {
		return false, nil
	}
	if sub.RepoURL == nil || sub.CommitSHA == nil {
		return false, domain.ErrNoRepository
	}
	if s.opts.Archives == nil || s.opts.SnapshotStore == nil {
		return false, apperr.Wrap(apperr.KindInternal, "internal_error", "snapshot storage is not configured", nil)
	}

	// The download runs outside a transaction: it is slow and it must not hold
	// a row lock.
	body, size, err := s.opts.Archives.Archive(ctx, *sub.RepoURL, *sub.CommitSHA)
	if err != nil {
		return false, fmt.Errorf("mission: download repository of %s: %w", sub.ID, err)
	}
	defer func() { _ = body.Close() }()

	key := domain.SnapshotObjectKey(sub.ID, *sub.CommitSHA)
	if err := s.opts.SnapshotStore.Put(ctx, key, domain.SnapshotContentType, body, size); err != nil {
		return false, fmt.Errorf("mission: store snapshot of %s: %w", sub.ID, err)
	}

	var stored bool
	err = s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		stored, err = s.opts.Snapshots.SetSnapshotKey(ctx, tx, id, key)
		return err
	})
	if err != nil {
		return false, err
	}
	return stored, nil
}
