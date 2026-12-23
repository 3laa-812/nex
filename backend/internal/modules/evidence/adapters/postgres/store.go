// Package postgres is the evidence persistence adapter.
package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	evidencedb "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Store implements the evidence app repository.
type Store struct {
	pool *pgxpool.Pool
	q    *evidencedb.Queries
}

// NewStore creates a Store.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: evidencedb.New(pool)}
}

// InsertItem implements the app port. The ledger is append-only; the database
// trigger rejects any update or delete afterwards.
func (s *Store) InsertItem(ctx context.Context, tx db.Tx, item domain.Item) (domain.Item, error) {
	row, err := s.q.WithTx(tx).InsertEvidenceItem(ctx, evidencedb.InsertEvidenceItemParams{
		ID:           item.ID,
		StudentID:    item.StudentID,
		SkillID:      item.SkillID,
		Kind:         string(item.Kind),
		ReviewID:     item.ReviewID,
		SubmissionID: item.SubmissionID,
		ReviewerID:   item.ReviewerID,
		Level:        int16(item.Level),
		OccurredAt:   item.OccurredAt,
		ContentHash:  item.ContentHash,
		SupersedesID: item.SupersedesID,
	})
	if err != nil {
		return domain.Item{}, err
	}
	return toItem(row), nil
}

// ListByStudentSkill returns one student's evidence for one skill, newest
// first. The confidence engine walks this.
func (s *Store) ListByStudentSkill(ctx context.Context, studentID, skillID uuid.UUID) ([]domain.Item, error) {
	rows, err := s.q.ListEvidenceByStudentSkill(ctx, evidencedb.ListEvidenceByStudentSkillParams{
		StudentID: studentID,
		SkillID:   skillID,
	})
	if err != nil {
		return nil, err
	}
	return toItems(rows), nil
}

// ListEvidenceByStudent implements app.ConfidenceRepository.
func (s *Store) ListEvidenceByStudent(ctx context.Context, _ db.Tx, studentID uuid.UUID) ([]domain.Item, error) {
	return s.ListByStudent(ctx, studentID)
}

// EligiblePeers implements app.PeerReader. It returns students with a
// verified evidence row at level 2 or more in one of the mission skills.
func (s *Store) EligiblePeers(ctx context.Context, tx db.Tx, skillIDs []uuid.UUID, limit int) ([]uuid.UUID, error) {
	skills := skillIDs
	if skills == nil {
		skills = []uuid.UUID{}
	}
	return s.q.WithTx(tx).ListEligiblePeers(ctx, evidencedb.ListEligiblePeersParams{
		SkillIds:  skills,
		PageLimit: int32(limit), // #nosec G115 -- bounded by the app
	})
}

// ListByStudent returns all of one student's evidence, newest first.
func (s *Store) ListByStudent(ctx context.Context, studentID uuid.UUID) ([]domain.Item, error) {
	rows, err := s.q.ListEvidenceByStudent(ctx, studentID)
	if err != nil {
		return nil, err
	}
	return toItems(rows), nil
}

func toItem(r evidencedb.EvidenceEvidenceItem) domain.Item {
	return domain.Item{
		ID:           r.ID,
		StudentID:    r.StudentID,
		SkillID:      r.SkillID,
		Kind:         domain.Kind(r.Kind),
		ReviewID:     r.ReviewID,
		SubmissionID: r.SubmissionID,
		ReviewerID:   r.ReviewerID,
		Level:        domain.Level(r.Level),
		OccurredAt:   r.OccurredAt,
		ContentHash:  r.ContentHash,
		SupersedesID: r.SupersedesID,
		CreatedAt:    r.CreatedAt,
	}
}

// GetProfileSettings returns the student's visibility preference. A missing row
// is reported as ErrProfileSettingsNotFound so the caller can default to
// private.
func (s *Store) GetProfileSettings(ctx context.Context, tx db.Tx, studentID uuid.UUID) (domain.ProfileSettings, error) {
	row, err := s.q.WithTx(tx).GetProfileSettings(ctx, studentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ProfileSettings{}, domain.ErrProfileSettingsNotFound
	}
	if err != nil {
		return domain.ProfileSettings{}, err
	}
	return toProfileSettings(row), nil
}

// UpsertProfileSettings writes the visibility preference.
func (s *Store) UpsertProfileSettings(ctx context.Context, tx db.Tx, settings domain.ProfileSettings) (domain.ProfileSettings, error) {
	row, err := s.q.WithTx(tx).UpsertProfileSettings(ctx, evidencedb.UpsertProfileSettingsParams{
		StudentID:      settings.StudentID,
		Visibility:     string(settings.Visibility),
		HiddenSkillIds: settings.HiddenSkillIDs,
	})
	if err != nil {
		return domain.ProfileSettings{}, err
	}
	return toProfileSettings(row), nil
}

func toProfileSettings(r evidencedb.EvidenceProfileSetting) domain.ProfileSettings {
	hidden := r.HiddenSkillIds
	if hidden == nil {
		hidden = []uuid.UUID{}
	}
	return domain.ProfileSettings{
		StudentID:      r.StudentID,
		Visibility:     domain.Visibility(r.Visibility),
		HiddenSkillIDs: hidden,
		UpdatedAt:      r.UpdatedAt,
	}
}

func toItems(rows []evidencedb.EvidenceEvidenceItem) []domain.Item {
	out := make([]domain.Item, 0, len(rows))
	for _, r := range rows {
		out = append(out, toItem(r))
	}
	return out
}
