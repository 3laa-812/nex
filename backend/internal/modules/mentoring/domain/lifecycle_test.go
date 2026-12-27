package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestIsLateCancellation(t *testing.T) {
	start := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	require.True(t, IsLateCancellation(start, start.Add(-23*time.Hour)))
	require.True(t, IsLateCancellation(start, start.Add(-1*time.Minute)))
	require.False(t, IsLateCancellation(start, start.Add(-24*time.Hour)))
	require.False(t, IsLateCancellation(start, start.Add(-48*time.Hour)))
}

func TestCanReportNoShow(t *testing.T) {
	start := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	require.ErrorIs(t, CanReportNoShow(start, start.Add(-1*time.Second)), ErrSessionNotStarted)
	require.NoError(t, CanReportNoShow(start, start))
	require.NoError(t, CanReportNoShow(start, start.Add(24*time.Hour)))
	require.ErrorIs(t, CanReportNoShow(start, start.Add(24*time.Hour+time.Second)), ErrNoShowWindowClosed)
}

func TestCanDecideReschedule(t *testing.T) {
	student := uuid.New()
	mentor := uuid.New()
	outsider := uuid.New()

	req := RescheduleRequest{RequestedBy: student, State: ReschedulePending}
	require.ErrorIs(t, CanDecideReschedule(req, outsider, student, mentor), ErrNotParticipant)
	require.ErrorIs(t, CanDecideReschedule(req, student, student, mentor), ErrSelfRescheduleDecision)
	require.NoError(t, CanDecideReschedule(req, mentor, student, mentor))

	req.State = RescheduleAccepted
	require.ErrorIs(t, CanDecideReschedule(req, mentor, student, mentor), ErrRescheduleNotPending)
}

func TestCanObjectCompletion(t *testing.T) {
	student := uuid.New()
	mentor := uuid.New()
	now := time.Date(2026, 12, 30, 14, 0, 0, 0, time.UTC)
	prop := CompletionProposal{
		ConfirmedBy:    mentor,
		ConfirmedAt:    now,
		AutoFinalizeAt: now.Add(CompletionObjectionWindow),
	}

	require.ErrorIs(t, CanObjectCompletion(prop, mentor, student, mentor, "issue", now.Add(time.Hour)), ErrSelfCompletionObjection)
	require.ErrorIs(t, CanObjectCompletion(prop, student, student, mentor, "  ", now.Add(time.Hour)), ErrObjectionReasonRequired)
	require.NoError(t, CanObjectCompletion(prop, student, student, mentor, "session did not happen", now.Add(23*time.Hour)))
	require.ErrorIs(t, CanObjectCompletion(prop, student, student, mentor, "late", now.Add(25*time.Hour)), ErrObjectionWindowClosed)
}

func TestValidateMentorReply(t *testing.T) {
	_, err := ValidateMentorReply("   ")
	require.ErrorIs(t, err, ErrReplyBodyInvalid)
	got, err := ValidateMentorReply("  Thank you for the session!  ")
	require.NoError(t, err)
	require.Equal(t, "Thank you for the session!", got)
}
