package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	identitydb "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Profiles implements app.ProfileRepository.
type Profiles struct{}

// GetStudent implements app.ProfileRepository.
func (r *Profiles) GetStudent(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.StudentProfile, error) {
	row, err := q(tx).GetStudentProfile(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StudentProfile{}, domain.ErrProfileNotFound
	}
	if err != nil {
		return domain.StudentProfile{}, fmt.Errorf("identity: get student profile: %w", err)
	}
	return toStudentProfile(row)
}

// UpsertStudent implements app.ProfileRepository. A stale expectedVersion makes
// the guarded upsert return no row, which becomes domain.ErrVersionConflict.
func (r *Profiles) UpsertStudent(ctx context.Context, tx db.Tx, p domain.StudentProfile, expectedVersion int) (domain.StudentProfile, error) {
	links, err := encodeLinks(p.Links)
	if err != nil {
		return domain.StudentProfile{}, err
	}
	trackInterest := p.TrackInterest
	if trackInterest == nil {
		trackInterest = []uuid.UUID{}
	}
	row, err := q(tx).UpsertStudentProfile(ctx, identitydb.UpsertStudentProfileParams{
		UserID:          p.UserID,
		University:      p.University,
		Faculty:         p.Faculty,
		StudyYear:       toInt16(p.StudyYear),
		Goal:            goalString(p.Goal),
		WeeklyHours:     toInt16(p.WeeklyHours),
		Bio:             p.Bio,
		Links:           links,
		TrackInterest:   trackInterest,
		OnboardingDone:  p.OnboardingDone,
		ExpectedVersion: int32(expectedVersion), // #nosec G115 -- profile versions are small counters
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.StudentProfile{}, domain.ErrVersionConflict
	}
	if err != nil {
		return domain.StudentProfile{}, fmt.Errorf("identity: upsert student profile: %w", err)
	}
	return toStudentProfile(row)
}

// GetMentor implements app.ProfileRepository.
func (r *Profiles) GetMentor(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.MentorProfile, error) {
	row, err := q(tx).GetMentorProfile(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.MentorProfile{}, domain.ErrProfileNotFound
	}
	if err != nil {
		return domain.MentorProfile{}, fmt.Errorf("identity: get mentor profile: %w", err)
	}
	return toMentorProfile(row)
}

// UpsertMentor implements app.ProfileRepository.
func (r *Profiles) UpsertMentor(ctx context.Context, tx db.Tx, p domain.MentorProfile, expectedVersion int) (domain.MentorProfile, error) {
	trackIDs := p.TrackIDs
	if trackIDs == nil {
		trackIDs = []uuid.UUID{}
	}
	topics := p.Topics
	if topics == nil {
		topics = []string{}
	}
	languages := p.Languages
	if languages == nil {
		languages = []string{"ar"}
	}
	row, err := q(tx).UpsertMentorProfile(ctx, identitydb.UpsertMentorProfileParams{
		UserID:             p.UserID,
		Kind:               string(p.Kind),
		Headline:           p.Headline,
		Bio:                p.Bio,
		YearsExperience:    toInt16(p.YearsExperience),
		Level:              levelString(p.Level),
		Company:            p.Company,
		HideCompany:        p.HideCompany,
		TrackIds:           trackIDs,
		Topics:             topics,
		Languages:          languages,
		MaxSessionsPerWeek: int16(p.MaxSessionsPerWeek), // #nosec G115 -- bounded by domain.Validate
		ExpectedVersion:    int32(expectedVersion),      // #nosec G115 -- profile versions are small counters
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.MentorProfile{}, domain.ErrVersionConflict
	}
	if err != nil {
		return domain.MentorProfile{}, fmt.Errorf("identity: upsert mentor profile: %w", err)
	}
	return toMentorProfile(row)
}

// SetMentorStatus implements app.ProfileRepository. It only moves a profile out
// of pending, so a second decision cannot overwrite the first.
func (r *Profiles) SetMentorStatus(ctx context.Context, tx db.Tx, userID uuid.UUID, s domain.MentorStatus) (bool, error) {
	err := q(tx).SetMentorProfileStatus(ctx, identitydb.SetMentorProfileStatusParams{
		UserID: userID,
		Status: string(s),
	})
	if err != nil {
		return false, fmt.Errorf("identity: set mentor status: %w", err)
	}
	// The query is :exec, so a missing or already-decided row is not an error.
	// The caller re-reads to confirm the transition landed.
	return true, nil
}

func toStudentProfile(row identitydb.IdentityStudentProfile) (domain.StudentProfile, error) {
	links, err := decodeLinks(row.Links)
	if err != nil {
		return domain.StudentProfile{}, err
	}
	p := domain.StudentProfile{
		UserID:         row.UserID,
		University:     row.University,
		Faculty:        row.Faculty,
		StudyYear:      fromInt16(row.StudyYear),
		WeeklyHours:    fromInt16(row.WeeklyHours),
		Bio:            row.Bio,
		Links:          links,
		TrackInterest:  row.TrackInterest,
		OnboardingDone: row.OnboardingDone,
		Version:        int(row.Version),
		UpdatedAt:      row.UpdatedAt.UTC(),
	}
	if row.Goal != nil {
		g := domain.Goal(*row.Goal)
		p.Goal = &g
	}
	return p, nil
}

func toMentorProfile(row identitydb.IdentityMentorProfile) (domain.MentorProfile, error) {
	p := domain.MentorProfile{
		UserID:             row.UserID,
		Kind:               domain.MentorKind(row.Kind),
		Headline:           row.Headline,
		Bio:                row.Bio,
		YearsExperience:    fromInt16(row.YearsExperience),
		Company:            row.Company,
		HideCompany:        row.HideCompany,
		TrackIDs:           row.TrackIds,
		Topics:             row.Topics,
		Languages:          row.Languages,
		VerificationLevel:  domain.VerificationLevel(row.VerificationLevel),
		Status:             domain.MentorStatus(row.Status),
		MaxSessionsPerWeek: int(row.MaxSessionsPerWeek),
		Version:            int(row.Version),
		UpdatedAt:          row.UpdatedAt.UTC(),
	}
	if row.Level != nil {
		l := domain.MentorLevel(*row.Level)
		p.Level = &l
	}
	return p, nil
}

func toInt16(v *int) *int16 {
	if v == nil {
		return nil
	}
	n := int16(*v) // #nosec G115 -- bounded by domain.Validate
	return &n
}

func fromInt16(v *int16) *int {
	if v == nil {
		return nil
	}
	n := int(*v)
	return &n
}

func goalString(g *domain.Goal) *string {
	if g == nil {
		return nil
	}
	s := string(*g)
	return &s
}

func levelString(l *domain.MentorLevel) *string {
	if l == nil {
		return nil
	}
	s := string(*l)
	return &s
}
