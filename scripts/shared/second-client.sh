#!/usr/bin/env bash
# Shared by test-docker.sh and test-docker-multi.sh: decides if the two-client
# suites must run, and writes the answer to .env.test.
#
# The two-client suites start a browser in the test process and join the world
# with it. TEST_EXPECT_SECOND_CLIENT=true makes them fail when the browser or
# the route to Foundry is absent. That is correct only on a host that has both.
# On a host with no Chrome, or with no route to the container address, the
# suites record a skip that the allowlist permits.

# The places where tests/helpers/foundryBrowser.ts looks for Chrome, after
# CHROME_PATH. Keep the two lists the same: tests/unit/secondClient.test.ts
# compares them.
SECOND_CLIENT_CHROME_PATHS=(
  /usr/bin/google-chrome
  /usr/bin/google-chrome-stable
  /usr/bin/chromium
  /usr/bin/chromium-browser
  /snap/bin/chromium
)

# find_test_chrome
#
# Prints the Chrome or Chromium binary that the test process will find. Fails
# with no output when there is none.
find_test_chrome() {
  local candidate
  for candidate in "${CHROME_PATH:-}" "${SECOND_CLIENT_CHROME_PATHS[@]}"; do
    if [ -n "$candidate" ] && [ -e "$candidate" ]; then
      printf '%s\n' "$candidate"
      return 0
    fi
  done
  # The download cache of Puppeteer.
  for candidate in "${HOME:-}"/.cache/puppeteer/chrome/*/chrome-linux64/chrome; do
    if [ -e "$candidate" ]; then
      printf '%s\n' "$candidate"
      return 0
    fi
  done
  return 1
}

# foundry_answers <url>
#
# True when the Foundry server at the URL answers this host. The test helper
# makes the same request with the same time limit.
foundry_answers() {
  curl -fsS -m 4 -o /dev/null "${1%/}/api/status" 2>/dev/null
}

# write_second_client_mode <.env.test file> [<foundry url>...]
#
# Writes TEST_EXPECT_SECOND_CLIENT to the file and prints one line that says
# which mode the run uses. The order of the sources:
#   1. A line that is in the file already (from ENV_TEST_EXTRA). It stays.
#   2. The shell variable TEST_EXPECT_SECOND_CLIENT, with true or false.
#   3. true when this host has Chrome and each URL answers, else false.
write_second_client_mode() {
  local env_file="$1" value why url chrome
  shift
  if grep -q '^TEST_EXPECT_SECOND_CLIENT=' "$env_file" 2>/dev/null; then
    value="$(sed -n 's/^TEST_EXPECT_SECOND_CLIENT=//p' "$env_file" | tail -n 1)"
    why="TEST_EXPECT_SECOND_CLIENT=${value} in ENV_TEST_EXTRA"
  elif [ -n "${TEST_EXPECT_SECOND_CLIENT:-}" ]; then
    value="$TEST_EXPECT_SECOND_CLIENT"
    why="TEST_EXPECT_SECOND_CLIENT=${value} in the shell or the env file"
    echo "TEST_EXPECT_SECOND_CLIENT=${value}" >> "$env_file"
  else
    value=true
    if ! chrome="$(find_test_chrome)"; then
      value=false
      why="no Chrome or Chromium binary on this host"
    elif [ "$#" -eq 0 ]; then
      value=false
      why="no Foundry address for the test process"
    else
      why="Chrome at ${chrome}, Foundry answers at $*"
      for url; do
        if ! foundry_answers "$url"; then
          value=false
          why="${url} does not answer this host"
          break
        fi
      done
    fi
    echo "TEST_EXPECT_SECOND_CLIENT=${value}" >> "$env_file"
  fi
  if [ "$value" = "true" ]; then
    echo "  Two-client suites: must run (${why})."
  else
    echo "  Two-client suites: can record a skip (${why})."
  fi
}
