package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type settingsRepo struct {
	settings domain.ProfileSettings
	err      error
}

func (r *settingsRepo) ListStudentSkill(context.Context, db.Tx, uuid.UUID, uuid.UUID) ([]domain.Item, error) {
	return nil, nil
}

func (r *settingsRepo) LockPair(context.Context, db.Tx, uuid.UUID, uuid.UUID) error { return nil }

func (r *settingsRepo) SaveConfidence(context.Context, db.Tx, domain.ConfidenceState) error {
	return nil
}

func (r *settingsRepo) ListStudentConfidence(context.Context, db.Tx, uuid.UUID) ([]domain.ConfidenceState, error) {
	return nil, nil
}

func (r *settingsRepo) ListStudentsWithEvidence(context.Context, *uuid.UUID, int32) ([]uuid.UUID, error) {
	return nil, nil
}

func (r *settingsRepo) ListStudentSkills(context.Context, db.Tx, uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (r *settingsRepo) ListEvidenceByStudent(context.Context, db.Tx, uuid.UUID) ([]domain.Item, error) {
	return nil, nil
}

func (r *settingsRepo) GetProfileSettings(context.Context, db.Tx, uuid.UUID) (domain.ProfileSettings, error) {
	if r.err != nil {
		return domain.ProfileSettings{}, r.err
	}
	return r.settings, nil
}

func (r *settingsRepo) UpsertProfileSettings(_ context.Context, _ db.Tx, s domain.ProfileSettings) (domain.ProfileSettings, error) {
	return s, nil
}

func TestGetProfileSettingsDefaultsToPrivateWhenMissing(t *testing.T) {
	uid := uuid.New()
	repo := &settingsRepo{err: domain.ErrProfileSettingsNotFound}
	svc := NewService(Options{Tx: fakeTx{}, Confidence: repo})

	got, err := svc.GetProfileSettings(context.Background(), uid)
	require.NoError(t, err)
	require.Equal(t, uid, got.StudentID)
	require.Equal(t, domain.VisibilityPrivate, got.Visibility)
	require.Empty(t, got.HiddenSkillIDs)
}

func TestGetProfileSettingsPropagatesRealError(t *testing.T) {
	uid := uuid.New()
	repoErr := errors.New("connection lost")
	repo := &settingsRepo{err: repoErr}
	svc := NewService(Options{Tx: fakeTx{}, Confidence: repo})

	_, err := svc.GetProfileSettings(context.Background(), uid)
	require.Error(t, err)
	require.ErrorIs(t, err, repoErr)
	var ae *apperr.Error
	require.ErrorAs(t, err, &ae)
	require.Equal(t, apperr.KindInternal, ae.Kind)
}
