#!/usr/bin/env bash
# Slice-1 smoke test: proves the BFF, the cookies and the route guards work
# without a real Google client or the Go backend.
#
#   pnpm build
#   bash scripts/auth-smoke/smoke.sh
#
# Runs a mock backend on :8080 and the built app on :3000, then checks:
#   1. /ar/home with no session redirects to sign-in
#   2. a good ID token sets HttpOnly cookies and answers with the next page
#   3. /ar/home with the session renders
#   4. /ar/admin with a student session lands on the forbidden page
#   5. /api/v1/... without a token gets 401, and with one gets through
#   6. refresh rotates the pair; logout clears it
set -u

APP_PORT="${APP_PORT:-3000}"
API_PORT="${API_PORT:-8080}"
BASE="http://127.0.0.1:${APP_PORT}"
JAR="$(mktemp)"
LOG_APP="$(mktemp)"
LOG_API="$(mktemp)"
FAILED=0

cleanup() {
  [ -n "${APP_PID:-}" ] && kill "$APP_PID" 2>/dev/null
  [ -n "${API_PID:-}" ] && kill "$API_PID" 2>/dev/null
  wait 2>/dev/null
  rm -f "$JAR" "$LOG_APP" "$LOG_API"
}
trap cleanup EXIT

check() { # check <name> <expected> <actual>
  if [ "$2" = "$3" ]; then
    printf 'PASS  %s\n' "$1"
  else
    printf 'FAIL  %s (expected %s, got %s)\n' "$1" "$2" "$3"
    FAILED=1
  fi
}

node scripts/auth-smoke/mock-backend.mjs "$API_PORT" >"$LOG_API" 2>&1 &
API_PID=$!
NEX_API_URL="http://127.0.0.1:${API_PORT}" pnpm start --port "$APP_PORT" >"$LOG_APP" 2>&1 &
APP_PID=$!

for _ in $(seq 1 60); do
  curl -sf -o /dev/null "${BASE}/ar" && break
  sleep 1
done
curl -sf -o /dev/null "http://127.0.0.1:${API_PORT}/v1/ping" || true

# 1. no session
CODE=$(curl -s -o /dev/null -w '%{http_code}' "${BASE}/ar/home")
LOCATION=$(curl -s -o /dev/null -w '%{redirect_url}' "${BASE}/ar/home")
check "signed out /ar/home redirects" "307" "$CODE"
check "redirect keeps the destination" "${BASE}/ar/sign-in?returnTo=%2Far%2Fhome" "$LOCATION"

# 2. exchange
EXCHANGE=$(curl -s -c "$JAR" -X POST "${BASE}/api/auth/exchange" \
  -H 'content-type: application/json' -H "origin: ${BASE}" \
  -d '{"idToken":"good-token","locale":"ar"}')
check "exchange answers with the next page" '{"next":"/ar/home"}' "$EXCHANGE"
grep -q 'nex_at' "$JAR" && grep -q 'nex_rt' "$JAR" && check "both cookies were set" yes yes || check "both cookies were set" yes no
grep -qi 'HttpOnly' <(curl -s -D - -o /dev/null -X POST "${BASE}/api/auth/exchange" \
  -H 'content-type: application/json' -H "origin: ${BASE}" \
  -d '{"idToken":"good-token","locale":"ar"}') && check "access cookie is HttpOnly" yes yes || check "access cookie is HttpOnly" yes no

# 3. a bad token is a safe error, not a crash
BAD=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${BASE}/api/auth/exchange" \
  -H 'content-type: application/json' -H "origin: ${BASE}" -d '{"idToken":"nope"}')
check "a rejected proof is 401" "401" "$BAD"

# 4. cross-origin write is refused
CROSS=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${BASE}/api/auth/exchange" \
  -H 'content-type: application/json' -H 'origin: https://evil.example' -d '{"idToken":"good-token"}')
check "cross-origin exchange is 403" "403" "$CROSS"

# 5. guarded pages
check "/ar/home with a session renders" "200" "$(curl -s -b "$JAR" -o /dev/null -w '%{http_code}' "${BASE}/ar/home")"
# A role mismatch is decided in the layout, so Next answers 200 and streams the
# redirect in the RSC payload. The browser follows it; the marker proves it.
ADMIN_BODY=$(curl -s -b "$JAR" "${BASE}/ar/admin")
case "$ADMIN_BODY" in
  *"/ar/forbidden"*) check "/ar/admin with a student session is forbidden" yes yes ;;
  *) check "/ar/admin with a student session is forbidden" yes no ;;
esac

# 6. BFF data path
check "/api/v1/me without a session is 401" "401" "$(curl -s -o /dev/null -w '%{http_code}' "${BASE}/api/v1/me")"
check "/api/v1/me with a session is 200" "200" "$(curl -s -b "$JAR" -o /dev/null -w '%{http_code}' "${BASE}/api/v1/me")"

# 7. refresh rotates, logout clears
check "refresh is 204" "204" "$(curl -s -b "$JAR" -c "$JAR" -X POST "${BASE}/api/auth/refresh" -o /dev/null -w '%{http_code}')"
grep -q 'at-2' "$JAR" && check "access token rotated" yes yes || check "access token rotated" yes no
check "logout is 204" "204" "$(curl -s -b "$JAR" -c "$JAR" -X POST "${BASE}/api/auth/logout" -o /dev/null -w '%{http_code}')"
check "after logout /ar/home redirects again" "307" "$(curl -s -b "$JAR" -o /dev/null -w '%{http_code}' "${BASE}/ar/home")"

if [ "$FAILED" -ne 0 ]; then
  echo "--- app log ---"; tail -20 "$LOG_APP"
  echo "--- api log ---"; tail -20 "$LOG_API"
fi
exit "$FAILED"
