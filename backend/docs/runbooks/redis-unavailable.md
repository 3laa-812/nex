# Runbook: redis-unavailable

## Symptoms
- Rate limit errors (429) or bypass.
- WS presence and online status stale.
- Logs show Redis connection errors.

## Impact
- Rate limiting may fail open or closed.
- WebSocket presence inaccurate.

## Checks
- `redis-cli ping`.
- Check memory and eviction policy.
- Check network between app and Redis.

## Actions
1. Restart Redis if crashed.
2. If data lost, accept cold start; presence rebuilds.
3. Restart api/ws to reconnect pools.

## Verify recovery
- `redis-cli ping` returns PONG.
- Rate limits work again.
- WS connections stable.