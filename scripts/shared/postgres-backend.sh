#!/usr/bin/env bash
# Postgres backend for the Docker test harness.
#
# scripts/test-docker.sh and scripts/test-docker-multi.sh source this file. It
# does nothing when DB_BACKEND is sqlite, which is the default. When
# DB_BACKEND=postgres it:
#
#   1. adds docker-compose.postgres-test.yml to the compose arguments, which
#      starts a postgres service (version 16, or POSTGRES_IMAGE_TAG) and
#      points the relay at it;
#   2. waits for a real readiness signal (a query on the target database from
#      inside the container, and an accepted TCP connection on the published
#      port);
#   3. confirms from the relay log that the relay chose Postgres, not SQLite;
#   4. checks the fresh-schema path: db.Migrate() ran on an empty database and
#      created the columns this release adds;
#   5. runs the UPGRADE scenario. It takes the database back to the 3.4.1 shape
#      (the last published release), restarts the relay, and checks that the
#      migrations add the new columns, create the Webhooks table, fill in the
#      key prefix, and remove the plaintext key;
#   6. runs `go test ./...` with TEST_DATABASE_URL set to a SECOND database on
#      the same server, so the Postgres-gated Go tests run. It stops the run if
#      one of them reports a skip.
#
# The stack teardown in the calling script uses `down -v`, which also removes
# the Postgres volume. State therefore cannot leak from one run into the next.
#
# Environment:
#   DB_BACKEND               sqlite (default) | postgres
#   POSTGRES_IMAGE_TAG       tag of the postgres image (default 16). Set 17 to
#                            run the same checks on PostgreSQL 17.
#   POSTGRES_HOST_PORT       host port for the test server (default 55432; the
#                            script goes up to the next free port if it is busy)
#   POSTGRES_TEST_USER       database user (default relay)
#   POSTGRES_TEST_PASSWORD   database password (default: a new random value per
#                            run). The port is published on 127.0.0.1 only, and
#                            the user is the initdb superuser. A password only
#                            takes effect on the first start of a data volume:
#                            after a KEEP_RUNNING stack, tear the stack down
#                            with `down -v` before the next run, or set this
#                            variable to the password of that stack.
#   POSTGRES_TEST_DB         database name for the relay (default relay_test)
#   POSTGRES_GOTEST_DB       database name for the Go tests (default
#                            relay_gotest). It must NOT be the relay database:
#                            the tests in internal/model drop and rebuild
#                            "Users" on the database that TEST_DATABASE_URL
#                            names.
#   POSTGRES_SCENARIO        fresh | upgrade | both (default both)
#   POSTGRES_DEV_STATE       1 (default) also seeds the scope names that this
#                            release renamed. No published release wrote them,
#                            so they stand for our own development and staging
#                            databases. 0 leaves them out.
#   POSTGRES_SKIP_GO_TESTS   1 to skip the gated Go tests
#   EXAMPLES_READONLY        1 (default on Postgres) keeps docs/examples as it
#                            is, so the SQLite runs stay the source of the
#                            committed captures. Set 0 to let a Postgres run
#                            write them.

# --- Constants for the upgrade scenario ---------------------------------------

# The scenario models a database from 3.4.1, the last published release. Tag
# 3.4.1 has no keyPrefix column, no encryptedApiKey columns, and no Webhooks
# table, and it writes the plaintext key into ApiKeys.key next to its hash.
# A key from a 3.4.1 relay. The column is VARCHAR(64), so the value is padded
# to exactly 64 characters.
PG_LEGACY_KEY="$(printf 'preupgradelegacykey%045d' 0)"
PG_LEGACY_NAME="preupgrade-legacy"
# Scopes that 3.4.1 accepted. They must survive the upgrade unchanged.
PG_LEGACY_SCOPES="entity:read,roll:execute"
PG_LEGACY_TOKEN_HASH="preupgrade-token-hash"
PG_LEGACY_TOKEN_SCOPES="roll:execute"
PG_LEGACY_REQUEST_CODE="preupgrade-request-code"
PG_LEGACY_REQUEST_SCOPES="entity:read"

