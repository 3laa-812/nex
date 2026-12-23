# 12 — Study rooms and realtime

## A. Room directory (`/[locale]/rooms`)

**API:** `GET /v1/rooms`.

- Filters: focus, study, mission, mock interview; public/invite; open/closed.
- Cards: room title, kind, host, member count/capacity, scheduled session if any.
- Respect visibility; invite-only rooms must not be discoverable to unauthorized users.
- Empty state supports create/join depending on permission.

## B. Room detail (`/[locale]/rooms/[roomId]`)

**API:** `GET /v1/rooms/{id}`, `POST /v1/rooms/{id}/join`, `POST /v1/rooms/{id}/leave`, `GET /v1/rooms/{id}/messages`.

### Layout
- Room header: purpose, kind, host, membership and capacity.
- Session goal/check-in area.
- Message timeline.
- Composer for chat/goal/check-in messages if supported.
- Participant list and leave action.
- Connection state and message delivery state.

### Realtime flow
1. Authenticate through normal session.
2. Request websocket ticket via `POST /v1/ws/ticket`.
3. Connect to websocket service; do not expose access token in URL.
4. Load message history via REST, then subscribe from last sequence to avoid gaps.
5. Deduplicate messages using server sequence/client ID.
6. Reconnect with bounded backoff and resume from last known sequence.
7. If websocket unavailable, keep history readable and show degraded mode; send only if REST fallback exists.

## C. Room creation

`POST /v1/rooms`:
- Choose kind, title/description, visibility, capacity and optional session schedule.
- Validate capacity and host permissions.
- Invite-only access must use a secure invite mechanism; do not rely on an unguessable room ID alone.

## D. Safety and moderation
- Report/mute/block controls are required before broad public launch.
- Define room conduct, host powers and admin moderation.
- Rate-limit messages and room creation.
- Prevent HTML/script injection and unsafe link previews.
- Do not expose email or private profile data in participant lists.

## E. Backend readiness
- Verify websocket service is actually wired to room persistence and auth tickets.
- Verify message sequence recovery and partition behavior.
- Confirm room endpoint authorization, membership transitions and capacity concurrency.
- MVP may ship REST history + simple realtime chat; avoid adding voice/video unless separately scoped.
