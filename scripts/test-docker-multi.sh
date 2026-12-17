#!/usr/bin/env bash
# Run the integration suite once against ALL Foundry majors at the same time,
# behind a single relay.
#
# Usage:
#   scripts/test-docker-multi.sh [versions...]     # default: 12 13 14
#
# Env:
#   ENV_FILE            — credentials file (default: .env.test.docker)
#   DB_BACKEND          — sqlite (default) | postgres. Postgres adds a database
#                         service, points the relay at it, checks the fresh and
#                         upgrade migration paths, and runs the Postgres-gated
#                         Go tests. See scripts/shared/postgres-backend.sh.
#   RELAY_HOST_PORT     — host port for the relay (default: 3010, or 3110 if taken)
#   TEST_VARIANT        — module loadout (default midi-on). See
#                         scripts/generate-foundry-configs.ts.
#   MODULE_PATH         — foundryvtt-rest-api checkout (default ../foundryvtt-rest-api)
#   SKIP_UNIT           — 1 to skip the unit tests this runs first
#   TEST_EXPECT_SECOND_CLIENT — true | false. See scripts/test-docker.sh. Default:
#                         true when this host has Chrome and each Foundry UI port
#                         answers it, else false. The run prints the mode it uses.
#   TEST_EXPECT_SYSTEMS — game systems that the run must have (default: the
#                         systems of the world configs). Empty turns the check off.
#   TEST_REQUIRE_MODULE_4: true (default) | false. See scripts/test-docker.sh.
#   KEEP_RUNNING        — leave the stack up afterwards; all three UIs stay reachable
#   FOUNDRY_LICENSE_KEY — see .env.test.docker.example. Strongly recommended:
#                         without it every boot logs in to foundryvtt.com, and
#                         three at once is what trips their rate limit.
#   FOUNDRY_DOWNLOAD_LOCK — a lock file that the run holds while the worlds
#                         start. See scripts/test-docker.sh.
#   RELAY_WAIT          — the longest wait for the relay, in seconds (default 300)
#   FOUNDRY_V<major>_BUILD — pin one exact Foundry build for that major, e.g.
#                         FOUNDRY_V14_BUILD=14.367. It selects the qsl-lite tag of
#                         that build. Unset keeps the bare major tag, which tracks
#                         the newest build of the major — so the build then depends
#                         on the day of the run. Each world prints the build it ran.
#
# Differs from test-all-versions.sh, which runs one major at a time. Prefer that
# one when isolating a failure to a single version; use this to exercise the
# suite's multi-version paths and to get all three UIs up together.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
COMPOSE_FILE="$REPO_DIR/docker-compose.multi.yml"

# Database backend dimension. Does nothing unless DB_BACKEND=postgres.
# shellcheck source=scripts/shared/postgres-backend.sh
. "$SCRIPT_DIR/shared/postgres-backend.sh"
# shellcheck source=scripts/shared/foundry-cache.sh
. "$SCRIPT_DIR/shared/foundry-cache.sh"
# shellcheck source=scripts/shared/second-client.sh
. "$SCRIPT_DIR/shared/second-client.sh"
# shellcheck source=scripts/shared/download-lock.sh
. "$SCRIPT_DIR/shared/download-lock.sh"