# The scope-rename rows below model a database from an unreleased main build,
# not from a published release: 3.4.1 never had these scope names. Only our own
# development and staging databases can hold them, which is the reason
# migrateRenamedScopes exists. Set POSTGRES_DEV_STATE=0 to leave them out.
PG_DEV_NAME="preupgrade-devscopes"
PG_DEV_KEY="$(printf 'devscopeslegacykey%046d' 0)"
PG_DEV_SCOPES="entity:read,player:prompt,display:control,automation:manage"
PG_DEV_SCOPES_AFTER="entity:read,player:interact"
PG_DEV_TOKEN_HASH="preupgrade-devscopes-token-hash"
PG_DEV_TOKEN_SCOPES="display:control,roll:execute"
PG_DEV_TOKEN_SCOPES_AFTER="player:interact,roll:execute"

# --- State --------------------------------------------------------------------

PG_COMPOSE=()            # compose arguments, set by pg_set_compose
PG_EXAMPLES_SNAPSHOT=""  # temp copy of docs/examples, set by pg_examples_snapshot

pg_backend_active() { [ "${DB_BACKEND:-sqlite}" = "postgres" ]; }

# pg_random_password prints 32 hex characters. openssl is the first choice;
# /dev/urandom covers a host without it.
pg_random_password() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex 16
    return 0
  fi
  od -An -tx1 -N16 /dev/urandom | tr -d ' \n'
}

pg_port_in_use() { ss -ltn 2>/dev/null | awk '{print $4}' | grep -qE "[:.]$1\$"; }

# pg_backend_init validates DB_BACKEND, picks a free host port, and exports the
# variables that the compose overlay and the Go tests read.
pg_backend_init() {
  case "${DB_BACKEND:-sqlite}" in
    sqlite) return 0 ;;
    postgres) ;;
    *) echo "ERROR: DB_BACKEND must be sqlite or postgres (got '${DB_BACKEND}')" >&2; return 1 ;;
  esac

  # The tag goes into an image name, thus only the characters of a tag pass.
  PG_IMAGE_TAG="${POSTGRES_IMAGE_TAG:-16}"
  if ! [[ "$PG_IMAGE_TAG" =~ ^[A-Za-z0-9_][A-Za-z0-9_.-]*$ ]]; then
    echo "ERROR: POSTGRES_IMAGE_TAG must be a tag of the postgres image, for example 16 or 17 (got '${PG_IMAGE_TAG}')" >&2
    return 1
  fi
  export POSTGRES_IMAGE_TAG="$PG_IMAGE_TAG"
  echo "Postgres image: postgres:${PG_IMAGE_TAG}"

  PG_USER="${POSTGRES_TEST_USER:-relay}"
  # A new password per run. The database is the initdb superuser, so a fixed
  # default would be a known credential for the life of the container.
  PG_PASSWORD="${POSTGRES_TEST_PASSWORD:-$(pg_random_password)}"
  PG_DB="${POSTGRES_TEST_DB:-relay_test}"

  local port="${POSTGRES_HOST_PORT:-55432}"
  local limit=$((port + 20))
  while pg_port_in_use "$port" && [ "$port" -lt "$limit" ]; do
    port=$((port + 1))
  done
  if [ "$port" != "${POSTGRES_HOST_PORT:-55432}" ]; then
    echo "NOTE: port ${POSTGRES_HOST_PORT:-55432} is in use — the test Postgres uses ${port}"
  fi
  POSTGRES_HOST_PORT="$port"

  export POSTGRES_HOST_PORT
  export POSTGRES_TEST_USER="$PG_USER"
  export POSTGRES_TEST_PASSWORD="$PG_PASSWORD"
  export POSTGRES_TEST_DB="$PG_DB"
  # The Go tests run on the host. They get their OWN database on this server.
  # Two of them (internal/model) drop and rebuild "Users" on the database that
  # TEST_DATABASE_URL names, which would destroy the relay schema. The rest
  # create scratch databases on the same server, which is safe either way.
  PG_GOTEST_DB="${POSTGRES_GOTEST_DB:-relay_gotest}"
  export POSTGRES_GOTEST_DB="$PG_GOTEST_DB"
  export TEST_DATABASE_URL="postgres://${PG_USER}:${PG_PASSWORD}@localhost:${POSTGRES_HOST_PORT}/${PG_GOTEST_DB}?sslmode=disable"
  # A Postgres run must not rewrite the committed captures. The SQLite runs own
  # them, and equivalent content would only make the files churn.
  export EXAMPLES_READONLY="${EXAMPLES_READONLY:-1}"
}

