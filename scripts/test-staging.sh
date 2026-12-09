#!/usr/bin/env bash
# Run the Docker integration suite against the STAGING relay.
#
# Model: local Foundry, remote relay. scripts/test-docker.sh starts the same
# Foundry container as always, but builds no relay. Staging cannot open a
# headless browser against a Foundry container on this machine, so the
# direction turns around: this script pairs the world with staging, starts a
# local browser, joins the world as the GM, and the module in that browser
# connects out over wss://. The suite then drives staging over HTTPS.
#
# Usage:
#   scripts/test-staging.sh [major-version]     # 11 | 12 | 13 | 14 (default 13)
#
# Required (shell or env file):
#   STAGING_RELAY_URL      base URL of the staging relay, https://…
#   STAGING_API_KEY        a scoped API key that ALREADY exists on staging.
#                          Registration is off there, so the suite cannot make
#                          one. Give it every scope (tests/helpers/scopes.ts).
#   STAGING_USER_EMAIL     the account that owns that key
#   STAGING_USER_PASSWORD  its password. Needed to pair: the relay binds a
#                          connection token to the account that asked for the
#                          pairing code, and the suite only sees a client of
#                          its own account.
#   FOUNDRY_USERNAME       foundryvtt.com account, for the Foundry download
#   FOUNDRY_PASSWORD       its password
#
# Optional:
#   STAGING_ENV_FILE       env file to load first (default .env.test.staging)
#   FOUNDRY_HOST_PORT      host port for the Foundry UI (default 300<major>)
#   KEEP_RUNNING           leave the stack up after the run
#   TEST_ALLOW_PASSWORD_CHANGE=true  let the suite change the account password
#   EXAMPLES_READONLY=0    let a staging run rewrite docs/examples. It is 1 by
#                          default: staging captures differ from the local ones
#                          and would show up as churn.
#
# Guard: scripts/shared/staging-guard.sh refuses the production relay. The
# suite creates and deletes users, keys, webhooks and world data, so that
# refusal has no override. Test a URL without running anything:
#
#   scripts/test-staging.sh --check-host https://relay-staging.fly.dev
#
# .env.test: this script saves your file and puts it back at the end. The
# harness rewrites .env.test on every run, the same as the local path does.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

# shellcheck source=scripts/shared/staging-guard.sh
. "$SCRIPT_DIR/shared/staging-guard.sh"

# --- Check a URL and stop, for testing the guard ---
if [ "${1:-}" = "--check-host" ]; then
  if staging_guard_check "${2:-}"; then
    echo "OK: ${2:-} may be used."
    exit 0
  fi
  exit 1
fi

MAJOR="${1:-13}"

# --- Load the env file (credentials belong here, not in the shell history) ---
STAGING_ENV_FILE="${STAGING_ENV_FILE:-$REPO_DIR/.env.test.staging}"
if [ -f "$STAGING_ENV_FILE" ]; then
  echo "Loading env from $STAGING_ENV_FILE"
  set -a; . "$STAGING_ENV_FILE"; set +a
fi

# --- Required variables, each with the reason it is needed ---
missing=0
need() {
  local name="$1" why="$2"
  if [ -z "${!name:-}" ]; then
    echo "ERROR: $name is not set — $why" >&2
    missing=1
  fi
}
need STAGING_RELAY_URL "the base URL of the staging relay, for example https://relay-staging.fly.dev"
need STAGING_API_KEY "a scoped API key that already exists on staging; registration is off there, so the suite cannot make one"
need STAGING_USER_EMAIL "the account that owns STAGING_API_KEY; pairing signs in as that account"
need STAGING_USER_PASSWORD "the password of STAGING_USER_EMAIL"
if [ "$missing" -ne 0 ]; then
  echo "" >&2
  echo "Put them in $STAGING_ENV_FILE, or export them before the run." >&2
  exit 1
fi

# --- The guard. Nothing below runs until the host is permitted. ---
RELAY_URL="${STAGING_RELAY_URL%/}"
if ! staging_guard_check "$RELAY_URL"; then
  exit 1
fi
RELAY_HOST="$(staging_guard_host "$RELAY_URL")"

case "$MAJOR" in
  11|12|13|14) ;;
  *) echo "ERROR: Unsupported Foundry version: $MAJOR (supported: 11, 12, 13, 14)" >&2; exit 1 ;;
esac

FOUNDRY_HOST_PORT="${FOUNDRY_HOST_PORT:-300${MAJOR}}"
FOUNDRY_PUBLIC_URL="http://localhost:${FOUNDRY_HOST_PORT}"
STATE_FILE="$REPO_DIR/test-results/staging-pair.json"

