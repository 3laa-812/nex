package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCanSubmitAttempt_LimitAndDeadline(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	limit := 2
	future := now.Add(time.Hour)
	past := now.Add(-time.Second)

	// Unlimited, no deadline.
	require.NoError(t, CanSubmitAttempt(AttemptPolicy{}, 100, now))

	// Limit enforced.
	require.NoError(t, CanSubmitAttempt(AttemptPolicy{MaxAttempts: &limit, DeadlineAt: &future}, 1, now))
	require.ErrorIs(t, CanSubmitAttempt(AttemptPolicy{MaxAttempts: &limit, DeadlineAt: &future}, 2, now), ErrAttemptLimitReached)

	// Exact deadline boundary allowed; past rejected.
	require.NoError(t, CanSubmitAttempt(AttemptPolicy{DeadlineAt: &now}, 0, now))
	require.ErrorIs(t, CanSubmitAttempt(AttemptPolicy{DeadlineAt: &past}, 0, now), ErrMissionDeadlinePass)

	// Invalid limit rejected.
	zero := 0
	require.ErrorIs(t, (AttemptPolicy{MaxAttempts: &zero}).Validate(), ErrInvalidAttemptLimit)
}

func TestVersionPinValidate(t *testing.T) {
	valid := VersionPin{MissionID: uuid.New(), MissionVersion: 1, RubricID: uuid.New(), RubricVersion: 2}
	require.NoError(t, valid.Validate())

	valid.RubricVersion = 0
	require.ErrorIs(t, valid.Validate(), ErrInvalidVersionPin)
}
