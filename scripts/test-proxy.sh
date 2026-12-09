#!/usr/bin/env bash
# Reverse proxy tests: the relay behind Caddy, behind nginx and behind SWAG, in
# Docker.
#
# The script starts two relays, Caddy, nginx, SWAG, an ACME test server and six
# client containers (docker-compose.proxy-test.yml), runs the Jest tests in
# tests/proxy, and removes the stack and its volumes. It needs no Foundry. The
# tests check what docs/md/installation.md tells about a reverse proxy, and the
# nginx site files of docs/md/relay-app-duckdns-example.md.
#
# Configuration, from the shell:
#   PROXY_CADDY_PORT     - host port of Caddy (default 8441)
#   PROXY_NGINX_PORT     - host port of nginx (default 8442)
#   PROXY_SWAG_PORT      - host port of SWAG (default 8443)
#   PROXY_TEST_SUBNET    - first three numbers of the /24 Docker network
#                          (default 10.213.77)
#   PROXY_KEEP_STACK=1   - do not remove the stack at the end
#   PROXY_COMPOSE_PROJECT - Docker Compose project name (default
#                          fvtt-relay-proxytest). Two runs at the same time
#                          need different names, ports and subnets
#
# Each argument goes to Jest, for example: scripts/test-proxy.sh -t "rate limit"
set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_DIR"

COMPOSE_PROJECT="${PROXY_COMPOSE_PROJECT:-fvtt-relay-proxytest}"
COMPOSE_FILE="$REPO_DIR/docker-compose.proxy-test.yml"
RESULTS_DIR="$REPO_DIR/test-results/proxy"

say() { printf '%s\n' "$*"; }
fail() { printf 'test-proxy: %s\n' "$*" >&2; exit 2; }

# --- Configuration -----------------------------------------------------------

export PROXY_CADDY_PORT="${PROXY_CADDY_PORT:-8441}"
export PROXY_NGINX_PORT="${PROXY_NGINX_PORT:-8442}"
export PROXY_SWAG_PORT="${PROXY_SWAG_PORT:-8443}"
export PROXY_TEST_SUBNET="${PROXY_TEST_SUBNET:-10.213.77}"

for tool in docker curl openssl pnpm; do
  command -v "$tool" > /dev/null || fail "The command '$tool' is necessary."
done

port_in_use() {
  (exec 3<> "/dev/tcp/127.0.0.1/$1") 2> /dev/null
}

PORT_NAMES="PROXY_CADDY_PORT PROXY_NGINX_PORT PROXY_SWAG_PORT"
for name in $PORT_NAMES; do
  port="${!name}"
  if ! [[ "$port" =~ ^[0-9]+$ ]] || [ "$port" = "3010" ]; then
    fail "$name must be a port number, and not 3010. Port 3010 is for a local development relay."
  fi
done
if [ "$PROXY_CADDY_PORT" = "$PROXY_NGINX_PORT" ] || [ "$PROXY_CADDY_PORT" = "$PROXY_SWAG_PORT" ] \
  || [ "$PROXY_NGINX_PORT" = "$PROXY_SWAG_PORT" ]; then
  fail "PROXY_CADDY_PORT, PROXY_NGINX_PORT and PROXY_SWAG_PORT must be different."
