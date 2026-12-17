package app

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// ProcessLogRepository stores and reads process-log entries inside the
// caller's transaction. The postgres adapter implements it.
type ProcessLogRepository interface {
	// FindByClient returns the entry an author already wrote with this
	// client id on this submission, or false when the client id is new.
	FindByClient(ctx context.Context, tx db.Tx, submissionID, authorID, clientID uuid.UUID) (domain.ProcessLogEntry, bool, error)
	InsertProcessLog(ctx context.Context, tx db.Tx, e domain.ProcessLogEntry) (domain.ProcessLogEntry, error)
	// ListProcessLog returns entries oldest first after the keyset position.
	ListProcessLog(ctx context.Context, tx db.Tx, submissionID uuid.UUID, afterCreatedAt *time.Time, afterID uuid.UUID, limit int32) ([]domain.ProcessLogEntry, error)
}

// ProcessLogPage is one page of process-log entries.
type ProcessLogPage struct {
	Items      []domain.ProcessLogEntry
	NextCursor *string
}

// ProcessLogKey is the keyset position in the process log. Rows are ordered
// by (created_at, id), so the key carries both.
type ProcessLogKey struct {
	CreatedAt string `json:"t"`
	ID        string `json:"i"`
}

// AppendProcessLog appends one entry. A retry with the same client id on the
// same submission returns the stored entry, so an offline replay never
// duplicates a row.
func (s *Service) AppendProcessLog(ctx context.Context, submissionID, callerID uuid.UUID, in domain.ProcessLogInput) (domain.ProcessLogEntry, error) {
	if s.opts.Tx == nil || s.opts.ProcessLog == nil || s.opts.Submissions == nil {
		return domain.ProcessLogEntry{}, apperr.Wrap(apperr.KindInternal, "internal_error", "the process log is not configured", nil)
	}
	if err := domain.ValidateProcessLog(in); err != nil {
		return domain.ProcessLogEntry{}, err
	}
	in.SubmissionID = submissionID
	in.AuthorID = callerID

	var out domain.ProcessLogEntry
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		sub, err := s.opts.Submissions.GetSubmission(ctx, tx, submissionID)
		if err != nil {
			return err
		}
		if sub.SubmittedBy != callerID {
			return domain.ErrSubmissionForbidden
		}
		if err := sub.LogOpen(); err != nil {
			return err
		}
		existing, found, err := s.opts.ProcessLog.FindByClient(ctx, tx, submissionID, callerID, in.ClientID)
		if err != nil {
			return err
		}
		if found {
			out = existing
			return nil
		}
		entry := domain.ProcessLogEntry{
			ID:           s.newID(),
			SubmissionID: submissionID,
			AuthorID:     callerID,
			ClientID:     in.ClientID,
			Kind:         in.Kind,
			Body:         domain.ProcessLogBody{Text: strings.TrimSpace(in.Text)},
			CreatedAt:    s.now(),
		}
		stored, err := s.opts.ProcessLog.InsertProcessLog(ctx, tx, entry)
		if err != nil {
			return err
		}
		out = stored
		return nil
	})
	if err != nil {
		return domain.ProcessLogEntry{}, err
	}
	return out, nil
}

// ListProcessLog returns one page of a submission's log, oldest first.
func (s *Service) ListProcessLog(ctx context.Context, submissionID, callerID uuid.UUID, admin bool, rawCursor string, limit int) (ProcessLogPage, error) {
	if s.opts.Tx == nil || s.opts.ProcessLog == nil || s.opts.Submissions == nil {
		return ProcessLogPage{}, apperr.Wrap(apperr.KindInternal, "internal_error", "the process log is not configured", nil)
	}
	limit = httpx.NormalizeLimit(limit)
	var key ProcessLogKey
	if rawCursor != "" {
		if err := httpx.DecodeCursor(rawCursor, &key); err != nil {
			return ProcessLogPage{}, err
		}
	}
	var afterCreatedAt *time.Time
	var afterID uuid.UUID
	if key.CreatedAt != "" {
		t, err := time.Parse(time.RFC3339Nano, key.CreatedAt)
		if err != nil {
			return ProcessLogPage{}, apperr.BadRequest("cursor is invalid")
		}
		afterCreatedAt = &t
	}
	if key.ID != "" {
		parsed, err := uuid.Parse(key.ID)
		if err != nil {
			return ProcessLogPage{}, apperr.BadRequest("cursor is invalid")
		}
		afterID = parsed
	}

	var page ProcessLogPage
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		sub, err := s.opts.Submissions.GetSubmission(ctx, tx, submissionID)
		if err != nil {
			return err
		}
		if !admin && sub.SubmittedBy != callerID {
			return domain.ErrSubmissionForbidden
		}
		// Fetch one extra row to know whether a next page exists.
		rows, err := s.opts.ProcessLog.ListProcessLog(ctx, tx, submissionID, afterCreatedAt, afterID, int32(limit+1)) //nolint:gosec
		if err != nil {
			return err
		}
		items := rows
		if len(items) > limit {
			items = items[:limit]
			last := items[len(items)-1]
			raw, encErr := httpx.EncodeCursor(ProcessLogKey{CreatedAt: last.CreatedAt.Format(time.RFC3339Nano), ID: last.ID.String()})
			if encErr != nil {
				return encErr
			}
			page.NextCursor = &raw
		}
		page.Items = items
		return nil
	})
	if err != nil {
		return ProcessLogPage{}, err
	}
	return page, nil
}
