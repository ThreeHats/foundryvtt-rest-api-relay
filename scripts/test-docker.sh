#!/usr/bin/env bash
# Run the integration suite against a Docker-managed Foundry + relay stack.
#
# quicksilvervtt-lite serves Foundry with the REST API module installed. The
# relay opens a headless browser against it through /start-session, the module
# connects back, and Jest then drives the relay's HTTP API.
#
# Usage:
#   scripts/test-docker.sh [major]              # 11 | 12 | 13 | 14 (default 13)
#   DB_BACKEND=postgres scripts/test-docker.sh 13
#   RELAY_HOST_PORT=3011 scripts/test-docker.sh # beside a dev relay on 3010
#
# Credentials come from an env file (default .env.test.docker, override with
# ENV_FILE). It takes the same variables as a quicksilvervtt-lite .env, so an
# existing one works as it is:
#   FOUNDRY_USERNAME=you@example.com
#   FOUNDRY_PASSWORD=your-foundryvtt-password
#   FOUNDRY_LICENSE_KEY=...   # lets a warm cache boot without the login
#
# Optional env (env file or shell):
#   DB_BACKEND       — sqlite (default) | postgres. Postgres adds a database
#                      service, checks the fresh and upgrade migration paths,
#                      and runs the Postgres-gated Go tests.
#   TEST_VARIANT     — module loadout (default midi-on). See
#                      scripts/generate-foundry-configs.ts.
#   RELAY_HOST_PORT  — host port for the relay (default 3010)
#   FOUNDRY_HOST_PORT— publish the Foundry UI on this host port. Required for
#                      RELAY_MODE=external, and it gives the cross-client
#                      suites a route to Foundry.
#   FOUNDRY_CACHE_DIR— host cache for Foundry release zips (default
#                      test-results/foundry-cache). Keep it: a cold download
#                      on every run trips foundryvtt.com's rate limit.
#   FOUNDRY_V<major>_BUILD — pin one exact build, e.g. FOUNDRY_V14_BUILD=14.367.
#                      Unset follows the major tag, so the build then depends on
#                      the day of the run. Every run prints the build it used.
#   FOUNDRY_IMAGE    — a full image reference, for example
#                      threehats/quicksilvervtt-lite@sha256:<digest>. It
#                      replaces the tag, so the run tests exactly that image.
#   FOUNDRY_DOWNLOAD_LOCK — a lock file that the run holds while Foundry starts
#                      (the download and the install). Give each tool that
#                      downloads Foundry with one account the same file, so
#                      that only one download runs at a time. Unset: no lock.
#                      scripts/test-docker-multi.sh also uses it.
#                      FOUNDRY_DOWNLOAD_LOCK_WAIT is the longest wait in
#                      seconds (default 3600).
#   RELAY_WAIT       — the longest wait for the local relay, in seconds
#                      (default 300).
#   LITE_SCHEMA      — a quicksilvervtt-lite config schema file that replaces
#                      the pinned copy. See scripts/generate-foundry-configs.ts.
#   GM_PASSWORD      — world GM password. The shipped configs have none.
#   ADMIN_EMAIL / ADMIN_PASSWORD — the admin account the relay seeds and the
#                      admin suite logs in as. Defaults are test values.
#   MODULE_PATH      — foundryvtt-rest-api checkout (default ../foundryvtt-rest-api)
#   TEST_GPU         — on (default) | off. On gives the relay Chrome and the
#                      test Chrome the GPU. Off makes both use SwiftShader.
#   KEEP_RUNNING     — leave the stack up after the run, to debug it
#   ENV_TEST_EXTRA   — extra lines appended to the generated .env.test
#   TEST_EXPECT_SECOND_CLIENT — true | false. True makes the two-client suites
#                      fail when the test process has no Chrome or no route to
#                      Foundry. False lets them record a skip. Default with a
#                      local relay: true when this host has Chrome and Foundry
#                      answers it, else false. A line in ENV_TEST_EXTRA also
#                      sets it. The run prints the mode it uses.
#   TEST_EXPECT_SYSTEMS — game systems that the run must have (default: the
#                      system of the world config). Empty turns the check off.
#   TEST_REQUIRE_MODULE_4: true (default) | false. This script builds the
#                      module from MODULE_PATH. True makes the suites of the
#                      4.0 parameters fail when that module is older than
#                      4.0.0. False lets them record a skip: use it for a run
#                      with an old module, for example 3.4.1. A line in
#                      ENV_TEST_EXTRA also sets it.
#
# RELAY_MODE=external points the same Foundry stack at a relay that already
# runs somewhere else. Nothing here starts that relay, waits on it, or writes
# its credentials, and the Postgres migration checks are skipped with it.
# scripts/test-staging.sh drives that mode; do not set it by hand. It also
# needs EXTERNAL_RELAY_URL and EXTERNAL_CLIENT_CMD — the command that joins the
# local world to the remote relay.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
MAJOR="${1:-13}"