fi
if ! [[ "$PROXY_TEST_SUBNET" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  fail "PROXY_TEST_SUBNET must be the first three numbers of a network, for example 10.213.77."
fi

dc() { docker compose -p "$COMPOSE_PROJECT" -f "$COMPOSE_FILE" "$@"; }

stack_down() {
  if [ "${PROXY_KEEP_STACK:-}" = "1" ]; then
    say "==> PROXY_KEEP_STACK=1: the stack stays. Remove it with:"
    say "    docker compose -p $COMPOSE_PROJECT -f docker-compose.proxy-test.yml down -v"
    return
  fi
  if [ -n "${PEBBLE_COPY_CONTAINER:-}" ]; then
    docker rm -f "$PEBBLE_COPY_CONTAINER" > /dev/null 2>&1 || true
  fi
  dc down -v --remove-orphans > /dev/null 2>&1 || true
}

# A stack of an earlier run holds the ports, thus remove it before the check.
dc down -v --remove-orphans > /dev/null 2>&1 || true
for name in $PORT_NAMES; do
  if port_in_use "${!name}"; then
    fail "Port ${!name} ($name) is in use on 127.0.0.1. Set $name to a free port."
  fi
done

# --- Certificates ------------------------------------------------------------

# nginx gets a certificate that this script signs. Caddy makes its own for the
# "tls internal" sites. Caddy and SWAG get the other certificates from Pebble
# when the stack starts.
export PROXY_CERT_DIR="$RESULTS_DIR/certs"
rm -rf "$RESULTS_DIR"
mkdir -p "$PROXY_CERT_DIR"
NGINX_NAMES="nginx nginx-plain nginx-plain-host nginx-25s nginx-5s nginx-defaults"
san=""
for name in $NGINX_NAMES; do
  san="${san:+$san,}DNS:${name}.proxytest.test"
done
openssl req -x509 -newkey rsa:2048 -nodes -days 2 \
  -keyout "$PROXY_CERT_DIR/nginx.key" -out "$PROXY_CERT_DIR/nginx.crt" \
  -subj "/CN=nginx.proxytest.test" -addext "subjectAltName=$san" > /dev/null 2>&1 \
  || fail "openssl cannot make the certificate for nginx."
# The nginx worker in the container must be able to read the key.
chmod 644 "$PROXY_CERT_DIR/nginx.key"

# The stand-in for the Let's Encrypt staging server (test/proxy/acme-shim.conf).
# certbot in the SWAG container trusts only this certificate.
openssl req -x509 -newkey rsa:2048 -nodes -days 2 \
  -keyout "$PROXY_CERT_DIR/acme-shim.key" -out "$PROXY_CERT_DIR/acme-shim.crt" \
  -subj "/CN=acme-staging-v02.api.letsencrypt.org" \
  -addext "subjectAltName=DNS:acme-staging-v02.api.letsencrypt.org" \
  -addext "basicConstraints=critical,CA:FALSE" > /dev/null 2>&1 \
  || fail "openssl cannot make the certificate for the ACME stand-in."
chmod 644 "$PROXY_CERT_DIR/acme-shim.key"

# The ACME API of Pebble has a certificate from a fixed test CA, which is a file
# in the Pebble image. Caddy needs it to trust that API.
PEBBLE_IMAGE="ghcr.io/letsencrypt/pebble:latest"
PEBBLE_COPY_CONTAINER="$(docker create "$PEBBLE_IMAGE" 2> /dev/null)" \
  || fail "Docker cannot get the image $PEBBLE_IMAGE."
docker cp "$PEBBLE_COPY_CONTAINER:/test/certs/pebble.minica.pem" "$PROXY_CERT_DIR/pebble.minica.pem" > /dev/null \
  || fail "The image $PEBBLE_IMAGE has no /test/certs/pebble.minica.pem."
docker rm -f "$PEBBLE_COPY_CONTAINER" > /dev/null
PEBBLE_COPY_CONTAINER=""

# --- SWAG site files ---------------------------------------------------------

# The site files of the contributor guide, with the local name in place of the
# DuckDNS name. The third file is the relay file for the relay that has no
# TRUST_PROXY: a different name and a different upstream.
export PROXY_SWAG_CONF_DIR="$RESULTS_DIR/swag-site-confs"
GUIDE_CONF_DIR="$REPO_DIR/documentation/full_docker_example/foundryvtt-docker/data/swag/config/nginx/site-confs"
GUIDE_NAME="YOUR_DUCK_DNS_HOSTNAME_DOMAIN.duckdns.org"
mkdir -p "$PROXY_SWAG_CONF_DIR"
for file in foundryapp.conf foundryrelay.conf; do
  grep -q "server_name $GUIDE_NAME;" "$GUIDE_CONF_DIR/$file" \
    || fail "$GUIDE_CONF_DIR/$file has no line 'server_name $GUIDE_NAME;'."
  sed "s/$GUIDE_NAME/swag.proxytest.test/" "$GUIDE_CONF_DIR/$file" > "$PROXY_SWAG_CONF_DIR/$file"
done
grep -q 'set \$upstream_app foundryrelay;' "$GUIDE_CONF_DIR/foundryrelay.conf" \
  || fail "$GUIDE_CONF_DIR/foundryrelay.conf has no line 'set \$upstream_app foundryrelay;'."
sed -e "s/$GUIDE_NAME/swag-plain.proxytest.test/" \
  -e 's/set \$upstream_app foundryrelay;/set $upstream_app relay-plain;/' \
  "$GUIDE_CONF_DIR/foundryrelay.conf" > "$PROXY_SWAG_CONF_DIR/foundryrelay-plain.conf"

# --- Stack -------------------------------------------------------------------

export ADMIN_EMAIL="proxy-admin@example.com"
ADMIN_PASSWORD="Admin-$(openssl rand -hex 12)-Aa1"
export ADMIN_PASSWORD
CREDENTIALS_ENCRYPTION_KEY="$(openssl rand -hex 32)"
ADMIN_JWT_SECRET="$(openssl rand -base64 32)"
export CREDENTIALS_ENCRYPTION_KEY ADMIN_JWT_SECRET

trap stack_down EXIT

say "==> Start the relays, Caddy (port ${PROXY_CADDY_PORT}), nginx (port ${PROXY_NGINX_PORT}) and SWAG (port ${PROXY_SWAG_PORT})"
dc up -d --build --quiet-pull > "$RESULTS_DIR/compose-up.log" 2>&1 || {
  cat "$RESULTS_DIR/compose-up.log" >&2
  dc logs --no-color --tail 40 >&2 || true
  fail "The stack did not start."
}

# Caddy writes the root certificate of its CA when it loads the first site.
export PROXY_CADDY_CA="$RESULTS_DIR/caddy-root.crt"
export PROXY_NGINX_CA="$PROXY_CERT_DIR/nginx.crt"
deadline=$((SECONDS + 60))
until dc exec -T caddy cat /data/caddy/pki/authorities/local/root.crt > "$PROXY_CADDY_CA" 2> /dev/null \
  && [ -s "$PROXY_CADDY_CA" ]; do
  [ "$SECONDS" -lt "$deadline" ] || fail "Caddy made no root certificate in 60 seconds."
  sleep 1
done

# Pebble makes a new root certificate at each start. Its management port gives
# the certificate. A client container reads it, because Pebble has no shell.
export PROXY_ACME_CA="$RESULTS_DIR/pebble-root.crt"
deadline=$((SECONDS + 60))
until dc exec -T client-a curl -fsSk https://pebble:15000/roots/0 > "$PROXY_ACME_CA" 2> /dev/null \
  && [ -s "$PROXY_ACME_CA" ]; do
  [ "$SECONDS" -lt "$deadline" ] || fail "Pebble gave no root certificate in 60 seconds."
  sleep 1
done

# At its first start, SWAG starts nginx before it puts the new certificate in
# place, thus nginx has the self-signed certificate of the image. The guide
# restarts SWAG after it adds the site files. This restart is that step.
deadline=$((SECONDS + 180))
until dc logs --no-color swag 2> /dev/null | grep -q 'ls.io-init\] done'; do
  if [ "$SECONDS" -ge "$deadline" ]; then
    dc logs --no-color --tail 60 swag pebble acme-shim >&2 || true
    fail "SWAG did not complete its first start in 180 seconds."
  fi
  sleep 1
done
dc exec -T swag test -e /config/keys/letsencrypt/fullchain.pem \
  || { dc logs --no-color --tail 60 swag pebble acme-shim >&2 || true; fail "certbot in SWAG got no certificate."; }
dc restart swag > /dev/null 2>&1 || fail "SWAG did not restart."

# The health route through each proxy, with a full check of the certificate.
wait_health() {
  local name="$1" port="$2" ca="$3" deadline=$((SECONDS + ${4:-90}))
  until curl -fsS --cacert "$ca" --resolve "${name}:${port}:127.0.0.1" \
    "https://${name}:${port}/api/health" > /dev/null 2>&1; do
    if [ "$SECONDS" -ge "$deadline" ]; then
      dc logs --no-color --tail 40 >&2 || true
      fail "No answer from https://${name}:${port}/api/health in ${4:-90} seconds."
    fi
    sleep 1
  done
}
wait_health caddy.proxytest.test "$PROXY_CADDY_PORT" "$PROXY_CADDY_CA"
wait_health caddy-plain.proxytest.test "$PROXY_CADDY_PORT" "$PROXY_CADDY_CA"
wait_health nginx.proxytest.test "$PROXY_NGINX_PORT" "$PROXY_NGINX_CA"
wait_health nginx-plain.proxytest.test "$PROXY_NGINX_PORT" "$PROXY_NGINX_CA"
# These three answer only after Caddy and certbot got a certificate from Pebble.
wait_health caddy-acme.proxytest.test "$PROXY_CADDY_PORT" "$PROXY_ACME_CA"
wait_health swag.proxytest.test "$PROXY_SWAG_PORT" "$PROXY_ACME_CA" 180
wait_health swag-plain.proxytest.test "$PROXY_SWAG_PORT" "$PROXY_ACME_CA"
say "==> The stack is ready"

# --- Tests -------------------------------------------------------------------

export PROXY_COMPOSE_PROJECT="$COMPOSE_PROJECT"
export PROXY_COMPOSE_FILE="$COMPOSE_FILE"
PROXY_RUN_ID="$(date +%m%d%H%M%S)$(openssl rand -hex 2)"
export PROXY_RUN_ID

EXIT_CODE=0
pnpm exec jest -c jest.proxy.config.js "$@" || EXIT_CODE=$?

for service in relay relay-plain caddy nginx swag pebble acme-shim; do
  dc logs --no-color --no-log-prefix "$service" > "$RESULTS_DIR/$service.log" 2>&1 || true
done
say "==> Logs: test-results/proxy/*.log"

if [ "$EXIT_CODE" -eq 0 ]; then
  say "==> The proxy tests passed"
else
  say "==> The proxy tests FAILED (exit code $EXIT_CODE)"
fi
exit "$EXIT_CODE"
