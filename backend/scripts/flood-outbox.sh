#!/usr/bin/env bash
# Flood the outbox with N rows in staging.
# Usage: DATABASE_URL=... COUNT=1000 ./backend/scripts/flood-outbox.sh
set -euo pipefail

COUNT="${COUNT:-1000}"
DATABASE_URL="${DATABASE_URL:?DATABASE_URL is required}"

psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c "
INSERT INTO platform.outbox (event_id, aggregate, aggregate_id, agg_version, type, schema_version, payload, created_at)
SELECT gen_random_uuid(), 'game_day', gen_random_uuid()::text, 1, 'game_day.flood', 1, '{}'::jsonb, now()
FROM generate_series(1, ${COUNT});
"