# Database backend dimension. Does nothing unless DB_BACKEND=postgres.
# shellcheck source=scripts/shared/postgres-backend.sh
. "$SCRIPT_DIR/shared/postgres-backend.sh"
# shellcheck source=scripts/shared/foundry-cache.sh
. "$SCRIPT_DIR/shared/foundry-cache.sh"
# shellcheck source=scripts/shared/second-client.sh
. "$SCRIPT_DIR/shared/second-client.sh"
# shellcheck source=scripts/shared/staging-guard.sh
. "$SCRIPT_DIR/shared/staging-guard.sh"
# shellcheck source=scripts/shared/download-lock.sh
. "$SCRIPT_DIR/shared/download-lock.sh"

# --- Run outcome ---
# Each exit writes test-results/harness-outcome.json, so a caller can tell
# where the run stopped. "phase" is one of:
#   prepare  before `compose up`: the env, the module build, the configs
#   stack    `compose up`, the relay and the Postgres checks
#   foundry  the wait for the Foundry world, and the build check
#   client   the external relay client (RELAY_MODE=external)
#   jest     the suite ran. exitCode is then the exit code of Jest.
OUTCOME_FILE="$REPO_DIR/test-results/harness-outcome.json"
SETUP_RESULT_FILE="$REPO_DIR/test-results/.quicksilver-setup-result.json"
HARNESS_PHASE=prepare
RESOLVED_BUILD=""
FOUNDRY_IMAGE_REF=""
mkdir -p "$REPO_DIR/test-results"
rm -f "$OUTCOME_FILE" "$SETUP_RESULT_FILE"
write_outcome() {
  python3 -c 'import json, sys
json.dump({"phase": sys.argv[2], "exitCode": int(sys.argv[3]), "build": sys.argv[4], "image": sys.argv[5]}, open(sys.argv[1], "w"))' \
    "$OUTCOME_FILE" "$HARNESS_PHASE" "$1" "$RESOLVED_BUILD" "$FOUNDRY_IMAGE_REF" 2>/dev/null || true
}
trap 'write_outcome $?' EXIT
# Convert INT/TERM into a normal exit so the EXIT trap always runs — a killed
# run must not leak the Foundry/relay containers (and the headless Chrome
# sessions inside the relay).
trap 'exit 130' INT TERM

# --- Load env file (same format as a quicksilvervtt-lite .env) ---
ENV_FILE="${ENV_FILE:-$REPO_DIR/.env.test.docker}"
if [ -f "$ENV_FILE" ]; then
  echo "Loading env from $ENV_FILE"
  set -a; . "$ENV_FILE"; set +a
fi

# The quicksilvervtt-lite image is selected by major version (its tag tracks that
# major's latest Foundry build, with the matching Node version).
case "$MAJOR" in
  11|12|13|14) ;;
  *) echo "ERROR: Unsupported Foundry version: $MAJOR (supported: 11, 12, 13, 14)" >&2; exit 1 ;;
esac

# Optional exact-build pin, e.g. FOUNDRY_V14_BUILD=14.367. Unset keeps the bare
# major tag, so an existing command behaves as before.
BUILD_VAR="FOUNDRY_V${MAJOR}_BUILD"
FOUNDRY_BUILD="${!BUILD_VAR:-}"
if [ -n "$FOUNDRY_BUILD" ]; then
  case "$FOUNDRY_BUILD" in
    "$MAJOR".*) ;;
    *) echo "ERROR: ${BUILD_VAR}=${FOUNDRY_BUILD} is not a build of major ${MAJOR}." >&2; exit 1 ;;
  esac
fi
FOUNDRY_IMAGE_TAG="${FOUNDRY_BUILD:-$MAJOR}"
export FOUNDRY_IMAGE_TAG
# The image that compose starts: FOUNDRY_IMAGE when it is set, else the tag.
FOUNDRY_IMAGE_REF="${FOUNDRY_IMAGE:-threehats/quicksilvervtt-lite:${FOUNDRY_IMAGE_TAG}}"

# The build reported by a live Foundry, from its /api/status payload.
build_of() { printf '%s' "$1" | sed -n 's/.*"version":"\([^"]*\)".*/\1/p'; }

DB_BACKEND="${DB_BACKEND:-sqlite}"