# pg_compose_file prints the overlay path, for the caller to add to its compose
# arguments. It prints nothing on the SQLite path.
pg_compose_file() {
  pg_backend_active || return 0
  echo "docker-compose.postgres-test.yml"
}

# pg_set_compose stores the caller's compose arguments for the helpers below.
pg_set_compose() { PG_COMPOSE=("$@"); }

pg_dc() { docker compose "${PG_COMPOSE[@]}" "$@"; }

# pg_query runs one SQL statement and prints the result without decoration.
pg_query() {
  pg_dc exec -T db psql -v ON_ERROR_STOP=1 -U "$PG_USER" -d "$PG_DB" -tAc "$1"
}

# pg_expect compares a query result with an expected value.
pg_expect() {
  local label="$1" sql="$2" want="$3" got
  got="$(pg_query "$sql" | tr -d '\r')"
  if [ "$got" = "$want" ]; then
    echo "    ok   ${label}"
  else
    echo "    FAIL ${label}: got '${got}', want '${want}'" >&2
    return 1
  fi
}

# --- Readiness ----------------------------------------------------------------

pg_wait_ready() {
  pg_backend_active || return 0
  echo "  Waiting for Postgres..."
  local waited=0 max=180
  # The container probe: the server answers a query on the target database.
  # This is what tells initdb's temporary server apart from the real one.
  until pg_query 'SELECT 1' 2>/dev/null | grep -q '^1$'; do
    sleep 2; waited=$((waited + 2))
    if [ "$waited" -ge "$max" ]; then
      echo "ERROR: Postgres did not become ready within ${max}s. Recent logs:" >&2
      pg_dc logs --tail=40 db >&2
      return 1
    fi
  done
  # The host probe: the published port accepts a connection, which is what the
  # Go tests need.
  waited=0
  until timeout 2 bash -c "cat < /dev/null > /dev/tcp/127.0.0.1/${POSTGRES_HOST_PORT}" 2>/dev/null; do
    sleep 2; waited=$((waited + 2))
    if [ "$waited" -ge 60 ]; then
      echo "ERROR: the published Postgres port ${POSTGRES_HOST_PORT} does not accept connections." >&2
      return 1
    fi
  done
  echo "  Postgres ready on host port ${POSTGRES_HOST_PORT} (server: $(pg_query 'SHOW server_version' | tr -d '\r'))."
}

# --- Fresh-schema check -------------------------------------------------------

# pg_check_fresh confirms two things: the relay chose Postgres, and Migrate()
# built the current schema on the empty database.
pg_check_fresh() {
  pg_backend_active || return 0
  echo "  Checking the fresh-migration path..."

  local line
  line="$(pg_dc logs relay 2>/dev/null | grep -m1 'PostgreSQL database connected' || true)"
  if [ -z "$line" ]; then
    echo "ERROR: the relay log has no 'PostgreSQL database connected' line." >&2
    pg_dc logs --tail=40 relay >&2
    return 1
  fi
  echo "    relay log: $(echo "$line" | tr -s ' ' | tail -c 120)"
  if pg_dc logs relay 2>/dev/null | grep -q 'SQLite database connected'; then
    echo "ERROR: the relay opened SQLite as well. The overlay did not take effect." >&2
    return 1
  fi

  # Columns this release adds. A missing one means the Postgres migration list
  # and the SQLite one have drifted apart.
  local col
  for col in "ApiKeys.keyPrefix" \
             "KeyRequests.encryptedApiKey" "KeyRequests.encryptedApiKeyIv" "KeyRequests.encryptedApiKeyTag" \
             "Webhooks.scopedClientIds" "Webhooks.secretIv" "Webhooks.secretTag"; do
    pg_expect "column ${col} exists" \
      "SELECT count(*) FROM information_schema.columns WHERE table_name = '${col%%.*}' AND column_name = '${col##*.}'" \
      "1" || return 1
  done
}

# --- Upgrade scenario ---------------------------------------------------------

