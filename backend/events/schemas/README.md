# Event schemas

One JSON Schema per event type, versioned in the file name:
`<module>.<event>.v<N>.json` (e.g. `evidence.recorded.v1.json`).

Rules:
- Events are facts in the past tense. They are written to `platform.outbox` in the
  same transaction as the state change, then relayed (River now, NATS later).
- Additive changes only within a version. Breaking change = new version, and the
  producer emits both until every consumer has moved.
- Every consumer is idempotent by `event_id` via `platform.processed_events`.