TEST_GPU="${TEST_GPU:-on}"
case "$TEST_GPU" in
  on) CHROME_GPU_MODE="${CHROME_GPU_MODE:-auto}" ;;
  off) CHROME_GPU_MODE=swiftshader ;;
  *) echo "ERROR: TEST_GPU must be 'on' or 'off' (got '$TEST_GPU')" >&2; exit 1 ;;
esac
export TEST_GPU CHROME_GPU_MODE

# --- Relay mode: build one here, or use one that already runs elsewhere ---
RELAY_MODE="${RELAY_MODE:-local}"
case "$RELAY_MODE" in
  local|external) ;;
  *) echo "ERROR: RELAY_MODE must be 'local' or 'external' (got '$RELAY_MODE')" >&2; exit 1 ;;
esac

if [ "$RELAY_MODE" = "external" ]; then
  : "${EXTERNAL_RELAY_URL:?RELAY_MODE=external needs EXTERNAL_RELAY_URL}"
  # The env file above can set EXTERNAL_RELAY_URL again, so check the value
  # that this run uses, not only the one that test-staging.sh checked.
  if ! staging_guard_check "${EXTERNAL_RELAY_URL%/}"; then
    exit 1
  fi
  # The Postgres dimension checks migrations on a relay this script starts. An
  # external relay owns its own database, so the checks have nothing to act on.
  if [ "$DB_BACKEND" != "sqlite" ]; then
    echo "ERROR: DB_BACKEND=$DB_BACKEND does not apply to RELAY_MODE=external." >&2
    echo "  The external relay owns its database, so the migration checks cannot run." >&2
    exit 1
  fi
  # The suite and the local browser both reach Foundry from the host here,
  # because no relay container shares the Docker network with it.
  : "${FOUNDRY_HOST_PORT:?RELAY_MODE=external needs FOUNDRY_HOST_PORT to publish the Foundry UI}"
fi

pg_backend_init || exit 1

# foundryvtt.com credentials (for the Foundry download) — distinct from the world
# GM login the relay uses to join the world.
: "${FOUNDRY_USERNAME:?Set FOUNDRY_USERNAME (foundryvtt.com account) in $ENV_FILE or the shell}"
: "${FOUNDRY_PASSWORD:?Set FOUNDRY_PASSWORD (foundryvtt.com account) in $ENV_FILE or the shell}"

# World GM password the relay uses to join. The configs ship a passwordless GM,
# so this defaults to empty. To test a password-protected GM, set GM_PASSWORD and
# add a matching "password" to the GM in the per-version config.
GM_PASSWORD="${GM_PASSWORD-}"

MODULE_PATH="${MODULE_PATH:-$(realpath "$REPO_DIR/../foundryvtt-rest-api" 2>/dev/null || echo "")}"
if [ -z "$MODULE_PATH" ] || [ ! -d "$MODULE_PATH" ]; then
  echo "ERROR: Foundry REST API module not found at '$MODULE_PATH'" >&2
  echo "  Set MODULE_PATH to your foundryvtt-rest-api checkout." >&2
  exit 1
fi

# lib-wrapper (midi-qol's required dependency on v12) cannot be installed from its
# manifest here: its GitHub release zip trips quicksilver's streaming installer,
# which drops module.json and aborts boot. Stage it as a dev-module using a host
# unzip (which extracts the archive correctly), then mount it (docker-compose.test.yml).
# Cached across runs; re-staged only when missing.
LIBWRAPPER_SOURCE_PATH="${LIBWRAPPER_SOURCE_PATH:-$REPO_DIR/test-results/dev-modules/lib-wrapper}"
if [ ! -f "$LIBWRAPPER_SOURCE_PATH/module.json" ]; then
  echo "Staging lib-wrapper dev-module (host unzip)..."
  LW_MANIFEST="https://github.com/ruipin/fvtt-lib-wrapper/releases/latest/download/module.json"
  LW_ZIP_URL="$(curl -fsSL "$LW_MANIFEST" | python3 -c 'import sys,json; print(json.load(sys.stdin)["download"])')"
  LW_TMP="$(mktemp -d)"
  if curl -fsSL "$LW_ZIP_URL" -o "$LW_TMP/lw.zip" && unzip -q -o "$LW_TMP/lw.zip" -d "$LW_TMP/lw" \
     && [ -f "$LW_TMP/lw/module.json" ]; then
    mkdir -p "$LIBWRAPPER_SOURCE_PATH"
    cp -R "$LW_TMP/lw/." "$LIBWRAPPER_SOURCE_PATH/"
    echo "  lib-wrapper staged at $LIBWRAPPER_SOURCE_PATH ($(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["version"])' "$LIBWRAPPER_SOURCE_PATH/module.json"))"
  else
    echo "ERROR: failed to stage lib-wrapper from $LW_ZIP_URL — midi-qol will not load on v12." >&2
    rm -rf "$LW_TMP"; exit 1
  fi
  rm -rf "$LW_TMP"