echo ""
echo "=== Staging Integration Tests: Foundry v${MAJOR} ==="
echo "  Relay:    $RELAY_URL  (host: $RELAY_HOST)"
echo "  Account:  $STAGING_USER_EMAIL"
echo "  Foundry:  local container, published on ${FOUNDRY_HOST_PORT}"
echo ""

# --- Preflight: the relay answers, and the API key works ---
echo "[preflight] Checking the relay and the API key..."
if ! curl -fsS --max-time 30 "${RELAY_URL}/api/health" >/dev/null; then
  echo "ERROR: ${RELAY_URL}/api/health did not answer." >&2
  echo "  A Fly machine that scaled to zero needs a moment. Try again." >&2
  exit 1
fi

PREFLIGHT_HEADERS="$(mktemp)"
PREFLIGHT_STATUS="$(curl -sS --max-time 30 -o /dev/null -D "$PREFLIGHT_HEADERS" \
  -H "x-api-key: ${STAGING_API_KEY}" "${RELAY_URL}/clients" -w '%{http_code}')" || true
if [ "$PREFLIGHT_STATUS" != "200" ]; then
  echo "ERROR: GET ${RELAY_URL}/clients answered $PREFLIGHT_STATUS with the given API key." >&2
  echo "  The key must exist on this relay, be enabled, and hold every scope." >&2
  rm -f "$PREFLIGHT_HEADERS"
  exit 1
fi

# The suite makes thousands of requests. Staging caps the month at 5000 by
# default, so say what is left before the run rather than after it fails.
MONTHLY_LEFT="$(grep -i '^x-ratelimit-monthly-remaining:' "$PREFLIGHT_HEADERS" | tr -d '\r' | awk '{print $2}' | head -n1)"
PER_MINUTE="$(grep -i '^x-ratelimit-limit:' "$PREFLIGHT_HEADERS" | tr -d '\r' | awk '{print $2}' | head -n1)"
rm -f "$PREFLIGHT_HEADERS"
[ -n "${PER_MINUTE:-}" ] && echo "  Per-minute limit: ${PER_MINUTE}"
if [ -n "${MONTHLY_LEFT:-}" ]; then
  echo "  Monthly requests left: ${MONTHLY_LEFT}"
  if [ "$MONTHLY_LEFT" -lt 3000 ] 2>/dev/null; then
    echo "  WARNING: a full suite run makes a few thousand requests. This one can hit the monthly cap." >&2
  fi
fi
echo "  Preflight OK."

# --- Save .env.test, and put it back whatever happens ---
ENV_TEST="$REPO_DIR/.env.test"
ENV_TEST_BACKUP=""
if [ -f "$ENV_TEST" ]; then
  ENV_TEST_BACKUP="${ENV_TEST}.staging-backup.$(date +%Y%m%d-%H%M%S)"
  cp "$ENV_TEST" "$ENV_TEST_BACKUP"
  echo "  Saved your .env.test to $(basename "$ENV_TEST_BACKUP") — the harness rewrites it for this run."
fi

# --- Keep the committed API examples as they are ---
# The suites write docs/examples as they run. The local Docker run is the
# source of the committed captures, so a staging run must not change them.
# EXAMPLES_READONLY=0 lets a staging run write them.
EXAMPLES_SNAPSHOT=""
if [ "${EXAMPLES_READONLY:-1}" = "1" ] && [ -d "$REPO_DIR/docs/examples" ]; then
  EXAMPLES_SNAPSHOT="$(mktemp -d)"
  cp -a "$REPO_DIR/docs/examples/." "$EXAMPLES_SNAPSHOT/"
fi

