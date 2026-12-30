#!/usr/bin/env bash
# Auth smoke test against the catch-all BFF: proves the cookies, the internal
# refresh-and-retry and the route guards work without a real Google client or
# the Go backend.
#
#   pnpm dev --port 3000   (started by this script)
#   bash scripts/auth-smoke/smoke.sh
#
# `next dev` on purpose: production cookies are Secure, and curl will not send
# a Secure cookie over plain http.
set -u

APP_PORT="${APP_PORT:-3100}"
API_PORT="${API_PORT:-18081}"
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
NEX_API_URL="http://127.0.0.1:${API_PORT}" pnpm dev --port "$APP_PORT" >"$LOG_APP" 2>&1 &
APP_PID=$!

for _ in $(seq 1 90); do
  curl -sf -o /dev/null "${BASE}/ar" && break
  sleep 1
done

# 1. signed out
check "signed out /ar/home redirects" "307" "$(curl -s -o /dev/null -w '%{http_code}' "${BASE}/ar/home")"
check "redirect lands on sign-in" "${BASE}/ar/sign-in" "$(curl -s -o /dev/null -w '%{redirect_url}' "${BASE}/ar/home")"

# 2. exchange through the catch-all BFF: cookies in, user out
EXCHANGE=$(curl -s -c "$JAR" -X POST "${BASE}/api/v1/auth/exchange" \
  -H 'content-type: application/json' -H "origin: ${BASE}" -d '{"idToken":"good-token"}')
case "$EXCHANGE" in
  *'"user"'*) check "exchange answers with the user" yes yes ;;
  *) check "exchange answers with the user" yes no ;;
esac
case "$EXCHANGE" in
  *accessToken*) check "no token in the response body" yes no ;;
  *) check "no token in the response body" yes yes ;;
esac
grep -q 'nex_at' "$JAR" && grep -q 'nex_rt' "$JAR" && check "both cookies were set" yes yes || check "both cookies were set" yes no
curl -s -D - -o /dev/null -X POST "${BASE}/api/v1/auth/exchange" \
  -H 'content-type: application/json' -H "origin: ${BASE}" -d '{"idToken":"good-token"}' \
  | grep -qi 'httponly' && check "access cookie is HttpOnly" yes yes || check "access cookie is HttpOnly" yes no

# 3. a rejected proof stays a safe error
check "a rejected proof is 401" "401" "$(curl -s -o /dev/null -w '%{http_code}' -X POST \
  "${BASE}/api/v1/auth/exchange" -H 'content-type: application/json' -d '{"idToken":"nope"}')"

# 4. the BFF refreshes an expired access token once and retries
check "/api/v1/me refreshes an expired token" "200" "$(curl -s -b "$JAR" -c "$JAR" -o /dev/null -w '%{http_code}' "${BASE}/api/v1/me")"
grep -q 'at-2' "$JAR" && check "access token rotated" yes yes || check "access token rotated" yes no

# 5. no session at all
check "/api/v1/me without a session is 401" "401" "$(curl -s -o /dev/null -w '%{http_code}' "${BASE}/api/v1/me")"

# 6. guards
check "/ar/home with a session renders" "200" "$(curl -s -b "$JAR" -o /dev/null -w '%{http_code}' "${BASE}/ar/home")"
check "/ar/forbidden renders" "200" "$(curl -s -o /dev/null -w '%{http_code}' "${BASE}/ar/forbidden")"
ADMIN_BODY=$(curl -s -b "$JAR" "${BASE}/ar/admin")
case "$ADMIN_BODY" in
  *"/ar/forbidden"*) check "/ar/admin with a student session is forbidden" yes yes ;;
  *) check "/ar/admin with a student session is forbidden" yes no ;;
esac
ONBOARD=$(curl -s -b "$JAR" "${BASE}/ar/onboarding")
case "$ONBOARD" in
  *"question"*|*"سؤال"*) check "/ar/onboarding renders the three questions" yes yes ;;
  *) check "/ar/onboarding renders the three questions" yes no ;;
esac

# 7. slice 3: dashboard, roadmap list, roadmap detail, topic, and a topic move
ROADMAP=00000000-0000-7000-8000-0000000000e1
TOPIC=00000000-0000-7000-8000-0000000000f1
HOME_BODY=$(curl -s -b "$JAR" "${BASE}/ar/home")
case "$HOME_BODY" in
  *"خطوتك التالية"*) check "/ar/home renders the next step card" yes yes ;;
  *) check "/ar/home renders the next step card" yes no ;;
esac
LEARN_BODY=$(curl -s -b "$JAR" "${BASE}/ar/learn")
case "$LEARN_BODY" in
  *"أساسيات الواجهات"*) check "/ar/learn lists the published roadmap" yes yes ;;
  *) check "/ar/learn lists the published roadmap" yes no ;;
esac
ROADMAP_BODY=$(curl -s -b "$JAR" "${BASE}/ar/learn/${ROADMAP}")
case "$ROADMAP_BODY" in
  *"بنية الصفحة"*) check "/ar/learn/<id> lists the topics" yes yes ;;
  *) check "/ar/learn/<id> lists the topics" yes no ;;
esac
TOPIC_BODY=$(curl -s -b "$JAR" "${BASE}/ar/learn/${ROADMAP}/topics/${TOPIC}")
case "$TOPIC_BODY" in
  *"دليل MDN"*) check "/ar/learn/<id>/topics/<id> shows the resource" yes yes ;;
  *) check "/ar/learn/<id>/topics/<id> shows the resource" yes no ;;
esac
MOVE=$(curl -s -b "$JAR" -X PUT "${BASE}/api/v1/me/roadmaps/${ROADMAP}/topics/${TOPIC}" \
  -H 'content-type: application/json' -H 'If-Match: "2"' -d '{"status":"done"}')
case "$MOVE" in
  *'"status":"done"'*) check "a topic move is saved through the BFF" yes yes ;;
  *) check "a topic move is saved through the BFF" yes no ;;
esac
AFTER=$(curl -s -b "$JAR" "${BASE}/api/v1/me/roadmaps/${ROADMAP}")
case "$AFTER" in
  *'"status":"done"'*) check "the topic state persists" yes yes ;;
  *) check "the topic state persists" yes no ;;
esac

# 8. logout clears the pair
check "logout is 204" "204" "$(curl -s -b "$JAR" -c "$JAR" -X POST "${BASE}/api/v1/auth/logout" -o /dev/null -w '%{http_code}')"
check "after logout /ar/home redirects again" "307" "$(curl -s -b "$JAR" -o /dev/null -w '%{http_code}' "${BASE}/ar/home")"

if [ "$FAILED" -ne 0 ]; then
  echo "--- app log ---"; tail -30 "$LOG_APP"
  echo "--- api log ---"; tail -20 "$LOG_API"
fi
exit "$FAILED"