VERSIONS=("$@")
[ ${#VERSIONS[@]} -eq 0 ] && VERSIONS=(12 13 14)

ENV_FILE="${ENV_FILE:-$REPO_DIR/.env.test.docker}"
if [ -f "$ENV_FILE" ]; then
  echo "Loading env from $ENV_FILE"
  set -a; . "$ENV_FILE"; set +a
fi

DB_BACKEND="${DB_BACKEND:-sqlite}"
pg_backend_init || exit 1

: "${FOUNDRY_USERNAME:?Set FOUNDRY_USERNAME (foundryvtt.com account) in $ENV_FILE}"
: "${FOUNDRY_PASSWORD:?Set FOUNDRY_PASSWORD (foundryvtt.com account) in $ENV_FILE}"

if [ -z "${FOUNDRY_LICENSE_KEY:-}" ]; then
  echo "WARNING: FOUNDRY_LICENSE_KEY is not set. Every container will log in to" >&2
  echo "  foundryvtt.com on boot, and starting several at once is what trips their" >&2
  echo "  rate limit. See .env.test.docker.example." >&2
fi

MODULE_PATH="${MODULE_PATH:-$(realpath "$REPO_DIR/../foundryvtt-rest-api" 2>/dev/null || echo "")}"
if [ -z "$MODULE_PATH" ] || [ ! -d "$MODULE_PATH" ]; then
  echo "ERROR: Foundry REST API module not found at '$MODULE_PATH'" >&2
  exit 1
fi

# Optional exact-build pins. Compose reads FOUNDRY_V<major>_BUILD straight from
# the environment, so this only validates them and makes them visible.
for v in "${VERSIONS[@]}"; do
  var="FOUNDRY_V${v}_BUILD"
  build="${!var:-}"
  [ -z "$build" ] && continue
  case "$build" in
    "$v".*) ;;
    *) echo "ERROR: ${var}=${build} is not a build of major ${v}." >&2; exit 1 ;;
  esac
  export "${var}=${build}"
done

# The build reported by a live Foundry, from its /api/status payload.
build_of() { printf '%s' "$1" | sed -n 's/.*"version":"\([^"]*\)".*/\1/p'; }

port_in_use() { ss -ltn 2>/dev/null | awk '{print $4}' | grep -qE "[:.]$1\$"; }

if [ -z "${RELAY_HOST_PORT:-}" ]; then
  if port_in_use 3010; then
    RELAY_HOST_PORT=3110
    echo "NOTE: port 3010 is in use — using RELAY_HOST_PORT=3110"
  else
    RELAY_HOST_PORT=3010
  fi
fi

# Foundry UI ports are published so all three majors can be clicked through at
# once, which means they collide with anything else already on 300NN — other
# Foundry stacks on this host included. Walk to the next free port rather than
# failing the whole run on someone else's container.
for v in "${VERSIONS[@]}"; do
  var="FOUNDRY_HOST_PORT_V${v}"
  if [ -z "${!var:-}" ]; then
    candidate=$((30000 + v))
    while port_in_use "$candidate"; do candidate=$((candidate + 100)); done
    [ "$candidate" -ne $((30000 + v)) ] && echo "NOTE: port $((30000 + v)) is in use — publishing v${v} on ${candidate}"
    export "$var=$candidate"
  fi
done

# The image's runtime uid changes between builds, and the cache subdirs of an
# earlier run are then not writable. See scripts/shared/foundry-cache.sh.
HARNESS_CACHE_DIR="$REPO_DIR/test-results/foundry-cache"
FOUNDRY_CACHE_DIR="${FOUNDRY_CACHE_DIR:-$HARNESS_CACHE_DIR}"
mkdir -p "$FOUNDRY_CACHE_DIR" 2>/dev/null || true
chmod 0777 "$FOUNDRY_CACHE_DIR" 2>/dev/null || true
open_harness_cache "$FOUNDRY_CACHE_DIR" "$HARNESS_CACHE_DIR" busybox

# lib-wrapper still can't be installed from its manifest (see docker-compose.test.yml).
LIBWRAPPER_SOURCE_PATH="${LIBWRAPPER_SOURCE_PATH:-$REPO_DIR/test-results/dev-modules/lib-wrapper}"
if [ ! -f "$LIBWRAPPER_SOURCE_PATH/module.json" ]; then
  echo "Staging lib-wrapper dev-module (host unzip)..."
  LW_ZIP_URL="$(curl -fsSL "https://github.com/ruipin/fvtt-lib-wrapper/releases/latest/download/module.json" \
    | python3 -c 'import sys,json; print(json.load(sys.stdin)["download"])')"
  LW_TMP="$(mktemp -d)"
  if curl -fsSL "$LW_ZIP_URL" -o "$LW_TMP/lw.zip" && unzip -q -o "$LW_TMP/lw.zip" -d "$LW_TMP/lw" \
     && [ -f "$LW_TMP/lw/module.json" ]; then
    mkdir -p "$LIBWRAPPER_SOURCE_PATH"; cp -R "$LW_TMP/lw/." "$LIBWRAPPER_SOURCE_PATH/"
  else
    echo "ERROR: failed to stage lib-wrapper — midi-qol will not load." >&2
    rm -rf "$LW_TMP"; exit 1
  fi
  rm -rf "$LW_TMP"
