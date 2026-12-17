package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestValidateProcessLog(t *testing.T) {
	in := ProcessLogInput{
		SubmissionID: uuid.New(),
		AuthorID:     uuid.New(),
		ClientID:     uuid.New(),
		Kind:         ProcessLogDecision,
		Text:         "chose Postgres over SQLite for the row locks",
	}
	require.NoError(t, ValidateProcessLog(in))

	bad := in
	bad.ClientID = uuid.Nil
	require.ErrorIs(t, ValidateProcessLog(bad), ErrProcessLogTextInvalid)

	bad = in
	bad.Kind = "guess"
	require.ErrorIs(t, ValidateProcessLog(bad), ErrProcessLogKindInvalid)

	bad = in
	bad.Text = "   "
	require.ErrorIs(t, ValidateProcessLog(bad), ErrProcessLogTextInvalid)

	bad = in
	bad.Text = stringsRepeat('x', MaxProcessLogText+1)
	require.ErrorIs(t, ValidateProcessLog(bad), ErrProcessLogTextInvalid)
}

func TestSubmissionLogOpen(t *testing.T) {
	require.NoError(t, Submission{State: SubmissionSubmitted}.LogOpen())
	require.NoError(t, Submission{State: SubmissionInReview}.LogOpen())
	require.NoError(t, Submission{State: SubmissionNeedsRevision}.LogOpen())
	require.ErrorIs(t, Submission{State: SubmissionVerified}.LogOpen(), ErrProcessLogClosed)
}

func stringsRepeat(c byte, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = c
	}
	return string(b)
}
