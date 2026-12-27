package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCheckConflict(t *testing.T) {
	a := uuid.New()
	b := uuid.New()

	// No conflict.
	overridden, err := CheckConflict(a, b, false, "")
	require.NoError(t, err)
	require.False(t, overridden)

	// Self-review blocked without override.
	_, err = CheckConflict(a, a, false, "")
	require.ErrorIs(t, err, ErrConflictOfInterest)

	// Mentor relationship blocked without override.
	_, err = CheckConflict(a, b, true, "  ")
	require.ErrorIs(t, err, ErrConflictOfInterest)

	// Audited override allowed.
	overridden, err = CheckConflict(a, b, true, "no other reviewer available")
	require.NoError(t, err)
	require.True(t, overridden)
}

func TestBlindSecondReviewVisibility(t *testing.T) {
	require.False(t, CanViewPeerFirstReview(false, false))
	require.True(t, CanViewPeerFirstReview(false, true))
	require.True(t, CanViewPeerFirstReview(true, false))
}

func TestBuildAdjudication(t *testing.T) {
	now := time.Now().UTC()
	_, err := BuildAdjudication(uuid.New(), uuid.New(), "verified", "verified", "needs_revision", " ", now)
	require.ErrorIs(t, err, ErrAdjudicationReasonReq)

	adj, err := BuildAdjudication(uuid.New(), uuid.New(), "verified", "verified", "needs_revision", "meets rubric criteria", now)
	require.NoError(t, err)
	require.False(t, adj.DeviatedFromFirst)
	require.True(t, adj.DeviatedFromTwo)
}
