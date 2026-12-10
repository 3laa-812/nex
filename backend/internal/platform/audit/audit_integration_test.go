//go:build integration

package audit_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/audit"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestRecordAgainstPostgres(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	app := audit.NewAppender()

	actor := uuid.MustParse("018f0000-0000-7000-8000-000000000001")
	target := uuid.MustParse("018f0000-0000-7000-8000-000000000002")
	entry := audit.Entry{
		ID:         uuid.MustParse("018f0000-0000-7000-8000-000000000003"),
		ActorID:    &actor,
		Action:     "identity.mentor_application.approve",
		TargetType: "mentor_application",
		TargetID:   &target,
		Meta:       map[string]any{"state": "approved", "reason": ""},
	}
	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		return app.Record(ctx, tx, entry)
	}))

	var (
		gotActor   *uuid.UUID
		gotAction  string
		gotType    *string
		gotTarget  *uuid.UUID
		gotMeta    []byte
		gotCreated time.Time
	)
	require.NoError(t, pool.QueryRow(ctx, `
		SELECT actor_id, action, target_type, target_id, meta, created_at
		FROM platform.audit_log WHERE id = $1`, entry.ID).
		Scan(&gotActor, &gotAction, &gotType, &gotTarget, &gotMeta, &gotCreated))
	require.Equal(t, &actor, gotActor)
	require.Equal(t, entry.Action, gotAction)
	require.Equal(t, "mentor_application", *gotType)
	require.Equal(t, &target, gotTarget)
	var meta map[string]any
	require.NoError(t, json.Unmarshal(gotMeta, &meta))
	require.Equal(t, "approved", meta["state"])
	require.WithinDuration(t, time.Now(), gotCreated, time.Minute)
}

func TestRecordAllowsSystemEntries(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()

	entry := audit.Entry{Action: "platform.partitions.ensure"}
	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		return audit.NewAppender().Record(ctx, tx, entry)
	}))

	// A nil id is minted, and the optional columns stay NULL.
	var count int
	require.NoError(t, pool.QueryRow(ctx, `
		SELECT count(*) FROM platform.audit_log
		WHERE action = 'platform.partitions.ensure' AND actor_id IS NULL AND target_id IS NULL AND meta = '{}'::jsonb`).
		Scan(&count))
	require.Equal(t, 1, count)
}

func TestRecordValidates(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()

	err := db.WithTx(ctx, pool, func(tx db.Tx) error {
		return audit.NewAppender().Record(ctx, tx, audit.Entry{})
	})
	require.ErrorIs(t, err, audit.ErrInvalidEntry)

	target := uuid.New()
	err = db.WithTx(ctx, pool, func(tx db.Tx) error {
		return audit.NewAppender().Record(ctx, tx, audit.Entry{Action: "x", TargetID: &target})
	})
	require.ErrorIs(t, err, audit.ErrInvalidEntry)
}