fi
export LIBWRAPPER_SOURCE_PATH

RELAY_HOST_PORT="${RELAY_HOST_PORT:-3010}"   # override to coexist with a dev server on 3010
# Where every later step looks for the relay: the local container, or the URL
# of a relay that already runs elsewhere.
if [ "$RELAY_MODE" = "external" ]; then
  RELAY_BASE_URL="${EXTERNAL_RELAY_URL%/}"
else
  RELAY_BASE_URL="http://localhost:${RELAY_HOST_PORT}"
fi
# dotenv does not override a variable that is already set, so a TEST_BASE_URL
# from the shell or the env file would win over the .env.test line below.
export TEST_BASE_URL="$RELAY_BASE_URL"
# Config variants are derived from the major's base config, not committed.
# TEST_VARIANT=midi-off runs the plain dnd5e path; see scripts/generate-foundry-configs.ts.
TEST_VARIANT="${TEST_VARIANT:-midi-on}"
export TEST_VARIANT
npx tsx "$REPO_DIR/scripts/generate-foundry-configs.ts" "$MAJOR" >/dev/null || exit 1
FOUNDRY_TEST_CONFIG_FILE="$REPO_DIR/test/foundry-configs/generated/v${MAJOR}-${TEST_VARIANT}.json"
if [ ! -f "$FOUNDRY_TEST_CONFIG_FILE" ]; then
  echo "ERROR: no config for v${MAJOR} variant '${TEST_VARIANT}'" >&2
  exit 1
fi
FOUNDRY_TEST_CONFIG_FILE="$(realpath "$FOUNDRY_TEST_CONFIG_FILE")"

# Host-side cache for Foundry release zips, so the per-version `down -v` doesn't
# re-download every run and trip foundryvtt.com's rate limit. qsl-lite >=0.4.0
# serves cache hits via a file:// release URL (skipping the throttled lookup) and
# gives each major its own subdir.
HARNESS_CACHE_DIR="$REPO_DIR/test-results/foundry-cache"
FOUNDRY_CACHE_DIR="${FOUNDRY_CACHE_DIR:-$HARNESS_CACHE_DIR}"
mkdir -p "$FOUNDRY_CACHE_DIR" 2>/dev/null || true
chmod 0777 "$FOUNDRY_CACHE_DIR" 2>/dev/null || true
# Per-major subdirs do not stop a clash between uids. See
# scripts/shared/foundry-cache.sh.
open_harness_cache "$FOUNDRY_CACHE_DIR" "$HARNESS_CACHE_DIR" \
  "$FOUNDRY_IMAGE_REF" busybox
export FOUNDRY_CACHE_DIR

echo "=== Docker Integration Tests: Foundry v${MAJOR} ==="
if [ -n "${FOUNDRY_IMAGE:-}" ]; then
  echo "  Foundry image: ${FOUNDRY_IMAGE_REF} (set by FOUNDRY_IMAGE)"
elif [ -n "$FOUNDRY_BUILD" ]; then
  echo "  Foundry image: quicksilvervtt-lite:${FOUNDRY_IMAGE_TAG} (pinned by ${BUILD_VAR})"
else
  echo "  Foundry image: quicksilvervtt-lite:${FOUNDRY_IMAGE_TAG} (unpinned — tracks the newest ${MAJOR}.x build)"
fi
echo "  Module source: $MODULE_PATH"
if [ "$RELAY_MODE" = "external" ]; then
  echo "  Relay:         external — $RELAY_BASE_URL (not built, not started here)"
else
  echo "  Relay source:  $REPO_DIR"
  echo "  Relay port:    $RELAY_HOST_PORT (host) -> 3010 (container)"
fi
if pg_backend_active; then
  echo "  DB backend:    postgres (host port ${POSTGRES_HOST_PORT})"
else
  echo "  DB backend:    sqlite"
fi
if [ -n "${FOUNDRY_HOST_PORT:-}" ]; then
  echo "  Foundry:       published on host port ${FOUNDRY_HOST_PORT}"
else
  echo "  Foundry:       internal only (relay reaches it at foundry:30000)"
fi
echo ""

# --- Build the REST API module (CI=1 -> output to dist/ for the dev-module mount) ---
echo "[1/4] Building Foundry REST API module..."
(cd "$MODULE_PATH" && CI=1 npm run build)

