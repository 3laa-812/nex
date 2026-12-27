package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReportTargetsCoverApprovedMVP(t *testing.T) {
	targets := []string{
		"user", "room", "message", "review", "submission",
		"profile", "evidence", "mentor_reply",
		"roadmap", "rubric", "mission", "simulation",
	}
	for _, target := range targets {
		require.True(t, ReportTargetValid(target), "expected valid target %q", target)
	}
	require.False(t, ReportTargetValid("unknown_target"))
}

func TestResolveActionsCoverHideUnhide(t *testing.T) {
	for _, action := range []string{"review", "dismiss", "suspend_user", "close_room", "hide_content", "unhide_content"} {
		require.True(t, ResolveActionValid(action), "expected valid action %q", action)
	}
	require.False(t, ResolveActionValid("delete_forever"))
}
