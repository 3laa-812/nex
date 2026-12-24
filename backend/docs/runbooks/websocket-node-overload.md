# Runbook: websocket-node-overload

## Symptoms
- `ws_connections` high on one node.
- Latency or disconnects on WebSocket.

## Impact
- Real-time features degrade.

## Checks
- Compare connection counts per node.
- Check CPU and memory.

## Actions
1. Drain and restart the overloaded node.
2. Rebalance tickets or DNS.
3. Scale out if needed.

## Verify recovery
- Connections spread evenly.
- No disconnect spikes.