cleanup() {
  # Every run mints a connection token on staging. A token that stays is a
  # live credential for the account, so delete it before the state file goes.
  if [ -f "$STATE_FILE" ]; then
    RELAY_USER_EMAIL="$STAGING_USER_EMAIL" \
    RELAY_USER_PASSWORD="$STAGING_USER_PASSWORD" \
      npx tsx "$SCRIPT_DIR/stagingClient.ts" revoke --state "$STATE_FILE" || true
  fi
  # The state file holds a live connection token.
  rm -f "$STATE_FILE"
  if [ -n "$EXAMPLES_SNAPSHOT" ] && [ -d "$EXAMPLES_SNAPSHOT" ]; then
    # A capture file that the run added holds staging data, and the copy
    # below does not remove it. Remove each file that the snapshot lacks. A
    # file that you add by hand during the run goes also.
    (cd "$REPO_DIR/docs/examples" && find . -type f -print0) | while IFS= read -r -d '' added; do
      [ -e "$EXAMPLES_SNAPSHOT/$added" ] || rm -f "$REPO_DIR/docs/examples/$added"
    done
    cp -a "$EXAMPLES_SNAPSHOT/." "$REPO_DIR/docs/examples/"
    rm -rf "$EXAMPLES_SNAPSHOT"
    echo "docs/examples restored — the local runs own the committed captures."
  fi
  if [ -n "$ENV_TEST_BACKUP" ] && [ -f "$ENV_TEST_BACKUP" ]; then
    if [ -n "${KEEP_RUNNING:-}" ]; then
      echo "KEEP_RUNNING set — .env.test still points at staging. Your file is at $ENV_TEST_BACKUP"
    else
      mv "$ENV_TEST_BACKUP" "$ENV_TEST"
      echo "Put your .env.test back."
    fi
  elif [ -z "${KEEP_RUNNING:-}" ]; then
    # You had no .env.test. The harness wrote one with the staging API key.
    rm -f "$ENV_TEST"
  fi
}
trap cleanup EXIT
trap 'exit 130' INT TERM

# --- Pair the world with staging, before Foundry starts ---
# The world config must already carry the clientId and the relay URL: they are
# world settings, and the module refuses to send a token to a URL the world did
# not pair against. Pairing needs no world, so this order works.
echo "[pair] Pairing the world with $RELAY_HOST..."
RELAY_HTTP_URL="$RELAY_URL" \
RELAY_USER_EMAIL="$STAGING_USER_EMAIL" \
RELAY_USER_PASSWORD="$STAGING_USER_PASSWORD" \
FOUNDRY_PUBLIC_URL="$FOUNDRY_PUBLIC_URL" \
FOUNDRY_WORLD=test-world \
  npx tsx "$SCRIPT_DIR/stagingClient.ts" pair --state "$STATE_FILE"

RELAY_CLIENT_ID="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["clientId"])' "$STATE_FILE")"
RELAY_WS_URL="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["relayWsUrl"])' "$STATE_FILE")"

# --- Hand the run to the shared harness ---
# scripts/generate-foundry-configs.ts reads these two and writes them into the
# generated world config.
export RELAY_WS_URL RELAY_CLIENT_ID

# Lines appended to the .env.test that the harness writes.
#   TEST_API_KEY       pre-provisioned mode: no account is registered or deleted
#   TEST_USER_*        session-only /auth suites log in with these
#   TEST_SKIP_ADMIN    staging serves the admin panel on the Fly private
#                      network only, so the public URL has none. Failed admin
#                      logins would also trip the 15-minute IP lockout.
#   TEST_REMOTE_RELAY  marks the checks that a remote relay cannot support
export ENV_TEST_EXTRA="TEST_API_KEY=${STAGING_API_KEY}
TEST_USER_EMAIL=${STAGING_USER_EMAIL}
TEST_USER_PASSWORD=${STAGING_USER_PASSWORD}
TEST_SKIP_ADMIN=true
TEST_REMOTE_RELAY=true${TEST_ALLOW_PASSWORD_CHANGE:+
TEST_ALLOW_PASSWORD_CHANGE=${TEST_ALLOW_PASSWORD_CHANGE}}"

# The command that holds the relay connection open for the whole run. The
# harness starts it after the world is active and stops it at teardown.
client_cmd="RELAY_API_KEY=$(printf '%q' "$STAGING_API_KEY")"
client_cmd="$client_cmd FOUNDRY_PUBLIC_URL=$(printf '%q' "$FOUNDRY_PUBLIC_URL")"
client_cmd="$client_cmd FOUNDRY_WORLD=test-world FOUNDRY_GM_USERNAME=Gamemaster"
client_cmd="$client_cmd FOUNDRY_GM_PASSWORD=$(printf '%q' "${GM_PASSWORD-}")"
client_cmd="$client_cmd npx tsx $(printf '%q' "$SCRIPT_DIR/stagingClient.ts")"
client_cmd="$client_cmd connect --state $(printf '%q' "$STATE_FILE")"
export EXTERNAL_CLIENT_CMD="$client_cmd"

export RELAY_MODE=external
export EXTERNAL_RELAY_URL="$RELAY_URL"
export FOUNDRY_HOST_PORT
export COMPOSE_EXTRA_FILE="${COMPOSE_EXTRA_FILE:-docker-compose.ui.yml}"

echo ""
"$SCRIPT_DIR/test-docker.sh" "$MAJOR"
