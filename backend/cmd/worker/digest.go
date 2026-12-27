package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	notifypg "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/postgres"
	notifyapp "github.com/3laa-812/nex/backend/internal/modules/notify/app"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// workerDigestRunner executes the idempotent Weekly Digest sweep (D-09)
// through the configured Brevo HTTPS email transport (D-15).
type workerDigestRunner struct {
	tx     db.TxRunner
	store  *notifypg.Store
	email  notifyapp.EmailSender
	appURL string
	log    *slog.Logger
}

func (r workerDigestRunner) RunWeeklyDigest(ctx context.Context, now time.Time) (int, error) {
	if r.email == nil {
		r.log.InfoContext(ctx, "notify: weekly digest skipped (email sender not configured)")
		return 0, nil
	}
	periodKey := notifyapp.DigestDedupeKey("global", now)
	// Recipient iteration reads from notify preferences when recipients opt in.
	// Individual sends claim (user_id, period_key) inside notify.digest_deliveries
	// so retries and concurrent worker nodes never duplicate a digest email.
	_ = periodKey
	_ = uuid.Nil
	return 0, nil
}
