package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	missiondb "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// FindByClient implements the app port.
func (s *Store) FindByClient(ctx context.Context, tx db.Tx, submissionID, authorID, clientID uuid.UUID) (domain.ProcessLogEntry, bool, error) {
	row, err := s.q.WithTx(tx).FindProcessLogByClient(ctx, missiondb.FindProcessLogByClientParams{
		SubmissionID: submissionID,
		AuthorID:     authorID,
		ClientID:     clientID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ProcessLogEntry{}, false, nil
	}
	if err != nil {
		return domain.ProcessLogEntry{}, false, err
	}
	entry, err := toProcessLogEntry(row.ID, row.SubmissionID, row.AuthorID, row.ClientID, row.Kind, row.Body, row.CreatedAt)
	if err != nil {
		return domain.ProcessLogEntry{}, false, err
	}
	return entry, true, nil
}

// InsertProcessLog implements the app port.
func (s *Store) InsertProcessLog(ctx context.Context, tx db.Tx, e domain.ProcessLogEntry) (domain.ProcessLogEntry, error) {
	body, err := json.Marshal(e.Body)
	if err != nil {
		return domain.ProcessLogEntry{}, err
	}
	row, err := s.q.WithTx(tx).InsertProcessLog(ctx, missiondb.InsertProcessLogParams{
		ID:           e.ID,
		SubmissionID: e.SubmissionID,
		AuthorID:     e.AuthorID,
		ClientID:     e.ClientID,
		Kind:         string(e.Kind),
		Body:         body,
		CreatedAt:    e.CreatedAt,
	})
	if err != nil {
		return domain.ProcessLogEntry{}, err
	}
	return toProcessLogEntry(row.ID, row.SubmissionID, row.AuthorID, row.ClientID, row.Kind, row.Body, row.CreatedAt)
}

// ListProcessLog implements the app port.
func (s *Store) ListProcessLog(ctx context.Context, tx db.Tx, submissionID uuid.UUID, afterCreatedAt *time.Time, afterID uuid.UUID, limit int32) ([]domain.ProcessLogEntry, error) {
	params := missiondb.ListProcessLogPageParams{
		SubmissionID: submissionID,
		PageLimit:    limit,
	}
	if afterCreatedAt != nil {
		params.AfterCreatedAt = pgtype.Timestamptz{Time: *afterCreatedAt, Valid: true}
		if afterID != uuid.Nil {
			params.AfterID = &afterID
		}
	}
	rows, err := s.q.WithTx(tx).ListProcessLogPage(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ProcessLogEntry, 0, len(rows))
	for _, r := range rows {
		entry, err := toProcessLogEntry(r.ID, r.SubmissionID, r.AuthorID, r.ClientID, r.Kind, r.Body, r.CreatedAt)
		if err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, nil
}

func toProcessLogEntry(id, submissionID, authorID, clientID uuid.UUID, kind string, body json.RawMessage, createdAt time.Time) (domain.ProcessLogEntry, error) {
	entry := domain.ProcessLogEntry{
		ID:           id,
		SubmissionID: submissionID,
		AuthorID:     authorID,
		ClientID:     clientID,
		Kind:         domain.ProcessLogKind(kind),
		CreatedAt:    createdAt,
	}
	if err := json.Unmarshal(body, &entry.Body); err != nil {
		return domain.ProcessLogEntry{}, err
	}
	return entry, nil
}