# --- Ephemeral relay secrets (override by setting them in the env file/shell) ---
export CREDENTIALS_ENCRYPTION_KEY="${CREDENTIALS_ENCRYPTION_KEY:-$(openssl rand -hex 32)}"
export ADMIN_JWT_SECRET="${ADMIN_JWT_SECRET:-$(openssl rand -base64 32)}"

# --- Admin user the relay seeds at startup, and that the admin test suite logs in as ---
export ADMIN_EMAIL="${ADMIN_EMAIL:-admin@test.local}"
export ADMIN_PASSWORD="${ADMIN_PASSWORD:-AdminTestPass1}"

# --- Write .env.test for the Jest run ---
# FOUNDRY_V{n}_URL is passed to the relay as x-foundry-url, so it must be the
# relay's container-network view of Foundry (foundry:30000), not localhost.
echo "[2/4] Writing .env.test..."
if [ "$RELAY_MODE" = "external" ]; then
  # No relay container, so Foundry is reached from the host on its published
  # port. The session comes from outside the suite (a local browser joined to
  # the world), so the start-session flow does not run.
  cat > "$REPO_DIR/.env.test" <<EOF
TEST_BASE_URL=${RELAY_BASE_URL}
FOUNDRY_V${MAJOR}_URL=http://localhost:${FOUNDRY_HOST_PORT}
FOUNDRY_V${MAJOR}_WORLD=test-world
TEST_FOUNDRY_VERSIONS=${MAJOR}
USE_EXISTING_SESSION=true
FOUNDRY_USERNAME=Gamemaster
FOUNDRY_PASSWORD=${GM_PASSWORD}
CAPTURE_BROWSER_CONSOLE=warn
TEST_VARIANT=${TEST_VARIANT}
FOUNDRY_V${MAJOR}_BUILD=${FOUNDRY_BUILD}
EOF
else
  cat > "$REPO_DIR/.env.test" <<EOF
TEST_BASE_URL=${RELAY_BASE_URL}
FOUNDRY_V${MAJOR}_URL=http://foundry:30000
FOUNDRY_V${MAJOR}_WORLD=test-world
TEST_FOUNDRY_VERSIONS=${MAJOR}
USE_EXISTING_SESSION=false
FOUNDRY_USERNAME=Gamemaster
FOUNDRY_PASSWORD=${GM_PASSWORD}
CAPTURE_BROWSER_CONSOLE=warn
TEST_ADMIN_EMAIL=${ADMIN_EMAIL}
TEST_ADMIN_PASSWORD=${ADMIN_PASSWORD}
TEST_VARIANT=${TEST_VARIANT}
FOUNDRY_V${MAJOR}_BUILD=${FOUNDRY_BUILD}
EOF
  # This stack starts the world, thus it knows the game system. With the name
  # in TEST_EXPECT_SYSTEMS, the suites of that system fail when no client
  # reports it. Without the name they record a skip, and a broken system
  # lookup gives a green run.
  WORLD_SYSTEMS="$(python3 -c 'import json, sys
print(",".join(sorted({json.load(open(p)).get("world", {}).get("system", "") for p in sys.argv[1:]} - {""})))' "$FOUNDRY_TEST_CONFIG_FILE")" || exit 1
  echo "TEST_EXPECT_SYSTEMS=${TEST_EXPECT_SYSTEMS-$WORLD_SYSTEMS}" >> "$REPO_DIR/.env.test"
fi

# The module comes from MODULE_PATH, thus it must have the 4.0 parameters.
# With true, an old module fails the 4.0 suites, and no skip hides them.
echo "TEST_REQUIRE_MODULE_4=${TEST_REQUIRE_MODULE_4:-true}" >> "$REPO_DIR/.env.test"

# This script owns the Foundry server of a local run, thus world-switch.test.ts
# can stop its world. The key is FOUNDRY_ADMIN_KEY of docker-compose.test.yml.
# Module 4.0.0 and earlier keep one pairing for each browser and fail that suite.
# For such a module, set TEST_FOUNDRY_ADMIN_KEY to an empty value: the suite then skips.
if [ "$RELAY_MODE" = "local" ] && [ "${TEST_REQUIRE_MODULE_4:-true}" = "true" ]; then
  echo "TEST_FOUNDRY_ADMIN_KEY=${TEST_FOUNDRY_ADMIN_KEY-testpassword}" >> "$REPO_DIR/.env.test"
fi

# Caller-supplied lines. They come after the block above, thus they win over
# it. The Foundry address comes later and wins over a line here. A
# TEST_EXPECT_SECOND_CLIENT line here stays: see write_second_client_mode.
if [ -n "${ENV_TEST_EXTRA:-}" ]; then
  printf '%s\n' "$ENV_TEST_EXTRA" >> "$REPO_DIR/.env.test"
fi