# pg_upgrade_scenario reshapes the database into a 3.4.1 deployment and restarts
# the relay, so the migrations run their create, backfill and rewrite paths in
# place of the fresh-schema path.
#
# 3.4.1 is the last published release, so its schema is the only pre-upgrade
# state a real self-hosted relay can have. Tag 3.4.1 shows what that means:
# ApiKeys has no keyPrefix and holds the plaintext key next to its hash,
# KeyRequests has no encryptedApiKey columns, and there is no Webhooks table.
#
# The second part seeds the scope names that this release renamed. No published
# release had them, so only an unreleased main build can have written them —
# our own development and staging databases. POSTGRES_DEV_STATE=0 leaves that
# part out.
pg_upgrade_scenario() {
  pg_backend_active || return 0
  case "${POSTGRES_SCENARIO:-both}" in
    fresh) echo "  Upgrade scenario skipped (POSTGRES_SCENARIO=fresh)."; return 0 ;;
    upgrade|both) ;;
    *) echo "ERROR: POSTGRES_SCENARIO must be fresh, upgrade or both" >&2; return 1 ;;
  esac
  echo "  Seeding a 3.4.1 database..."

  local hash prefix devhash
  hash="$(printf '%s' "$PG_LEGACY_KEY" | sha256sum | cut -d' ' -f1)"
  prefix="${PG_LEGACY_KEY:0:8}"
  devhash="$(printf '%s' "$PG_DEV_KEY" | sha256sum | cut -d' ' -f1)"

  # Step 1: take the schema back to 3.4.1 and write rows the way 3.4.1 wrote
  # them. The Webhooks table goes away completely, because 3.4.1 has none.
  pg_dc exec -T db psql -v ON_ERROR_STOP=1 -U "$PG_USER" -d "$PG_DB" \
    -v key="$PG_LEGACY_KEY" -v hash="$hash" -v name="$PG_LEGACY_NAME" -v scopes="$PG_LEGACY_SCOPES" \
    -v tokenhash="$PG_LEGACY_TOKEN_HASH" -v tokenscopes="$PG_LEGACY_TOKEN_SCOPES" \
    -v reqcode="$PG_LEGACY_REQUEST_CODE" -v reqscopes="$PG_LEGACY_REQUEST_SCOPES" -q <<'SQL' >/dev/null
BEGIN;
ALTER TABLE "ApiKeys"     DROP COLUMN IF EXISTS "keyPrefix";
ALTER TABLE "KeyRequests" DROP COLUMN IF EXISTS "encryptedApiKey";
ALTER TABLE "KeyRequests" DROP COLUMN IF EXISTS "encryptedApiKeyIv";
ALTER TABLE "KeyRequests" DROP COLUMN IF EXISTS "encryptedApiKeyTag";
DROP TABLE IF EXISTS "Webhooks";

INSERT INTO "ApiKeys" ("userId", key, "keyHash", name, scopes, "requestsThisMonth", enabled)
VALUES ((SELECT min(id) FROM "Users"), :'key', :'hash', :'name', :'scopes', 0, TRUE);

INSERT INTO "ConnectionTokens" ("userId", "tokenHash", name, "remoteScopes")
VALUES ((SELECT min(id) FROM "Users"), :'tokenhash', 'preupgrade-token', :'tokenscopes');

INSERT INTO "KeyRequests" (code, "appName", "requestedScopes", "expiresAt")
VALUES (:'reqcode', 'preupgrade-app', :'reqscopes', NOW() + INTERVAL '1 day');
COMMIT;
SQL

  # Step 2: the development-state rows. See the comment above the function.
  if [ "${POSTGRES_DEV_STATE:-1}" = "1" ]; then
    echo "  Adding rows with the renamed scopes (unreleased-main state)..."
    pg_dc exec -T db psql -v ON_ERROR_STOP=1 -U "$PG_USER" -d "$PG_DB" \
      -v key="$PG_DEV_KEY" -v hash="$devhash" -v name="$PG_DEV_NAME" -v scopes="$PG_DEV_SCOPES" \
      -v tokenhash="$PG_DEV_TOKEN_HASH" -v tokenscopes="$PG_DEV_TOKEN_SCOPES" -q <<'SQL' >/dev/null
BEGIN;
INSERT INTO "ApiKeys" ("userId", key, "keyHash", name, scopes, "requestsThisMonth", enabled)
VALUES ((SELECT min(id) FROM "Users"), :'key', :'hash', :'name', :'scopes', 0, TRUE);

