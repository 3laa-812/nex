// Package postgres provides admin support.
package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	admindb "github.com/3laa-812/nex/backend/internal/modules/admin/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/admin/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Reports is part of the admin module.
type Reports struct{}

// Insert implements the admin operation.
func (r *Reports) Insert(ctx context.Context, tx db.Tx, rep domain.Report) error {
	var created *time.Time
	if !rep.CreatedAt.IsZero() {
		t := rep.CreatedAt.UTC()
		created = &t
	}
	details := rep.Details
	_, err := q(tx).InsertReport(ctx, admindb.InsertReportParams{
		ID:         rep.ID,
		ReporterID: rep.ReporterID,
		TargetType: string(rep.TargetType),
		TargetID:   rep.TargetID,
		Reason:     rep.Reason,
		Details:    details,
		CreatedAt:  created,
	})
	return err
}

// Get implements the admin operation.
func (r *Reports) Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Report, error) {
	row, err := q(tx).GetReport(ctx, id)
	if err != nil {
		return domain.Report{}, err
	}
	return toReport(row), nil
}

// List implements the admin operation.
func (r *Reports) List(ctx context.Context, tx db.Tx, state *string, limit int, cursorCreated *time.Time, cursorID *uuid.UUID) ([]domain.Report, error) {
	var st *string
	if state != nil && *state != "" {
		s := *state
		st = &s
	}
	var cc pgtype.Timestamptz
	if cursorCreated != nil {
		cc = pgtype.Timestamptz{Time: cursorCreated.UTC(), Valid: true}
	}
	rows, err := q(tx).ListReports(ctx, admindb.ListReportsParams{
		State:         st,
		CursorCreated: cc,
		CursorID:      cursorID,
		Limit:         int32(limit), // #nosec G115 -- limit bounded
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Report, 0, len(rows))
	for _, row := range rows {
		out = append(out, toReport(row))
	}
	return out, nil
}

// CountByState counts reports in a state.
func (r *Reports) CountByState(ctx context.Context, tx db.Tx, state string) (int, error) {
	n, err := q(tx).CountReportsByState(ctx, state)
	return int(n), err
}

// UpdateState implements the admin operation.
func (r *Reports) UpdateState(ctx context.Context, tx db.Tx, id uuid.UUID, state domain.ReportState, handledBy *uuid.UUID, handledAt *time.Time) error {
	var ha pgtype.Timestamptz
	if handledAt != nil {
		ha = pgtype.Timestamptz{Time: handledAt.UTC(), Valid: true}
	}
	return q(tx).UpdateReportState(ctx, admindb.UpdateReportStateParams{
		ID:        id,
		State:     string(state),
		HandledBy: handledBy,
		HandledAt: ha,
	})
}

func toReport(row admindb.AdminReport) domain.Report {
	rep := domain.Report{
		ID:         row.ID,
		ReporterID: row.ReporterID,
		TargetType: domain.ReportTargetType(row.TargetType),
		TargetID:   row.TargetID,
		Reason:     row.Reason,
		Details:    row.Details,
		State:      domain.ReportState(row.State),
		HandledBy:  row.HandledBy,
		CreatedAt:  row.CreatedAt.UTC(),
	}
	if row.HandledAt.Valid {
		t := row.HandledAt.Time.UTC()
		rep.HandledAt = &t
	}
	return rep
}