fi

echo "=== Docker Integration Tests: Foundry ${VERSIONS[*]} together ==="
echo "  Relay:   http://localhost:${RELAY_HOST_PORT}"
if pg_backend_active; then
  echo "  DB:      postgres (host port ${POSTGRES_HOST_PORT})"
else
  echo "  DB:      sqlite"
fi
for v in "${VERSIONS[@]}"; do
  port_var="FOUNDRY_HOST_PORT_V${v}"
  build_var="FOUNDRY_V${v}_BUILD"
  if [ -n "${!build_var:-}" ]; then tag="${!build_var} (pinned)"; else tag="${v} (unpinned)"; fi
  echo "  Foundry v${v} UI: http://localhost:${!port_var:-300$v}   image tag: ${tag}"
done
echo ""

# Unit layers first: they need no containers, and a failure here would
# otherwise cost a full Foundry boot before surfacing. SKIP_UNIT=1 to bypass.
if [ "${SKIP_UNIT:-}" != "1" ]; then
  echo "[1/6] Go and sanitizer unit tests..."
  "$SCRIPT_DIR/run-unit-layers.sh" || exit 1
else
  echo "[1/6] Unit tests skipped (SKIP_UNIT=1)."
fi

echo "[2/6] Building Foundry REST API module..."
(cd "$MODULE_PATH" && CI=1 npm run build) || exit 1

export CREDENTIALS_ENCRYPTION_KEY="${CREDENTIALS_ENCRYPTION_KEY:-$(openssl rand -hex 32)}"
export ADMIN_JWT_SECRET="${ADMIN_JWT_SECRET:-$(openssl rand -base64 32)}"
export ADMIN_EMAIL="${ADMIN_EMAIL:-admin@test.local}"
export ADMIN_PASSWORD="${ADMIN_PASSWORD:-AdminTestPass1}"
export MODULE_SOURCE_PATH="$MODULE_PATH/dist"
export LIBWRAPPER_SOURCE_PATH FOUNDRY_CACHE_DIR RELAY_HOST_PORT

# Config variants are derived from each major's base config, not committed.
# TEST_VARIANT=midi-off runs the plain dnd5e path; see scripts/generate-foundry-configs.ts.
TEST_VARIANT="${TEST_VARIANT:-midi-on}"
export TEST_VARIANT
echo "  Variant: ${TEST_VARIANT}"
npx tsx "$REPO_DIR/scripts/generate-foundry-configs.ts" "${VERSIONS[@]}" || exit 1
WORLD_CONFIGS=()
for v in "${VERSIONS[@]}"; do
  cfg="$REPO_DIR/test/foundry-configs/generated/v${v}-${TEST_VARIANT}.json"
  if [ ! -f "$cfg" ]; then
    echo "ERROR: no config for v${v} variant '${TEST_VARIANT}' at $cfg" >&2
    exit 1
  fi
  export "FOUNDRY_CONFIG_V${v}=$(realpath "$cfg")"
  WORLD_CONFIGS+=("$(realpath "$cfg")")
done
# This stack starts each world, thus it knows the game systems. See
# test-docker.sh for what TEST_EXPECT_SYSTEMS does.
WORLD_SYSTEMS="$(python3 -c 'import json, sys
print(",".join(sorted({json.load(open(p)).get("world", {}).get("system", "") for p in sys.argv[1:]} - {""})))' "${WORLD_CONFIGS[@]}")" || exit 1