INSERT INTO "ConnectionTokens" ("userId", "tokenHash", name, "remoteScopes")
VALUES ((SELECT min(id) FROM "Users"), :'tokenhash', 'preupgrade-devscopes-token', :'tokenscopes');
COMMIT;
SQL
  fi

  echo "  Restarting the relay against the 3.4.1 database..."
  pg_dc restart relay >/dev/null
  local waited=0
  # Probe inside the container. A probe on the published host port could answer
  # from a different stack that holds that port.
  until pg_dc exec -T relay curl -fsS http://localhost:3010/api/health >/dev/null 2>&1; do
    sleep 2; waited=$((waited + 2))
    if [ "$waited" -ge 120 ]; then
      echo "ERROR: the relay did not come back after the upgrade seed. Recent logs:" >&2
      pg_dc logs --tail=60 relay >&2
      return 1
    fi
  done

  echo "  Checking the upgrade path..."
  local id
  id="$(pg_query "SELECT id FROM \"ApiKeys\" WHERE name = '${PG_LEGACY_NAME}'" | tr -d '\r')"

  pg_expect "keyPrefix column added" \
    "SELECT count(*) FROM information_schema.columns WHERE table_name = 'ApiKeys' AND column_name = 'keyPrefix'" "1" || return 1
  pg_expect "encryptedApiKey columns added" \
    "SELECT count(*) FROM information_schema.columns WHERE table_name = 'KeyRequests' AND column_name LIKE 'encryptedApiKey%'" "3" || return 1
  pg_expect "Webhooks table created with its new columns" \
    "SELECT count(*) FROM information_schema.columns WHERE table_name = 'Webhooks' AND column_name IN ('scopedClientIds','secretIv','secretTag')" "3" || return 1

  pg_expect "keyPrefix backfilled from the plaintext" \
    "SELECT \"keyPrefix\" FROM \"ApiKeys\" WHERE id = ${id}" "$prefix" || return 1
  pg_expect "keyHash left as it was" \
    "SELECT \"keyHash\" FROM \"ApiKeys\" WHERE id = ${id}" "$hash" || return 1
  # The scrub writes 'no-plaintext:' and 32 random hex characters, not the row
  # id: a 3.4.1 binary accepts each value of this column as a key.
  pg_expect "plaintext removed from the key column" \
    "SELECT key ~ '^no-plaintext:[0-9a-f]{32}\$' FROM \"ApiKeys\" WHERE id = ${id}" "t" || return 1
  pg_expect "3.4.1 scopes left as they were" \
    "SELECT scopes FROM \"ApiKeys\" WHERE id = ${id}" "$PG_LEGACY_SCOPES" || return 1

  if [ "${POSTGRES_DEV_STATE:-1}" = "1" ]; then
    pg_expect "renamed scopes rewritten on ApiKeys" \
      "SELECT scopes FROM \"ApiKeys\" WHERE name = '${PG_DEV_NAME}'" "$PG_DEV_SCOPES_AFTER" || return 1
    pg_expect "renamed scopes rewritten on ConnectionTokens" \
      "SELECT \"remoteScopes\" FROM \"ConnectionTokens\" WHERE \"tokenHash\" = '${PG_DEV_TOKEN_HASH}'" \
      "$PG_DEV_TOKEN_SCOPES_AFTER" || return 1
  fi

  # The migration must keep the key usable. A wrong key gives 401, so any other
  # status proves that authentication accepted this one. The call goes through
  # the container, for the same reason as the health probe above.
  local status
  status="$(pg_dc exec -T relay curl -s -o /dev/null -w '%{http_code}' \
    -H "x-api-key: ${PG_LEGACY_KEY}" http://localhost:3010/clients | tr -d '\r' || echo 000)"
  if [ "$status" = "401" ] || [ "$status" = "000" ]; then
    echo "    FAIL the scrubbed key stopped working (HTTP ${status})" >&2
    return 1
  fi
  echo "    ok   the scrubbed key still authenticates (HTTP ${status})"

  # Remove the seeded rows. The suite counts keys and tokens per user, so they
  # must not survive into the test run.
  pg_dc exec -T db psql -v ON_ERROR_STOP=1 -U "$PG_USER" -d "$PG_DB" -q <<SQL >/dev/null
