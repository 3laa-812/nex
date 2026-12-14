package media

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Service implements upload presign and completion.
type Service struct {
	tx           db.TxRunner
	repo         *Repository
	store        *Store
	jobs         JobInserter
	dailyUploads int
}

// NewService builds the upload service. jobs may be nil in tests that never
// complete an upload. dailyUploads is the number of presigns an owner may make
// in 24 h.
func NewService(tx db.TxRunner, repo *Repository, store *Store, jobs JobInserter, dailyUploads int) *Service {
	return &Service{tx: tx, repo: repo, store: store, jobs: jobs, dailyUploads: dailyUploads}
}

// Presign checks the owner's quota, creates the pending row and returns a
// signed PUT.
func (s *Service) Presign(ctx context.Context, ownerID uuid.UUID, in Upload) (uuid.UUID, Presigned, error) {
	if err := in.Validate(); err != nil {
		return uuid.Nil, Presigned{}, err
	}
	in.ContentType = strings.ToLower(strings.TrimSpace(in.ContentType))
	id := uuid.New()
	key := ObjectKey(ownerID, id, time.Now())
	since := time.Now().Add(-quotaWindow)
	// The advisory lock keeps the quota check and the insert atomic, so two
	// parallel presigns cannot both take the last slot.
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.repo.LockOwner(ctx, tx, ownerID); err != nil {
			return err
		}
		uploads, err := s.repo.CountCreatedSince(ctx, tx, ownerID, since)
		if err != nil {
			return err
		}
		staged, err := s.repo.SumStagedBytes(ctx, tx, ownerID)
		if err != nil {
			return err
		}
		if err := checkQuota(s.dailyUploads, uploads, staged, in.SizeBytes); err != nil {
			return err
		}
		_, err = s.repo.Create(ctx, tx, CreateInput{
			ID:          id,
			OwnerID:     ownerID,
			ObjectKey:   key,
			ContentType: in.ContentType,
			SizeBytes:   in.SizeBytes,
			Kind:        in.Kind,
		})
		return err
	})
	if err != nil {
		return uuid.Nil, Presigned{}, err
	}
	put, err := s.store.PresignPut(key, in.ContentType, 0)
	if err != nil {
		// The pending row stays; the sweep deletes it after 24 h.
		return uuid.Nil, Presigned{}, err
	}
	return id, put, nil
}

// Complete enqueues processing for the caller's pending upload. A retry after
// processing started returns the current row and does nothing.
func (s *Service) Complete(ctx context.Context, ownerID, id uuid.UUID) (Object, error) {
	obj, err := s.repo.Get(ctx, id)
	if err != nil {
		return Object{}, err
	}
	if obj.OwnerID != ownerID {
		return Object{}, ErrNotFound
	}
	if obj.State != StatePending {
		return obj, nil
	}
	if s.jobs == nil {
		return Object{}, errors.New("media: job client is not configured")
	}
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return EnqueueProcess(ctx, s.jobs, tx, id)
	})
	if err != nil {
		return Object{}, err
	}
	return obj, nil
}