# --- Start the stack ---
if [ "$RELAY_MODE" = "external" ]; then
  echo "[3/4] Starting Docker stack (Foundry v${MAJOR} only)..."
else
  echo "[3/4] Starting Docker stack (Foundry v${MAJOR} + relay)..."
fi
cd "$REPO_DIR"
# Export the compose vars so both `up` here and `down` in the teardown trap can
# interpolate the file (otherwise teardown fails to parse the volume specs).
export FOUNDRY_MAJOR="$MAJOR"
export RELAY_HOST_PORT FOUNDRY_TEST_CONFIG_FILE
export MODULE_SOURCE_PATH="$MODULE_PATH/dist"
# Extra compose file(s) layered on top of the base stack, e.g.
# COMPOSE_EXTRA_FILE=docker-compose.ui.yml to publish the Foundry UI. Combined
# with COMPOSE_PROJECT_NAME this lets several majors run side by side.
COMPOSE_ARGS=(-f docker-compose.test.yml)
PG_FILE="$(pg_compose_file)"
[ -n "$PG_FILE" ] && COMPOSE_ARGS+=(-f "$PG_FILE")
[ -n "${COMPOSE_EXTRA_FILE:-}" ] && COMPOSE_ARGS+=(-f "$COMPOSE_EXTRA_FILE")
pg_set_compose "${COMPOSE_ARGS[@]}"

# Held from here until the world is active or the wait gives up.
acquire_download_lock || exit 1

# PID of EXTERNAL_CLIENT_CMD, so teardown can stop it.
EXTERNAL_CLIENT_PID=""

teardown() {
  release_download_lock
  if [ -n "$EXTERNAL_CLIENT_PID" ] && kill -0 "$EXTERNAL_CLIENT_PID" 2>/dev/null; then
    echo "Stopping the external relay client..."
    kill "$EXTERNAL_CLIENT_PID" 2>/dev/null || true
    wait "$EXTERNAL_CLIENT_PID" 2>/dev/null || true
  fi
  pg_examples_restore "$REPO_DIR"
  # What lite wrote about its setup, for the caller. The file is absent when
  # the container did not get that far. `docker cp` also reads a container
  # that stopped.
  docker cp "$(docker compose "${COMPOSE_ARGS[@]}" ps -aq foundry 2>/dev/null | head -n1)":/data/.quicksilver-setup-result.json \
    "$SETUP_RESULT_FILE" >/dev/null 2>&1 || true
  if [ -n "${KEEP_RUNNING:-}" ]; then
    echo ""
    echo "KEEP_RUNNING set — stack left up. Relay: ${RELAY_BASE_URL}${FOUNDRY_HOST_PORT:+  Foundry UI: http://localhost:${FOUNDRY_HOST_PORT}}"
    echo "Stop with: ${COMPOSE_PROJECT_NAME:+COMPOSE_PROJECT_NAME=$COMPOSE_PROJECT_NAME }docker compose ${COMPOSE_ARGS[*]} down -v"
  else
    echo "Tearing down..."
    docker compose "${COMPOSE_ARGS[@]}" down -v
  fi
}
# The stack exists from the first `up`, also when `up` fails part way.
# A failure in the teardown must not change the exit status of the run.
trap 'rc=$?; write_outcome "$rc"; set +e; teardown; exit "$rc"' EXIT
HARNESS_PHASE=stack

if [ "$RELAY_MODE" = "external" ]; then
  # Start Foundry alone. Naming the service also keeps the relay image from
  # being built, which an external run has no use for.
  docker compose "${COMPOSE_ARGS[@]}" up -d foundry
else
  docker compose "${COMPOSE_ARGS[@]}" up -d --build
fi


# --- Wait for relay ---
pg_wait_ready || exit 1
echo "  Waiting for relay at ${RELAY_BASE_URL}..."
if [ "$RELAY_MODE" = "external" ]; then
  # A remote relay is not ours to restart, so give up instead of waiting for
  # ever. A Fly machine that scaled to zero needs a moment to start.
  RELAY_WAITED=0; RELAY_MAX_WAIT="${EXTERNAL_RELAY_WAIT:-120}"
  until curl -fsS --max-time 20 "${RELAY_BASE_URL}/api/health" >/dev/null 2>&1; do
    sleep 5; RELAY_WAITED=$((RELAY_WAITED + 5))
    if [ "$RELAY_WAITED" -ge "$RELAY_MAX_WAIT" ]; then
      echo "ERROR: ${RELAY_BASE_URL}/api/health did not answer within ${RELAY_MAX_WAIT}s." >&2
      exit 1
    fi
  done
