package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	notifypg "github.com/3laa-812/nex/backend/internal/modules/notify/adapters/postgres"
	notifyapp "github.com/3laa-812/nex/backend/internal/modules/notify/app"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// workerDigestRunner executes the idempotent Weekly Digest sweep (D-09)
// through the configured Brevo HTTPS email transport (D-15).
type workerDigestRunner struct {
	tx        db.TxRunner
	store     *notifypg.Store
	directory *identityapp.DirectoryService
	email     notifyapp.EmailSender
	appURL    string
	log       *slog.Logger
}

func (r workerDigestRunner) RunWeeklyDigest(ctx context.Context, now time.Time) (int, error) {
	if r.email == nil || r.store == nil || r.tx == nil || r.directory == nil {
		r.log.InfoContext(ctx, "notify: weekly digest skipped (dependencies not configured)")
		return 0, nil
	}
	var recipients []uuid.UUID
	if err := r.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		recipients, err = r.store.ListDigestOptInUsers(ctx, tx, 500)
		return err
	}); err != nil {
		return 0, err
	}
	sent := 0
	for _, userID := range recipients {
		periodKey := notifyapp.DigestDedupeKey(userID.String(), now)
		u, err := r.directory.Get(ctx, userID)
		if err != nil || u.Email == "" {
			continue
		}
		locale := string(u.Locale)
		if locale == "" {
			locale = "ar"
		}
		var claimed bool
		if err := r.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			var cerr error
			claimed, cerr = r.store.ClaimDigestDelivery(ctx, tx, userID, periodKey, locale)
			return cerr
		}); err != nil {
			r.log.WarnContext(ctx, "notify: claim weekly digest failed", "user_id", userID, "err", err)
			continue
		}
		if !claimed {
			continue
		}
		subject, body := notifyapp.FormatWeeklyDigestEmail(locale, notifyapp.DigestSummary{}, r.appURL)
		if err := r.email.SendNotification(ctx, u.Email, subject, body); err != nil {
			r.log.WarnContext(ctx, "notify: send weekly digest failed", "user_id", userID, "err", err)
			continue
		}
		sent++
	}
	return sent, nil
}
