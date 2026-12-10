#!/usr/bin/env bash
# Shared by test-docker.sh and test-docker-multi.sh: the Foundry download lock.
#
# FOUNDRY_DOWNLOAD_LOCK names a lock file. A run holds it from before
# `compose up` until each world is active or the wait gives up. The lock is on
# the open file, thus an exit of the script also releases it. Unset: no lock.
# FOUNDRY_DOWNLOAD_LOCK_WAIT is the longest wait in seconds (default 3600).

DOWNLOAD_LOCK_FD=""

acquire_download_lock() {
  [ -n "${FOUNDRY_DOWNLOAD_LOCK:-}" ] || return 0
  local wait="${FOUNDRY_DOWNLOAD_LOCK_WAIT:-3600}"
  if ! command -v flock >/dev/null 2>&1; then
    echo "ERROR: FOUNDRY_DOWNLOAD_LOCK needs the flock command." >&2
    return 1
  fi
  case "$wait" in
    ''|*[!0-9]*) echo "ERROR: FOUNDRY_DOWNLOAD_LOCK_WAIT must be a number of seconds." >&2; return 1 ;;
  esac
  [ -e "$FOUNDRY_DOWNLOAD_LOCK" ] || : >> "$FOUNDRY_DOWNLOAD_LOCK" || return 1
  exec {DOWNLOAD_LOCK_FD}< "$FOUNDRY_DOWNLOAD_LOCK" || return 1
  flock -n "$DOWNLOAD_LOCK_FD" && return 0
  echo "  Waiting for the Foundry download lock ($FOUNDRY_DOWNLOAD_LOCK)..."
  if ! flock -w "$wait" "$DOWNLOAD_LOCK_FD"; then
    echo "ERROR: no Foundry download lock within ${wait}s." >&2
    return 1
  fi
}

release_download_lock() {
  [ -n "$DOWNLOAD_LOCK_FD" ] || return 0
  flock -u "$DOWNLOAD_LOCK_FD" || true
  exec {DOWNLOAD_LOCK_FD}<&-
  DOWNLOAD_LOCK_FD=""
}

# Prints the longest wait for the local relay in seconds (RELAY_WAIT, default
# 300). A relay that never gets healthy must not hold the lock for ever.
relay_wait_limit() {
  case "${RELAY_WAIT:-300}" in
    ''|*[!0-9]*) echo "ERROR: RELAY_WAIT must be a number of seconds." >&2; return 1 ;;
  esac
  echo "${RELAY_WAIT:-300}"
}