else
  RELAY_MAX_WAIT="$(relay_wait_limit)" || exit 1
  RELAY_WAITED=0
  until curl -fsS "${RELAY_BASE_URL}/api/health" >/dev/null 2>&1; do
    sleep 2; RELAY_WAITED=$((RELAY_WAITED + 2))
    if [ "$RELAY_WAITED" -ge "$RELAY_MAX_WAIT" ]; then
      echo "ERROR: the relay at ${RELAY_BASE_URL} was not healthy within ${RELAY_MAX_WAIT}s. Recent logs:" >&2
      docker compose "${COMPOSE_ARGS[@]}" logs --tail=60 relay >&2 || true
      exit 1
    fi
  done
fi
echo "  Relay healthy."

# --- Postgres migration checks (run while Foundry boots) ---
pg_check_fresh || exit 1
pg_upgrade_scenario || exit 1
pg_run_go_tests "$REPO_DIR" || exit 1

# --- Wait for Foundry to finish downloading + load the world ---
HARNESS_PHASE=foundry
echo "  Waiting for Foundry world (first run downloads Foundry + dnd5e, can take minutes)..."
WAITED=0; MAX_WAIT=600
# Check via the relay container, which shares the Docker network with Foundry —
# no Foundry host port needed. An external run has no relay container, so it
# probes the published port from the host instead.
if [ "$RELAY_MODE" = "external" ]; then
  foundry_active() { curl -fsS "http://localhost:${FOUNDRY_HOST_PORT}/api/status" 2>/dev/null | grep -q '"active":true'; }
