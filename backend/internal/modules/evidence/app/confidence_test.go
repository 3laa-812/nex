package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeConfidence struct {
	items      []domain.Item
	skills     []uuid.UUID
	students   []uuid.UUID
	saved      []domain.ConfidenceState
	locked     []string
	skillErr   error
	saveErr    error
	listErr    error
	studentErr error
}

func (f *fakeConfidence) ListStudentSkill(context.Context, db.Tx, uuid.UUID, uuid.UUID) ([]domain.Item, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.items, nil
}

func (f *fakeConfidence) LockPair(_ context.Context, _ db.Tx, studentID, skillID uuid.UUID) error {
	f.locked = append(f.locked, studentID.String()+":"+skillID.String())
	return nil
}

func (f *fakeConfidence) SaveConfidence(_ context.Context, _ db.Tx, st domain.ConfidenceState) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = append(f.saved, st)
	return nil
}

func (f *fakeConfidence) ListStudentConfidence(context.Context, db.Tx, uuid.UUID) ([]domain.ConfidenceState, error) {
	return nil, nil
}

func (f *fakeConfidence) ListStudentsWithEvidence(context.Context, *uuid.UUID, int32) ([]uuid.UUID, error) {
	if f.studentErr != nil {
		return nil, f.studentErr
	}
	return f.students, nil
}

func (f *fakeConfidence) ListStudentSkills(context.Context, db.Tx, uuid.UUID) ([]uuid.UUID, error) {
	if f.skillErr != nil {
		return nil, f.skillErr
	}
	return f.skills, nil
}

func (f *fakeConfidence) ListEvidenceByStudent(context.Context, db.Tx, uuid.UUID) ([]domain.Item, error) {
	return f.items, nil
}

func (f *fakeConfidence) GetProfileSettings(context.Context, db.Tx, uuid.UUID) (domain.ProfileSettings, error) {
	return domain.ProfileSettings{Visibility: domain.VisibilityPrivate, HiddenSkillIDs: []uuid.UUID{}}, nil
}

func (f *fakeConfidence) UpsertProfileSettings(_ context.Context, _ db.Tx, s domain.ProfileSettings) (domain.ProfileSettings, error) {
	return s, nil
}

func confidenceService(conf *fakeConfidence, ev *fakeEvents) *Service {
	return NewService(Options{
		Tx:         fakeTx{},
		Confidence: conf,
		Events:     ev,
		Clock:      fixedClock{t: time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)},
		IDs:        uuidGen{},
	})
}

func TestRecomputeConfidenceWritesProjectionAndEvent(t *testing.T) {
	student, skill, mentor := uuid.New(), uuid.New(), uuid.New()
	conf := &fakeConfidence{
		skills: []uuid.UUID{skill},
		items: []domain.Item{{
			ID: uuid.New(), StudentID: student, SkillID: skill,
			Kind: domain.KindMentorReview, ReviewerID: &mentor,
			Level: 2, OccurredAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		}},
	}
	ev := &fakeEvents{}
	svc := confidenceService(conf, ev)

	err := svc.RecomputeConfidence(context.Background(), nil, student)
	require.NoError(t, err)

	require.Len(t, conf.locked, 1, "the advisory lock is taken per pair")
	require.Len(t, conf.saved, 1)
	require.Equal(t, domain.ConfidenceMedium, conf.saved[0].Confidence)
	require.Equal(t, domain.Level(2), conf.saved[0].Level)

	require.Len(t, ev.appended, 1)
	require.Equal(t, "skill_confidence.updated", ev.appended[0].Type)
	require.Contains(t, string(ev.appended[0].Data), `"confidence":"medium"`)
}

func TestRecomputeConfidenceLocksEachSkill(t *testing.T) {
	student := uuid.New()
	s1, s2 := uuid.New(), uuid.New()
	conf := &fakeConfidence{skills: []uuid.UUID{s1, s2}}
	svc := confidenceService(conf, &fakeEvents{})

	require.NoError(t, svc.RecomputeConfidence(context.Background(), nil, student))
	require.Len(t, conf.locked, 2)
	require.Len(t, conf.saved, 2)
}

func TestRecomputeConfidenceRejectsNilStudent(t *testing.T) {
	conf := &fakeConfidence{}
	svc := confidenceService(conf, &fakeEvents{})
	err := svc.RecomputeConfidence(context.Background(), nil, uuid.Nil)
	require.ErrorIs(t, err, domain.ErrStudentFailed)
	require.Empty(t, conf.saved)
}

func TestRebuildConfidencePagesStudents(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	conf := &fakeConfidence{students: []uuid.UUID{a, b}, skills: nil}
	svc := confidenceService(conf, &fakeEvents{})

	n, err := svc.RebuildConfidence(context.Background())
	require.NoError(t, err)
	require.Equal(t, 2, n)
}
