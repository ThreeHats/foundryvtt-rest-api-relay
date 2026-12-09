#!/usr/bin/env bash
# Run the Docker integration suite across multiple Foundry major versions
# sequentially (scripts/test-docker.sh per version), with a per-version summary
# and a final results table.
#
# Usage:
#   scripts/test-all-versions.sh [versions...]     # default: 12 13 14
#
# Env:
#   RELAY_HOST_PORT — host port for the relay (default: 3010, or 3110 when 3010
#                     is already in use by a dev server)
#   ENV_FILE        — credentials file passed through to test-docker.sh
#   DB_BACKEND      — sqlite (default) | postgres, passed through to
#                     test-docker.sh. Postgres runs the same migration checks
#                     and gated Go tests for every version in the list.
#   FOUNDRY_V<major>_BUILD — pin one exact Foundry build for that major, e.g.
#                     FOUNDRY_V14_BUILD=14.367. Unset keeps the bare major tag.
#                     See scripts/test-docker.sh.
#   NO_PULL         — 1 to use the images already on this machine and never pull
#
# A version whose quicksilvervtt-lite image cannot be obtained (not local and
# not pullable) is SKIPPED with a warning rather than failing the run. Test
# failures on an obtainable version DO fail the run.
#
# Between versions the stack is torn down with `down -v`: the Foundry data
# volume caches a license signature for the previously-run version, and
# reusing it across majors makes the next Foundry boot fail.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
COMPOSE_FILE="$REPO_DIR/docker-compose.test.yml"
IMAGE_REPO="threehats/quicksilvervtt-lite"

VERSIONS=("$@")
[ ${#VERSIONS[@]} -eq 0 ] && VERSIONS=(12 13 14)

# Pick a relay host port: honor an explicit RELAY_HOST_PORT; otherwise use 3010
# unless something (e.g. a dev relay) already listens there, then fall back to 3110.
if [ -z "${RELAY_HOST_PORT:-}" ]; then
  if ss -ltn 2>/dev/null | awk '{print $4}' | grep -q ':3010$'; then
    RELAY_HOST_PORT=3110
    echo "NOTE: port 3010 is in use — using RELAY_HOST_PORT=3110"
  else
    RELAY_HOST_PORT=3010
  fi
fi
export RELAY_HOST_PORT

LOG_DIR="$REPO_DIR/test-results/all-versions"
mkdir -p "$LOG_DIR"

declare -A RESULT SUITES TESTS DURATION

# Tear down any stack (and its volumes) left by a previous/killed run so a
# stale license-signature volume never poisons the next version's boot. The
# Postgres overlay joins the arguments on a Postgres run, so `down -v` also
# removes the database volume.
CLEANUP_ARGS=(-f "$COMPOSE_FILE")
[ "${DB_BACKEND:-sqlite}" = "postgres" ] && CLEANUP_ARGS+=(-f "$REPO_DIR/docker-compose.postgres-test.yml")
cleanup_stack() {
  local major="$1"
  FOUNDRY_MAJOR="$major" \
  FOUNDRY_TEST_CONFIG_FILE="$REPO_DIR/test/foundry-configs/v${major}.json" \
  MODULE_SOURCE_PATH="${MODULE_SOURCE_PATH:-$REPO_DIR/../foundryvtt-rest-api/dist}" \
    docker compose "${CLEANUP_ARGS[@]}" down -v --remove-orphans >/dev/null 2>&1 || true
}

# The qsl-lite tag for a major: the exact build when FOUNDRY_V<major>_BUILD is
# exported here, else the bare major. A pin that lives in ENV_FILE reaches
# test-docker.sh instead, which does the real pull.
image_tag_for() { local var="FOUNDRY_V${1}_BUILD"; echo "${!var:-$1}"; }

# A major tag moves with both the Foundry build and the qsl-lite release, so a
# stale local image silently pins boot behaviour. Refresh first, fall back local.
# NO_PULL=1 stays on what's already here.
image_obtainable() {
  local tag="$IMAGE_REPO:$(image_tag_for "$1")"
  if [ -z "${NO_PULL:-}" ] && docker pull "$tag" >/dev/null 2>&1; then
    return 0
  fi
  docker image inspect "$tag" >/dev/null 2>&1
}

overall_rc=0

for v in "${VERSIONS[@]}"; do
  echo ""
  echo "==================================================================="
  echo "=== Foundry v${v}"
  echo "==================================================================="
  LOG_FILE="$LOG_DIR/v${v}.log"

  if ! image_obtainable "$v"; then
    echo "WARNING: Foundry v${v} is not obtainable ($IMAGE_REPO:$(image_tag_for "$v") neither local nor pullable) — SKIPPING."
    RESULT[$v]="SKIPPED (image unavailable)"
    SUITES[$v]="-"; TESTS[$v]="-"; DURATION[$v]="-"
    continue
  fi

  cleanup_stack "$v"

  start=$(date +%s)
  "$SCRIPT_DIR/test-docker.sh" "$v" 2>&1 | tee "$LOG_FILE"
  rc=${PIPESTATUS[0]}
  end=$(date +%s)
  DURATION[$v]="$(( (end - start) / 60 ))m$(( (end - start) % 60 ))s"

  # Pull the Jest summary lines out of the log (strip ANSI color first).
  clean_log="$(sed -e 's/\x1b\[[0-9;]*m//g' "$LOG_FILE")"
  # Prefer Jest's own summary: the runner's box omits the skipped count, so
  # reading that first would drop skips from the table. Fall back to the box
  # (indented) only when Jest's line is absent, rather than reporting nothing.
  summary_of() {
    printf '%s\n' "$clean_log" | grep -E "^$1:" | tail -1 | sed -E "s/^$1:[[:space:]]*//"
  }
  boxed_summary_of() {
    printf '%s\n' "$clean_log" | grep -E "^[[:space:]]+$1:" | tail -1 | sed -E "s/^[[:space:]]*$1:[[:space:]]*//"
  }
  SUITES[$v]="$(summary_of 'Test Suites')"; [ -z "${SUITES[$v]}" ] && SUITES[$v]="$(boxed_summary_of 'Test Suites')"
  TESTS[$v]="$(summary_of 'Tests')";        [ -z "${TESTS[$v]}" ]  && TESTS[$v]="$(boxed_summary_of 'Tests')"
  [ -z "${SUITES[$v]}" ] && SUITES[$v]="(no jest summary)"
  [ -z "${TESTS[$v]}" ] && TESTS[$v]="(no jest summary)"

  if [ "$rc" -eq 0 ]; then
    RESULT[$v]="PASS"
  else
    RESULT[$v]="FAIL (exit $rc)"
    overall_rc=1
  fi

  echo ""
  echo "--- v${v} summary: ${RESULT[$v]} | Suites: ${SUITES[$v]} | Tests: ${TESTS[$v]} | ${DURATION[$v]} (log: $LOG_FILE)"
done

echo ""
echo "==================================================================="
echo "=== Final results"
echo "==================================================================="
printf '%-9s %-24s %-42s %-38s %s\n' "Version" "Result" "Test Suites" "Tests" "Duration"
for v in "${VERSIONS[@]}"; do
  printf 'v%-8s %-24s %-42s %-38s %s\n' "$v" "${RESULT[$v]}" "${SUITES[$v]}" "${TESTS[$v]}" "${DURATION[$v]}"
done

exit "$overall_rc"
