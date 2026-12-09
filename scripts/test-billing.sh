#!/usr/bin/env bash
# Billing tests: the Stripe paths of the relay, against a relay in Docker.
#
# The script starts Postgres and the relay (docker-compose.billing.yml), runs
# the Jest tests in tests/billing, and removes the stack and its volumes. It
# needs no Foundry and no Stripe CLI. The tests read the Stripe events from the
# Stripe API and deliver them to the relay webhook.
#
# Configuration, from the shell or from .env.test.billing (the shell wins):
#   STRIPE_TEST_SECRET_KEY                - a Stripe TEST key (sk_test_ or rk_test_).
#                                           Without it, only Group A runs.
#   STRIPE_TEST_PRICE_ID                  - optional. A recurring test price. Without
#                                           it, the script finds or makes one.
#   STRIPE_TEST_KEY_NO_SUBSCRIPTION_READ  - optional. A restricted test key without
#                                           the permission to read subscriptions,
#                                           for Group C.
#   RELAY_HOST_PORT                       - host port of the relay (default 3011).
#   BILLING_KEEP_STACK=1                  - do not remove the stack at the end.
#
# The script refuses each key that is not a test key. It never prints a key.
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_DIR"

COMPOSE_PROJECT="fvtt-relay-billing"
COMPOSE_FILE="$REPO_DIR/docker-compose.billing.yml"
ENV_FILE="$REPO_DIR/.env.test.billing"
RESULTS_DIR="$REPO_DIR/test-results"
DUMMY_KEY="sk_test_dummy"

say() { printf '%s\n' "$*"; }
fail() { printf 'test-billing: %s\n' "$*" >&2; exit 2; }

# --- Configuration -----------------------------------------------------------

# Read only the known names from the env file. The file is data: the script
# does not run it. A value from the shell stays.
if [ -f "$ENV_FILE" ]; then
  while IFS= read -r line || [ -n "$line" ]; do
    case "$line" in
      STRIPE_TEST_SECRET_KEY=*|STRIPE_TEST_PRICE_ID=*|STRIPE_TEST_KEY_NO_SUBSCRIPTION_READ=*|RELAY_HOST_PORT=*)
        name="${line%%=*}"
        value="${line#*=}"
        value="${value%$'\r'}"
        value="${value#[\"\']}"
        value="${value%[\"\']}"
        if [ -z "${!name:-}" ] && [ -n "$value" ]; then
          export "$name=$value"
        fi
        ;;
    esac
  done < "$ENV_FILE"
fi

SECRET_KEY="${STRIPE_TEST_SECRET_KEY:-}"
RESTRICTED_KEY="${STRIPE_TEST_KEY_NO_SUBSCRIPTION_READ:-}"
PRICE_ID="${STRIPE_TEST_PRICE_ID:-}"
export RELAY_HOST_PORT="${RELAY_HOST_PORT:-3011}"

# A live key must be impossible to use. The check is on the prefix, and it
# comes before each other step.
is_test_key() {
  [[ "$1" =~ ^(sk|rk)_test_[A-Za-z0-9_]+$ ]]
}

if [ -n "$SECRET_KEY" ] && ! is_test_key "$SECRET_KEY"; then
  fail "STRIPE_TEST_SECRET_KEY is not a Stripe test key. It must start with sk_test_ or rk_test_. The script did nothing."
fi
if [ -n "$RESTRICTED_KEY" ] && ! [[ "$RESTRICTED_KEY" =~ ^rk_test_[A-Za-z0-9_]+$ ]]; then
  fail "STRIPE_TEST_KEY_NO_SUBSCRIPTION_READ is not a restricted Stripe test key. It must start with rk_test_. The script did nothing."
fi
if [ -n "$PRICE_ID" ] && ! [[ "$PRICE_ID" =~ ^price_[A-Za-z0-9]+$ ]]; then
  fail "STRIPE_TEST_PRICE_ID is not a Stripe price ID. It must start with price_."
fi
if ! [[ "$RELAY_HOST_PORT" =~ ^[0-9]+$ ]] || [ "$RELAY_HOST_PORT" = "3010" ]; then
  fail "RELAY_HOST_PORT must be a port number, and not 3010. Port 3010 is for a local development relay."
fi

for tool in docker curl openssl pnpm; do
  command -v "$tool" > /dev/null || fail "The command '$tool' is necessary."
done

if [ -n "$SECRET_KEY" ]; then
  MODE="full"
  say "==> A Stripe test key is set. Group A and Group B run."
else
  MODE="dummy"
  SECRET_KEY="$DUMMY_KEY"
  say "==> STRIPE_TEST_SECRET_KEY is not set."
  say "    Only Group A runs (signed synthetic events, no Stripe account)."
  say "    The relay gets the dummy key $DUMMY_KEY. Stripe refuses it, and that is expected."
  say "    Group B is skipped. Set STRIPE_TEST_SECRET_KEY to run it."
fi
if [ -z "$RESTRICTED_KEY" ]; then
  say "==> STRIPE_TEST_KEY_NO_SUBSCRIPTION_READ is not set. Group C is skipped."
fi