else
  foundry_active() { docker compose "${COMPOSE_ARGS[@]}" exec -T relay \
      curl -fsS http://foundry:30000/api/status 2>/dev/null | grep -q '"active":true'; }
fi
until foundry_active; do
  sleep 5; WAITED=$((WAITED + 5))
  if [ "$WAITED" -ge "$MAX_WAIT" ]; then
    echo "ERROR: Foundry world not active within ${MAX_WAIT}s. Recent logs:" >&2
    echo "  If Foundry logged \"not available to auto-launch\", the Foundry build can be older than the game system needs." >&2
    echo "  Pull the image again, or set ${BUILD_VAR} to a newer build." >&2
    docker compose "${COMPOSE_ARGS[@]}" logs --tail=60 foundry >&2
    exit 1
  fi
  [ $((WAITED % 30)) -eq 0 ] && echo "  ...still waiting (${WAITED}s)"
done
release_download_lock
echo "  Foundry world active."

# The build this run really used. Unpinned, it is whatever the major tag held
# today, so print it: that is what makes an upstream bump visible.
for _ in 1 2 3; do
  if [ "$RELAY_MODE" = "external" ]; then
    FOUNDRY_STATUS="$(curl -fsS "http://localhost:${FOUNDRY_HOST_PORT}/api/status" 2>/dev/null || true)"
  else
    FOUNDRY_STATUS="$(docker compose "${COMPOSE_ARGS[@]}" exec -T relay \
      curl -fsS http://foundry:30000/api/status 2>/dev/null || true)"
  fi
  RESOLVED_BUILD="$(build_of "$FOUNDRY_STATUS")"
  [ -n "$RESOLVED_BUILD" ] && break
  sleep 2
done
if [ -n "${FOUNDRY_IMAGE:-}" ] && [ -n "$RESOLVED_BUILD" ] && [ "${RESOLVED_BUILD%%.*}" != "$MAJOR" ]; then
  echo "ERROR: FOUNDRY_IMAGE runs Foundry ${RESOLVED_BUILD}, but this run is for major ${MAJOR}." >&2
  exit 1
fi
if [ -n "$RESOLVED_BUILD" ]; then
  echo "  Foundry build: ${RESOLVED_BUILD}${FOUNDRY_BUILD:+ (pinned)}"
  if [ -n "$FOUNDRY_BUILD" ] && [ "$RESOLVED_BUILD" != "$FOUNDRY_BUILD" ]; then
    echo "  WARNING: ${BUILD_VAR}=${FOUNDRY_BUILD}, but the image runs ${RESOLVED_BUILD}." >&2
  fi
else
  echo "  WARNING: could not read the Foundry build from /api/status." >&2
fi

# --- Tell the suite where Foundry is ---
# The cross-client suites start a second browser and join the world with it, so
# the test process (outside the Docker network) needs a route to Foundry. Left
# to itself, tests/helpers/foundryBrowser.ts asks Docker, and it refuses to
# guess when two stacks serve the same world name — the whole suite then skips.
# Name this stack's Foundry instead: the published UI port when there is one,
# else this project's own container address.
FOUNDRY_TEST_URL=""
if [ -n "${FOUNDRY_HOST_PORT:-}" ]; then
  FOUNDRY_TEST_URL="http://localhost:${FOUNDRY_HOST_PORT}"
  echo "FOUNDRY_HOST_PORT=${FOUNDRY_HOST_PORT}" >> "$REPO_DIR/.env.test"
  echo "  Foundry for the test process: http://localhost:${FOUNDRY_HOST_PORT}"
else
  FOUNDRY_CONTAINER_IP="$(docker compose "${COMPOSE_ARGS[@]}" ps -q foundry 2>/dev/null \
    | head -n1 \
    | xargs -r docker inspect --format '{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}' 2>/dev/null \
    | awk '{print $1}')"
  if [ -n "${FOUNDRY_CONTAINER_IP:-}" ]; then
    FOUNDRY_TEST_URL="http://${FOUNDRY_CONTAINER_IP}:30000"
    echo "FOUNDRY_PUBLIC_URL=http://${FOUNDRY_CONTAINER_IP}:30000" >> "$REPO_DIR/.env.test"
    echo "  Foundry for the test process: http://${FOUNDRY_CONTAINER_IP}:30000"
  else
    echo "  WARNING: could not read the Foundry container address — cross-client suites will skip." >&2
  fi
fi
# On a host that has Chrome and a route to Foundry, the two-client suites must
# run: they then fail when one of the two is absent, and do not record a skip.
# On other hosts the skip stays. See scripts/shared/second-client.sh.
if [ "$RELAY_MODE" = "local" ]; then
  write_second_client_mode "$REPO_DIR/.env.test" ${FOUNDRY_TEST_URL:+"$FOUNDRY_TEST_URL"}
fi

# --- Connect the world to the external relay ---
# The local stack has no relay for the module to find, so the caller supplies
# the command that joins the world and holds the connection. It must print
# "STAGING_CLIENT_ID=<id>" when the relay lists the client, and must keep
# running until it is stopped.
if [ -n "${EXTERNAL_CLIENT_CMD:-}" ]; then
  HARNESS_PHASE=client
  echo "  Connecting the world to ${RELAY_BASE_URL}..."
  EXTERNAL_CLIENT_LOG="$REPO_DIR/test-results/external-client.log"
  mkdir -p "$(dirname "$EXTERNAL_CLIENT_LOG")"
  : > "$EXTERNAL_CLIENT_LOG"
  ( eval "$EXTERNAL_CLIENT_CMD" ) >>"$EXTERNAL_CLIENT_LOG" 2>&1 &
  EXTERNAL_CLIENT_PID=$!
  CLIENT_WAITED=0; CLIENT_MAX_WAIT="${EXTERNAL_CLIENT_WAIT:-300}"
  until grep -q '^STAGING_CLIENT_ID=' "$EXTERNAL_CLIENT_LOG" 2>/dev/null; do
    if ! kill -0 "$EXTERNAL_CLIENT_PID" 2>/dev/null; then
      echo "ERROR: the external relay client stopped before it connected. Log:" >&2
      tail -n 40 "$EXTERNAL_CLIENT_LOG" >&2
      exit 1
    fi
    sleep 3; CLIENT_WAITED=$((CLIENT_WAITED + 3))
    if [ "$CLIENT_WAITED" -ge "$CLIENT_MAX_WAIT" ]; then
      echo "ERROR: no relay client within ${CLIENT_MAX_WAIT}s. Log:" >&2
      tail -n 40 "$EXTERNAL_CLIENT_LOG" >&2
      exit 1
    fi
  done
  EXTERNAL_CLIENT_ID="$(grep -m1 '^STAGING_CLIENT_ID=' "$EXTERNAL_CLIENT_LOG" | cut -d= -f2)"
  echo "TEST_CLIENT_ID_V${MAJOR}=${EXTERNAL_CLIENT_ID}" >> "$REPO_DIR/.env.test"
  echo "  Relay client: ${EXTERNAL_CLIENT_ID} (log: $EXTERNAL_CLIENT_LOG)"
fi

# --- Run the suite ---
# Force the world GM login here so the foundryvtt.com FOUNDRY_USERNAME/PASSWORD
# loaded from the env file can't leak into the test process. The test process
# does not get the license key either.
echo "[4/4] Running integration tests..."
pg_examples_snapshot "$REPO_DIR"
HARNESS_PHASE=jest
set +e
env -u FOUNDRY_LICENSE_KEY FOUNDRY_USERNAME=Gamemaster FOUNDRY_PASSWORD="$GM_PASSWORD" pnpm test
TEST_EXIT_CODE=$?
set -e
pg_examples_restore "$REPO_DIR"

exit $TEST_EXIT_CODE
