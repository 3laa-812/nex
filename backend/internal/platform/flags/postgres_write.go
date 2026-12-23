package flags

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
)

// Upsert writes (or updates) one flag and bumps its version.
func (p *Postgres) Upsert(ctx context.Context, f Flag) error {
	var expires pgtype.Date
	if f.ExpiresAt != nil {
		expires = pgtype.Date{Time: f.ExpiresAt.UTC(), Valid: true}
	}
	raw, err := json.Marshal(f.Rules)
	if err != nil {
		return err
	}
	return platformdb.New(p.pool).UpsertFlag(ctx, platformdb.UpsertFlagParams{
		Key:        f.Key,
		Kind:       f.Kind,
		Enabled:    f.Enabled,
		RolloutBps: int32(f.RolloutBPS), // #nosec G115 -- rollout bounded
		Rules:      raw,
		Owner:      f.Owner,
		ExpiresAt:  expires,
	})
}
