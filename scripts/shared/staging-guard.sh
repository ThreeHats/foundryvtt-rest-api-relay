#!/usr/bin/env bash
# Production guard for the remote-relay test harness.
#
# The integration suite writes: it registers and deletes users, creates and
# deletes API keys and webhooks, and changes world data. A run against the
# production relay would therefore damage real accounts. This file holds the
# one check that keeps that from happening, so that only one place must be
# correct.
#
# scripts/test-staging.sh sources this file. Run it directly to test a host:
#
#   scripts/shared/staging-guard.sh --check https://example.fly.dev
#
# Decision order (the first match wins):
#
#   1. The URL must parse, and the scheme must be https. STAGING_ALLOW_INSECURE=1
#      permits http, but only for a host that rule 2 does not deny. The guard
#      refuses a URL with whitespace, "#", "\" or a user name, because parsers
#      do not agree on the host of such a URL.
#   2. DENY a production host. No variable and no flag can lift this.
#   3. ALLOW a known staging host.
#   4. Any other host needs the opt-in phrase in STAGING_ALLOW_UNKNOWN_HOST.
#
# Environment:
#   STAGING_PRODUCTION_HOSTS   extra production hosts to deny (space separated)
#   STAGING_HOSTS              extra staging hosts to allow (space separated)
#   STAGING_ALLOW_INSECURE     1 permits an http:// URL on a permitted host
#   STAGING_ALLOW_UNKNOWN_HOST the opt-in phrase for a host that is neither

# The relay of record, and the Fly.io host that served it before.
STAGING_GUARD_PRODUCTION_HOSTS="foundryrestapi.com www.foundryrestapi.com foundryrestapi.fly.dev foundryvtt-rest-api-relay.fly.dev"

# The staging relay of record.
STAGING_GUARD_STAGING_HOSTS="foundryvtt-rest-api-relay-staging.fly.dev"

# The exact value that STAGING_ALLOW_UNKNOWN_HOST must hold. A long phrase
# cannot be set by accident, and it cannot come from a stray `=1`.
STAGING_GUARD_OPT_IN_PHRASE="i-understand-this-is-not-staging"

# Print the lowercase host of a URL, without the port, as the WHATWG URL parser
# reads it. That is the host that curl, fetch and the module connect to. It
# removes a trailing dot, so that "foundryrestapi.com." matches the deny list.
# Returns 1 when the URL does not parse or has no host, and 2 when it holds a
# user name or a password.
staging_guard_host() {
  local url="${1:-}"
  command -v node >/dev/null 2>&1 || return 1
  node -e '
    let u;
    try { u = new URL(process.argv[1]); } catch { process.exit(1); }
    if (u.username || u.password) process.exit(2);
    const host = u.hostname.replace(/\.+$/, "").toLowerCase();
    if (!host) process.exit(1);
    process.stdout.write(host);
  ' -- "$url"
}

# Print the lowercase scheme of a URL.
staging_guard_scheme() {
  local url="${1:-}"
  case "$url" in
    *://*) printf '%s' "${url%%://*}" | tr '[:upper:]' '[:lower:]' ;;
    *) return 1 ;;
  esac
}

# True when the host is a production host. This is the rule that a mistake must
# not get past, so it matches three ways: the exact lists, any subdomain of a
# production domain, and any host that names the production app without also
# naming staging.
staging_guard_is_production() {
  local host="${1:-}" entry
  [ -n "$host" ] || return 1

  for entry in $STAGING_GUARD_PRODUCTION_HOSTS ${STAGING_PRODUCTION_HOSTS:-}; do
    entry="$(printf '%s' "$entry" | tr '[:upper:]' '[:lower:]')"
    [ -n "$entry" ] || continue
    [ "$host" = "$entry" ] && return 0
    case "$host" in *".$entry") return 0 ;; esac
  done

  # The production app is "foundryrestapi". A host that carries that name is
  # production unless it also carries "staging".
  case "$host" in
    *foundryrestapi*)
      case "$host" in *staging*) ;; *) return 0 ;; esac
      ;;
  esac

  return 1
}

