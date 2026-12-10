package jobs

import (
	"fmt"

	"github.com/riverqueue/river"
)

// AddPeriodic registers the scheduled jobs on the client. Call it after
// NewClient and before Start: River queues a periodic job when its leader is
// elected, and RunOnStart jobs then run once immediately.
func AddPeriodic(client *Client, periodic []*river.PeriodicJob) error {
	for _, pj := range periodic {
		if _, err := client.PeriodicJobs().AddSafely(pj); err != nil {
			return fmt.Errorf("jobs: add periodic job: %w", err)
		}
	}
	return nil
}