BILLING_RUN_ID="$(date +%m%d%H%M%S)$(openssl rand -hex 2)"
export BILLING_RUN_ID
export BILLING_BASE_URL="http://127.0.0.1:${RELAY_HOST_PORT}"
export BILLING_COMPOSE_PROJECT="$COMPOSE_PROJECT"
export BILLING_COMPOSE_FILE="$COMPOSE_FILE"
export ADMIN_EMAIL="billing-admin@example.com"
ADMIN_PASSWORD="Admin-$(openssl rand -hex 12)-Aa1"
export ADMIN_PASSWORD
if [ -n "$RESTRICTED_KEY" ]; then
  export BILLING_HAS_RESTRICTED_KEY=1
fi

mkdir -p "$RESULTS_DIR"
rm -f "$RESULTS_DIR/billing-skips.jsonl"

# --- Stack -------------------------------------------------------------------

dc() { docker compose -p "$COMPOSE_PROJECT" -f "$COMPOSE_FILE" "$@"; }

stack_down() {
  if [ "${BILLING_KEEP_STACK:-}" = "1" ]; then
    say "==> BILLING_KEEP_STACK=1: the stack stays. Remove it with:"
    say "    docker compose -p $COMPOSE_PROJECT -f docker-compose.billing.yml down -v"
    return
  fi
  dc down -v --remove-orphans > /dev/null 2>&1 || true
}
trap stack_down EXIT

# Starts the stack with one Stripe key and a new webhook secret, and waits for
# the health route. Each start has an empty database.
stack_up() {
  local stripe_key="$1" price_id="$2"
  dc down -v --remove-orphans > /dev/null 2>&1 || true

  BILLING_WEBHOOK_SECRET="whsec_$(openssl rand -hex 24)"
  export BILLING_WEBHOOK_SECRET

  say "==> Start Postgres and the relay on port ${RELAY_HOST_PORT}"
  STRIPE_SECRET_KEY="$stripe_key" \
  STRIPE_WEBHOOK_SECRET="$BILLING_WEBHOOK_SECRET" \
  STRIPE_PRICE_ID="$price_id" \
  CREDENTIALS_ENCRYPTION_KEY="$(openssl rand -hex 32)" \
  ADMIN_JWT_SECRET="$(openssl rand -base64 32)" \
    dc up -d --build --quiet-pull

  local deadline=$((SECONDS + 180))
  until curl -fsS "${BILLING_BASE_URL}/api/health" > /dev/null 2>&1; do
    if [ "$SECONDS" -ge "$deadline" ]; then
      dc logs --no-color --tail 60 relay >&2 || true
      fail "The relay did not answer on ${BILLING_BASE_URL}/api/health in 180 seconds."
    fi
    sleep 2
  done
  say "==> The relay is ready"
}

# Runs Jest and saves the relay log. It returns the exit code of Jest.
run_jest() {
  local mode="$1" stripe_key="$2" price_id="$3" log_name="$4"
  shift 4
  local code=0
  BILLING_MODE="$mode" BILLING_STRIPE_KEY="$stripe_key" BILLING_PRICE_ID="$price_id" \
    pnpm exec jest -c jest.billing.config.js "$@" || code=$?
  dc logs --no-color --no-log-prefix relay > "$RESULTS_DIR/$log_name" 2>&1 || true
  say "==> Relay log: test-results/$log_name"
  return "$code"
}

# --- Run 1: Group A, and Group B with a test key -------------------------------

if [ "$MODE" = "full" ] && [ -z "$PRICE_ID" ]; then
  say "==> Find or make the test price (lookup key relay_billing_test_monthly)"
  PRICE_ID="$(BILLING_STRIPE_KEY="$SECRET_KEY" pnpm exec tsx scripts/billing-price.ts)" \
    || fail "Cannot get a test price from Stripe. Make sure that the key is valid and can write Products and Prices, or set STRIPE_TEST_PRICE_ID."
  [[ "$PRICE_ID" =~ ^price_[A-Za-z0-9]+$ ]] || fail "Stripe gave no usable price ID."
fi
if [ "$MODE" = "dummy" ]; then
  PRICE_ID="price_dummy"
fi

EXIT_CODE=0
stack_up "$SECRET_KEY" "$PRICE_ID"
run_jest "$MODE" "$SECRET_KEY" "$PRICE_ID" "billing-relay.log" || EXIT_CODE=$?

# --- Run 2: Group C, with the restricted key ---------------------------------

if [ -n "$RESTRICTED_KEY" ]; then
  say "==> Second start, with the key that cannot read subscriptions (Group C)"
  stack_up "$RESTRICTED_KEY" "${PRICE_ID}"
  run_jest "restricted" "$RESTRICTED_KEY" "$PRICE_ID" "billing-relay-restricted.log" restricted-key || EXIT_CODE=$?
fi

# --- Report ------------------------------------------------------------------

if [ -s "$RESULTS_DIR/billing-skips.jsonl" ]; then
  say ""
  say "==> Skipped groups:"
  sed -e 's/^{"suite":"/    - /' -e 's/","reason":"/: /' -e 's/"}$//' "$RESULTS_DIR/billing-skips.jsonl" | sort -u
fi

if [ "$EXIT_CODE" -eq 0 ]; then
  say "==> The billing tests passed"
else
  say "==> The billing tests FAILED (exit code $EXIT_CODE)"
fi
exit "$EXIT_CODE"