# True when the host is a known staging host.
staging_guard_is_staging() {
  local host="${1:-}" entry
  [ -n "$host" ] || return 1

  for entry in $STAGING_GUARD_STAGING_HOSTS ${STAGING_HOSTS:-}; do
    entry="$(printf '%s' "$entry" | tr '[:upper:]' '[:lower:]')"
    [ -n "$entry" ] || continue
    [ "$host" = "$entry" ] && return 0
  done

  # A host with a "staging" label is staging: staging.example.com,
  # relay.staging.example.net, relay-staging.fly.dev.
  case "$host" in
    staging.*|*.staging.*|*-staging.*|*.staging) return 0 ;;
  esac

  return 1
}

# Check a relay URL. Prints the reason and returns non-zero when the URL must
# not be used. Returns 0 when the run may go ahead.
staging_guard_check() {
  local url="${1:-}" scheme host rc=0

  if [ -z "$url" ]; then
    echo "GUARD: no relay URL was given." >&2
    return 1
  fi

  case "$url" in
    *[[:space:][:cntrl:]]*|*'#'*|*'\'*)
      echo "GUARD: REFUSED. '$url' contains whitespace, '#' or '\'." >&2
      echo "  Give the base URL of the relay only, for example https://relay-staging.fly.dev." >&2
      return 1
      ;;
  esac

  host="$(staging_guard_host "$url")" || rc=$?
  if [ "$rc" -eq 2 ]; then
    echo "GUARD: REFUSED. '$url' contains a user name or a password." >&2
    echo "  Give the base URL of the relay only, for example https://relay-staging.fly.dev." >&2
    return 1
  fi
  if [ "$rc" -ne 0 ] || ! scheme="$(staging_guard_scheme "$url")"; then
    echo "GUARD: '$url' is not a URL. Give a full URL, for example https://relay-staging.fly.dev." >&2
    return 1
  fi

  # Deny production before anything else, so no other rule can reach it.
  if staging_guard_is_production "$host"; then
    echo "GUARD: REFUSED. '$host' is the production relay." >&2
    echo "  The integration suite creates and deletes users, keys, webhooks and world data." >&2
    echo "  No flag lifts this refusal. Point the run at staging." >&2
    return 1
  fi

  case "$scheme" in
    https) ;;
    http)
      if [ "${STAGING_ALLOW_INSECURE:-}" != "1" ]; then
        echo "GUARD: REFUSED. '$url' is not https." >&2
        echo "  A remote relay needs TLS, because the module connects over wss://." >&2
        echo "  Set STAGING_ALLOW_INSECURE=1 only for a local stand-in relay." >&2
        return 1
      fi
      ;;
    *)
      echo "GUARD: REFUSED. '$scheme://' is not an http or https scheme." >&2
      return 1
      ;;
  esac

  if staging_guard_is_staging "$host"; then
    return 0
  fi

  if [ "${STAGING_ALLOW_UNKNOWN_HOST:-}" = "$STAGING_GUARD_OPT_IN_PHRASE" ]; then
    echo "GUARD: '$host' is not a known staging host. The opt-in phrase permits it." >&2
    return 0
  fi

  echo "GUARD: REFUSED. '$host' is neither the production relay nor a known staging host." >&2
  echo "  To run against it anyway, set:" >&2
  echo "    STAGING_ALLOW_UNKNOWN_HOST=$STAGING_GUARD_OPT_IN_PHRASE" >&2
  echo "  Or add the host to STAGING_HOSTS." >&2
  return 1
}

# Direct call: check the given URL and report the verdict.
if [ "${BASH_SOURCE[0]}" = "${0}" ]; then
  case "${1:-}" in
    --check)
      if staging_guard_check "${2:-}"; then
        echo "OK: ${2:-} may be used."
        exit 0
      fi
      exit 1
      ;;
    *)
      echo "Usage: $0 --check <relay-url>" >&2
      exit 2
      ;;
  esac
fi