# --- .env.test: one entry per version, so forEachVersion covers all of them ---
echo "[3/6] Writing .env.test for ${#VERSIONS[@]} versions..."
{
  echo "TEST_BASE_URL=http://localhost:${RELAY_HOST_PORT}"
  echo "TEST_FOUNDRY_VERSIONS=$(IFS=,; echo "${VERSIONS[*]}")"
  echo "USE_EXISTING_SESSION=false"
  echo "FOUNDRY_USERNAME=Gamemaster"
  echo "FOUNDRY_PASSWORD=${GM_PASSWORD-}"
  echo "CAPTURE_BROWSER_CONSOLE=warn"
  echo "TEST_ADMIN_EMAIL=${ADMIN_EMAIL}"
  echo "TEST_ADMIN_PASSWORD=${ADMIN_PASSWORD}"
  # The suite needs the variant too: with midi deliberately off, the midi suites
  # must record a skip rather than fail on a missing precondition.
  echo "TEST_VARIANT=${TEST_VARIANT}"
  # The module comes from MODULE_PATH, thus it must have the 4.0 parameters.
  echo "TEST_REQUIRE_MODULE_4=${TEST_REQUIRE_MODULE_4:-true}"
  # Lets world-switch.test.ts stop the worlds. See test-docker.sh.
  if [ "${TEST_REQUIRE_MODULE_4:-true}" = "true" ]; then
    echo "TEST_FOUNDRY_ADMIN_KEY=${TEST_FOUNDRY_ADMIN_KEY-testpassword}"
  fi
  for v in "${VERSIONS[@]}"; do
    # The relay reaches each Foundry by its compose service name, not localhost.
    echo "FOUNDRY_V${v}_URL=http://foundry${v}:30000"
    echo "FOUNDRY_V${v}_WORLD=test-world"
    # The suite records the pin next to each captured cell.
    build_var="FOUNDRY_V${v}_BUILD"
    echo "FOUNDRY_V${v}_BUILD=${!build_var:-}"
  done
} > "$REPO_DIR/.env.test"

echo "[4/6] Starting stack (relay + ${#VERSIONS[@]} Foundry containers)..."
cd "$REPO_DIR"
SERVICES=(relay)
for v in "${VERSIONS[@]}"; do SERVICES+=("foundry${v}"); done

COMPOSE_ARGS=(-f "$COMPOSE_FILE")
PG_FILE="$(pg_compose_file)"
[ -n "$PG_FILE" ] && COMPOSE_ARGS+=(-f "$REPO_DIR/$PG_FILE")
pg_set_compose "${COMPOSE_ARGS[@]}"

# Held from here until each world is active or the wait gives up.
acquire_download_lock || exit 1
RELAY_MAX_WAIT="$(relay_wait_limit)" || exit 1

teardown() {
  release_download_lock
  pg_examples_restore "$REPO_DIR"
  if [ -n "${KEEP_RUNNING:-}" ]; then
    echo ""
    echo "KEEP_RUNNING set — stack left up."
    echo "  Relay:  http://localhost:${RELAY_HOST_PORT}"
    for v in "${VERSIONS[@]}"; do
      port_var="FOUNDRY_HOST_PORT_V${v}"
      echo "  v${v} UI: http://localhost:${!port_var:-300$v}  (admin key: testpassword)"
    done
    echo "  Stop with: docker compose ${COMPOSE_ARGS[*]} down -v"
  else
    echo "Tearing down..."
    docker compose "${COMPOSE_ARGS[@]}" down -v
  fi
}
trap teardown EXIT
trap 'exit 130' INT TERM

docker compose "${COMPOSE_ARGS[@]}" up -d --build "${SERVICES[@]}" || exit 1

pg_wait_ready || exit 1
echo "  Waiting for relay..."
RELAY_WAITED=0
until curl -fsS "http://localhost:${RELAY_HOST_PORT}/api/health" >/dev/null 2>&1; do
  sleep 2; RELAY_WAITED=$((RELAY_WAITED + 2))
  if [ "$RELAY_WAITED" -ge "$RELAY_MAX_WAIT" ]; then
    echo "ERROR: the relay was not healthy within ${RELAY_MAX_WAIT}s. Recent logs:" >&2
    docker compose "${COMPOSE_ARGS[@]}" logs --tail=60 relay >&2
    exit 1
  fi
