package media

import (
	"fmt"
	"time"
)

// quotaWindow is the rolling window of the daily upload count.
const quotaWindow = 24 * time.Hour

// checkQuota proves that one more upload of size bytes fits the owner's budget.
// uploads is the count of rows created in the window; staged is the total size
// of the owner's pending and available rows.
func checkQuota(dailyUploads int, uploads, staged, size int64) error {
	if uploads >= int64(dailyUploads) {
		return fmt.Errorf("%w: %d uploads in %s, limit %d", ErrQuotaExceeded, uploads, quotaWindow, dailyUploads)
	}
	if staged+size > MaxStagedBytes {
		return fmt.Errorf("%w: %d staged bytes plus %d exceeds %d", ErrTooLarge, staged, size, MaxStagedBytes)
	}
	return nil
}