DELETE FROM "ApiKeys"          WHERE name IN ('${PG_LEGACY_NAME}', '${PG_DEV_NAME}');
DELETE FROM "ConnectionTokens" WHERE "tokenHash" IN ('${PG_LEGACY_TOKEN_HASH}', '${PG_DEV_TOKEN_HASH}');
DELETE FROM "KeyRequests"      WHERE code = '${PG_LEGACY_REQUEST_CODE}';
SQL
  echo "  Upgrade scenario passed."
}

# --- Gated Go tests -----------------------------------------------------------

# pg_run_go_tests runs the Go suite with TEST_DATABASE_URL set, then proves that
# the Postgres-gated tests ran instead of skipping.
pg_run_go_tests() {
  pg_backend_active || return 0
  if [ "${POSTGRES_SKIP_GO_TESTS:-}" = "1" ]; then
    echo "  Gated Go tests skipped (POSTGRES_SKIP_GO_TESTS=1)."
    return 0
  fi
  local repo="${1:?pg_run_go_tests needs the repo directory}"

  # A separate database for the Go tests. See pg_backend_init for the reason.
  if ! pg_query "SELECT 1 FROM pg_database WHERE datname = '${PG_GOTEST_DB}'" | grep -q '^1$'; then
    pg_dc exec -T db psql -v ON_ERROR_STOP=1 -U "$PG_USER" -d "$PG_DB" \
      -c "CREATE DATABASE \"${PG_GOTEST_DB}\"" >/dev/null || {
        echo "ERROR: could not create the Go test database ${PG_GOTEST_DB}" >&2; return 1; }
  fi
  echo "  Running go test ./... against ${PG_GOTEST_DB}..."
  (cd "$repo/go-relay" && TEST_DATABASE_URL="$TEST_DATABASE_URL" go test ./...) \
    || { echo "ERROR: go test failed against Postgres" >&2; return 1; }

  # A skip here means the tests never saw the database, which would make the
  # whole Postgres pass meaningless.
  local out
  out="$(cd "$repo/go-relay" && TEST_DATABASE_URL="$TEST_DATABASE_URL" \
    go test -count=1 -v -run 'Postgres' ./internal/database/ ./internal/model/ 2>&1)" || {
      echo "$out" | tail -40 >&2
      echo "ERROR: the Postgres-gated Go tests failed" >&2
      return 1
    }
  if echo "$out" | grep -q -- '--- SKIP'; then
    echo "$out" | grep -- '--- SKIP' >&2
    echo "ERROR: Postgres-gated Go tests skipped. TEST_DATABASE_URL did not reach them." >&2
    return 1
  fi
  echo "$out" | grep -- '--- PASS' | sed 's/^/    /'
  echo "  Gated Go tests: $(echo "$out" | grep -c -- '--- PASS') passed, 0 skipped."

  # Guard: the tests must not have touched the relay database.
  pg_expect "the relay schema survived the Go tests" \
    "SELECT count(*) FROM information_schema.columns WHERE table_name = 'Users' AND column_name = 'password'" \
    "1" || return 1
}

# --- Captures -----------------------------------------------------------------

# pg_examples_snapshot copies docs/examples aside before the suite runs, so a
# Postgres pass leaves the committed captures untouched.
pg_examples_snapshot() {
  pg_backend_active || return 0
  [ "${EXAMPLES_READONLY:-1}" = "1" ] || return 0
  local repo="${1:?pg_examples_snapshot needs the repo directory}"
  [ -d "$repo/docs/examples" ] || return 0
  PG_EXAMPLES_SNAPSHOT="$(mktemp -d)"
  cp -a "$repo/docs/examples/." "$PG_EXAMPLES_SNAPSHOT/"
}

pg_examples_restore() {
  [ -n "$PG_EXAMPLES_SNAPSHOT" ] || return 0
  local repo="${1:?pg_examples_restore needs the repo directory}"
  [ -d "$PG_EXAMPLES_SNAPSHOT" ] || return 0
  # The copy goes over the top. It does not delete files that the snapshot
  # lacks, so a file that something else added during the run stays.
  cp -a "$PG_EXAMPLES_SNAPSHOT/." "$repo/docs/examples/"
  rm -rf "$PG_EXAMPLES_SNAPSHOT"
  PG_EXAMPLES_SNAPSHOT=""
  echo "  docs/examples restored — the SQLite runs own the committed captures."
}