done
echo "  Relay healthy."

# --- Postgres migration checks (run while the worlds boot) ---
pg_check_fresh || exit 1
pg_upgrade_scenario || exit 1
pg_run_go_tests "$REPO_DIR" || exit 1

# --- Wait for every world. A cold cache downloads Foundry per major. ---
echo "[5/6] Waiting for ${#VERSIONS[@]} Foundry worlds..."
WAITED=0; MAX_WAIT=900
remaining=("${VERSIONS[@]}")
while [ ${#remaining[@]} -gt 0 ]; do
  still=()
  for v in "${remaining[@]}"; do
    status="$(docker compose "${COMPOSE_ARGS[@]}" exec -T relay \
      curl -fsS "http://foundry${v}:30000/api/status" 2>/dev/null || true)"
    if printf '%s' "$status" | grep -q '"active":true'; then
      # Name the build, not just the major: unpinned, the major tag moves.
      build="$(build_of "$status")"
      build_var="FOUNDRY_V${v}_BUILD"
      echo "  v${v} world active — Foundry ${build:-unknown}${!build_var:+ (pinned)}."
      if [ -n "${!build_var:-}" ] && [ -n "$build" ] && [ "$build" != "${!build_var}" ]; then
        echo "  WARNING: ${build_var}=${!build_var}, but v${v} runs ${build}." >&2
      fi
    else
      still+=("$v")
    fi
  done
  remaining=("${still[@]}")
  [ ${#remaining[@]} -eq 0 ] && break
  sleep 5; WAITED=$((WAITED + 5))
  if [ $((WAITED % 30)) -eq 0 ]; then echo "  ...still waiting on v${remaining[*]} (${WAITED}s)"; fi
  if [ "$WAITED" -ge "$MAX_WAIT" ]; then
    echo "ERROR: worlds not active within ${MAX_WAIT}s: v${remaining[*]}. Recent logs:" >&2
    for v in "${remaining[@]}"; do
      # Foundry logs a client session for every /api/status poll, and between the
      # healthcheck and the loop above that is one every few seconds — enough to
      # push the setup output out of a short tail and leave the dump saying
      # nothing about why the world never came up. Drop that line and take more.
      docker compose "${COMPOSE_ARGS[@]}" logs --tail=400 "foundry${v}" 2>&1 \
        | grep -v 'Created client session' | tail -60 >&2
    done
    exit 1
  fi
done

release_download_lock

# --- Tell the suite where each Foundry is ---
# Each world has the same name, thus the Docker search of
# tests/helpers/foundryBrowser.ts finds one server for each version and refuses
# to guess. The two-client suites then record a skip. Name the published UI
# port of each version instead.
FOUNDRY_TEST_URLS=()
for v in "${VERSIONS[@]}"; do
  port_var="FOUNDRY_HOST_PORT_V${v}"
  FOUNDRY_TEST_URLS+=("http://localhost:${!port_var}")
  echo "FOUNDRY_PUBLIC_URL_V${v}=http://localhost:${!port_var}" >> "$REPO_DIR/.env.test"
done
write_second_client_mode "$REPO_DIR/.env.test" "${FOUNDRY_TEST_URLS[@]}"

# The suite runs on the host against the published relay port; the relay reaches
# each Foundry over the compose network. The GM login is forced here so the
# foundryvtt.com credentials loaded from the env file can't leak into the test
# process (same reason as test-docker.sh). The test process does not get the
# license key either.
echo "[6/6] Running the suite against all versions at once..."
pg_examples_snapshot "$REPO_DIR"
set +e
env -u FOUNDRY_LICENSE_KEY FOUNDRY_USERNAME=Gamemaster FOUNDRY_PASSWORD="${GM_PASSWORD-}" pnpm test
rc=$?
set -e
pg_examples_restore "$REPO_DIR"

echo ""
echo "=== Multi-version run finished (exit $rc) ==="
exit "$rc"
