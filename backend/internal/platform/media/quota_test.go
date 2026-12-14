package media

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckQuota(t *testing.T) {
	cases := []struct {
		name    string
		limit   int
		uploads int64
		staged  int64
		size    int64
		want    error
	}{
		{name: "empty budget", limit: 40, size: MaxFileSize},
		{name: "last daily slot", limit: 40, uploads: 39, size: MaxFileSize},
		{name: "daily limit reached", limit: 40, uploads: 40, size: 1, want: ErrQuotaExceeded},
		{name: "staged cap full", limit: 40, staged: MaxStagedBytes, size: 1, want: ErrTooLarge},
		{name: "staged cap exactly full", limit: 40, staged: MaxStagedBytes - MaxFileSize, size: MaxFileSize},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkQuota(tc.limit, tc.uploads, tc.staged, tc.size)
			if tc.want == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.want)
		})
	}
}
