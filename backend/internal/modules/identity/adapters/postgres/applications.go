package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	identitydb "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Applications implements app.ApplicationRepository.
type Applications struct{}

// Insert implements app.ApplicationRepository.
func (r *Applications) Insert(ctx context.Context, tx db.Tx, a domain.MentorApplication) error {
	payload, err := json.Marshal(a.Payload)
	if err != nil {
		return fmt.Errorf("identity: encode application payload: %w", err)
	}
	_, err = q(tx).InsertMentorApplication(ctx, identitydb.InsertMentorApplicationParams{
		ID:      a.ID,
		UserID:  a.UserID,
		Payload: payload,
	})
	if err != nil {
		return fmt.Errorf("identity: insert mentor application: %w", err)
	}
	return nil
}

// Get implements app.ApplicationRepository.
func (r *Applications) Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.MentorApplication, error) {
	row, err := q(tx).GetMentorApplication(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.MentorApplication{}, domain.ErrApplicationNotFound
	}
	if err != nil {
		return domain.MentorApplication{}, fmt.Errorf("identity: get mentor application: %w", err)
	}
	return toApplication(row)
}

// LatestForUser implements app.ApplicationRepository.
func (r *Applications) LatestForUser(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.MentorApplication, error) {
	row, err := q(tx).GetLatestMentorApplication(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.MentorApplication{}, domain.ErrApplicationNotFound
	}
	if err != nil {
		return domain.MentorApplication{}, fmt.Errorf("identity: latest mentor application: %w", err)
	}
	return toApplication(row)
}

// ListByState implements app.ApplicationRepository.
func (r *Applications) ListByState(ctx context.Context, tx db.Tx, state domain.ApplicationState, after *app.Cursor, limit int) ([]domain.MentorApplication, error) {
	params := identitydb.ListMentorApplicationsParams{
		State: string(state),
		Batch: int32(limit), // #nosec G115 -- the handler clamps the page size
	}
	if after != nil {
		params.AfterCreatedAt = pgtype.Timestamptz{Time: after.CreatedAt.UTC(), Valid: true}
		id := after.ID
		params.AfterID = &id
	}
	rows, err := q(tx).ListMentorApplications(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("identity: list mentor applications: %w", err)
	}
	out := make([]domain.MentorApplication, 0, len(rows))
	for _, row := range rows {
		a, err := toApplication(row)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

// Decide implements app.ApplicationRepository. The UPDATE only matches a
// submitted row, so a second decision returns false instead of overwriting.
func (r *Applications) Decide(ctx context.Context, tx db.Tx, a domain.MentorApplication) (bool, error) {
	_, err := q(tx).DecideMentorApplication(ctx, identitydb.DecideMentorApplicationParams{
		State:      string(a.State),
		ReviewedBy: a.ReviewedBy,
		Reason:     a.Reason,
		ID:         a.ID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("identity: decide mentor application: %w", err)
	}
	return true, nil
}

func toApplication(row identitydb.IdentityMentorApplication) (domain.MentorApplication, error) {
	var payload domain.ApplicationPayload
	if len(row.Payload) > 0 {
		if err := json.Unmarshal(row.Payload, &payload); err != nil {
			return domain.MentorApplication{}, fmt.Errorf("identity: decode application payload: %w", err)
		}
	}
	a := domain.MentorApplication{
		ID:         row.ID,
		UserID:     row.UserID,
		Payload:    payload,
		State:      domain.ApplicationState(row.State),
		ReviewedBy: row.ReviewedBy,
		Reason:     row.Reason,
		CreatedAt:  row.CreatedAt.UTC(),
	}
	if row.ReviewedAt.Valid {
		at := row.ReviewedAt.Time.UTC()
		a.ReviewedAt = &at
	}
	return a, nil
}
