package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func mustID() uuid.UUID  { return uuid.New() }
func uuidNil() uuid.UUID { return uuid.Nil }

func TestLevelFromScoresBands(t *testing.T) {
	// Bands come from 05-domain-rules §7: no evidence below 2.0, then
	// 1 (2.0-2.4), 2 (2.4-2.7), 3 (2.7-2.9), 4 (2.9+).
	tests := []struct {
		name   string
		scores []Score
		want   Level
		ok     bool
	}{
		{"no scores keeps caller level", nil, 0, false},
		{"zero weights keep caller level", []Score{{Score: 3, Weight: 0}}, 0, false},
		{"below 2.0 records nothing", []Score{{Score: 1, Weight: 1}}, 0, false},
		{"2.0 is level 1", []Score{{Score: 2, Weight: 1}}, 1, true},
		{"2.25 lands level 1", []Score{{Score: 2, Weight: 3}, {Score: 3, Weight: 1}}, 1, true},        // (6+3)/4 = 2.25
		{"2.5 lands level 2", []Score{{Score: 2, Weight: 1}, {Score: 3, Weight: 1}}, 2, true},         // 5/2 = 2.5
		{"2.7 lands level 3", []Score{{Score: 3, Weight: 7}, {Score: 2, Weight: 3}}, 3, true},         // (21+6)/10 = 2.7
		{"2.9 lands level 4", []Score{{Score: 3, Weight: 10}, {Score: 2, Weight: 1}}, LevelMax, true}, // 32/11 = 2.909
		{"top score is level 4", []Score{{Score: 3, Weight: 1}}, LevelMax, true},
		{"out of range scores clamp", []Score{{Score: 9, Weight: 1}, {Score: 3, Weight: 1}}, LevelMax, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := LevelFromScores(tt.scores)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestValidateRecord(t *testing.T) {
	base := func() RecordInput {
		return RecordInput{
			StudentID: mustID(),
			SkillID:   mustID(),
			Kind:      KindMentorReview,
			Level:     2,
			Content:   []byte("x"),
		}
	}
	require.NoError(t, ValidateRecord(base()))

	bad := base()
	bad.StudentID = uuidNil()
	require.ErrorIs(t, ValidateRecord(bad), ErrStudentFailed)

	bad = base()
	bad.Kind = "vibes"
	require.ErrorIs(t, ValidateRecord(bad), ErrKindInvalid)

	bad = base()
	bad.Level = 0
	require.ErrorIs(t, ValidateRecord(bad), ErrLevelInvalid)
	bad.Level = 5
	require.ErrorIs(t, ValidateRecord(bad), ErrLevelInvalid)

	bad = base()
	bad.Content = nil
	require.ErrorIs(t, ValidateRecord(bad), ErrContentFailed)
}

func TestValidKind(t *testing.T) {
	require.True(t, ValidKind(KindLiveDefense))
	require.True(t, ValidKind(KindMentorReview))
	require.True(t, ValidKind(KindCompanyReview))
	require.True(t, ValidKind(KindPracticalTask))
	require.True(t, ValidKind(KindPeerReview))
	require.False(t, ValidKind(Kind("self_declared")))
	require.False(t, ValidKind(Kind("")))
}
