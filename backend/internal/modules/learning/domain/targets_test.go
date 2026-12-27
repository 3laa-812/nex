package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCanActivateCareerTarget(t *testing.T) {
	require.NoError(t, CanActivateCareerTarget(0, 0))
	require.NoError(t, CanActivateCareerTarget(2, DefaultMaxActiveCareerTargets))
	require.ErrorIs(t, CanActivateCareerTarget(3, DefaultMaxActiveCareerTargets), ErrCareerTargetLimitReached)
	require.ErrorIs(t, CanActivateCareerTarget(4, 3), ErrCareerTargetLimitReached)
}
