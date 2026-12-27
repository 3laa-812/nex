package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsPubliclyEligible(t *testing.T) {
	require.False(t, IsPubliclyEligible(LifecycleActive, true, false))  // profile private by default (D-12)
	require.False(t, IsPubliclyEligible(LifecycleActive, false, true))  // item hidden (D-12)
	require.False(t, IsPubliclyEligible(LifecycleArchived, true, true)) // archived excluded (D-41)
	require.False(t, IsPubliclyEligible(LifecycleWithdrawn, true, true))
	require.True(t, IsPubliclyEligible(LifecycleActive, true, true))
}
