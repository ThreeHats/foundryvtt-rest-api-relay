---
id: testing
title: Testing
sidebar_position: 14
---

# Testing

This guide covers the tests for the Foundry REST API. It includes setup, test runs, the test infrastructure, and the documentation examples.

## Overview

The Foundry REST API uses a testing framework that:

- Tests against **multiple Foundry VTT versions** simultaneously
- Supports both **headless browser automation** and **existing sessions**
- **Captures real API responses** for documentation generation
- Manages **entity lifecycle** with automatic cleanup
- Sources test data from **system compendiums** for properly initialized entities
- Runs **system-specific tests** (e.g., D&D 5e) only on matching Foundry instances
- Tests **permission filtering** with the `userId` parameter
- Uses a **custom test sequencer** to keep the correct execution order

## Prerequisites

Before running tests, you need:

1. **Relay Server**: The REST API relay server running (this project)
2. **Foundry Instances**: One or more Foundry VTT instances running with the REST API module installed
3. **Test Worlds**: Foundry worlds ready for testing (the tests create and delete entities)

## Environment Configuration

### Setting Up the Test Environment

Create a `.env.test` file based on the example:

```bash
cp .env.test.example .env.test
```

### Configuration Options

#### Required Settings

```bash
# Relay Server Configuration
TEST_BASE_URL=http://localhost:3010
TEST_API_KEY=your-relay-api-key-here

# Foundry Instance URLs
FOUNDRY_V12_URL=http://localhost:30012
FOUNDRY_V13_URL=http://localhost:30013

# Which versions to test (comma-separated)
TEST_FOUNDRY_VERSIONS=12,13
```

#### Session Mode: Existing Session (Recommended for Development)

An existing session is faster and does not need browser automation:

```bash
USE_EXISTING_SESSION=true

# Client IDs per version (get from /clients endpoint or browser console)
TEST_CLIENT_ID_V12=foundry-abc123
TEST_CLIENT_ID_V13=foundry-xyz789
```

:::note
When using existing sessions, the session endpoint tests (`session-endpoints.test.ts`) are automatically skipped since session creation/authentication is not needed.
:::

**How to get your client ID:**
1. Open Foundry in your browser and log in to a world as a GM
2. The REST API module will connect to the relay server
3. Visit `http://localhost:3010/clients` with your API key header to see connected clients
4. Or check the browser console for the client ID

:::caution Cookie Isolation
Browsers share cookies across localhost ports. This can cause authentication problems with existing sessions for more than one Foundry version in the same browser. Use different browser profiles or incognito windows for each Foundry version.
:::

#### Session Mode: Headless Automation (For CI/CD)

For automated testing, the framework can create headless browser sessions:

```bash
USE_EXISTING_SESSION=false

# Foundry login credentials
FOUNDRY_USERNAME=Gamemaster
FOUNDRY_PASSWORD=your-password
```

:::caution Known Limitation
Headless mode can fail when GMs are already connected to the Foundry world. Those GMs can keep "primary GM" status, and the relay connects to them instead of the headless session. Make sure no other GM client is connected during headless tests. A future update improves this.
:::

```bash

# Default world name
TEST_DEFAULT_WORLD=test-world

# Version-specific world names (optional)
FOUNDRY_V12_WORLD=test-world-v12
FOUNDRY_V13_WORLD=test-world-v13
```

#### Permission Filtering Tests (Optional)

To test `userId` permission filtering with a real non-GM player:

```bash
# Create a non-GM player in your Foundry world, then provide their ID or username
TEST_PLAYER_USER_ID_V12=Player1
TEST_PLAYER_USER_ID_V13=Player1
```

Without this, only invalid-userId error handling tests run. With it, additional tests verify:
- Search result filtering (player sees fewer results than GM)
- Write permission denial (player cannot update or delete GM-owned entities)
- Chat whisper visibility (player cannot see GM-only whispers)

## Running Tests

### Full Test Suite

```bash
pnpm test
```

This runs all integration tests in the correct order using a custom test sequencer.

### Dockerized Suite (Single Version)

```bash
scripts/test-docker.sh 13        # 11 | 12 | 13 | 14
```

Starts a self-contained Foundry (quicksilvervtt-lite) and relay stack in Docker. It waits for the world, runs the full suite, and then stops everything. Needs foundryvtt.com credentials in `.env.test.docker` (see the script header). Set `RELAY_HOST_PORT` if something already occupies 3010.

These variables are optional. The script header lists all of them.

| Variable | Default | Effect |
|----------|---------|--------|
| `FOUNDRY_IMAGE` | unset | A full image reference, for example `threehats/quicksilvervtt-lite@sha256:<digest>`. It replaces the tag, thus the run tests exactly that image. |
| `FOUNDRY_DOWNLOAD_LOCK` | unset | A lock file that the run holds while Foundry starts. Give the same file to each tool that downloads Foundry with one account. Then only one download runs at a time. `test-docker-multi.sh` and `test-matrix.sh` also use it. |
| `FOUNDRY_DOWNLOAD_LOCK_WAIT` | `3600` | The longest wait for the lock, in seconds. |
| `RELAY_WAIT` | `300` | The longest wait for the local relay, in seconds. |
| `LITE_SCHEMA` | unset | A quicksilvervtt-lite config schema file that replaces the pinned copy in `test/foundry-configs`. |

Each exit writes `test-results/harness-outcome.json`. Its `phase` field says where the run stopped: `prepare`, `stack`, `foundry`, `client` or `jest`.

### Dockerized Suite (All Versions)

```bash
scripts/test-all-versions.sh            # 12, 13, 14 sequentially
scripts/test-all-versions.sh 13 14      # explicit subset
```

Runs `test-docker.sh` per version with a `down -v` between versions. The Foundry data volume caches a per-major license signature that the next version must not reuse. The script prints a per-version summary after each run and finishes with a results table. The host caches the downloaded Foundry release zips (`test-results/foundry-cache/` by default, override with `FOUNDRY_CACHE_DIR`). Thus the wipes do not download again from foundryvtt.com, because repeated downloads trip their rate limit (429). The script skips versions whose Foundry image it cannot get, with a warning. Test failures on obtainable versions fail the run. Per-version logs land in `test-results/all-versions/`.

### Pinning the Foundry Build

```bash
scripts/test-docker.sh 14                            # the newest 14.x build, whichever it is
FOUNDRY_V14_BUILD=14.367 scripts/test-docker.sh 14   # exactly that build
```

A Foundry major has many builds. The `quicksilvervtt-lite` tag `14` moves to the newest build of major 14, thus an unpinned run tests the build that the tag held on the day of the run. `FOUNDRY_V<major>_BUILD` selects one exact build instead. It applies to `test-docker.sh`, `test-all-versions.sh`, `test-docker-multi.sh` and `test-matrix.sh`, and it is unset by default, so an existing command behaves as before.

| Variable | Default | Purpose |
| --- | --- | --- |
| `FOUNDRY_V11_BUILD` … `FOUNDRY_V14_BUILD` | unset | The exact Foundry build for that major, for example `14.367`. Unset keeps the bare major tag. |

The value must belong to the major it names. `FOUNDRY_V14_BUILD=13.351` stops the run with an error. The build must also have a `quicksilvervtt-lite` tag, or the image pull fails.

**What the run prints.** The header names the image tag, and the world reports its build as soon as it is active:

```
Foundry image: quicksilvervtt-lite:14 (unpinned — tracks the newest 14.x build)
...
Foundry build: 14.367
```

**What each cell records.** A captured matrix cell keeps a `_cell.json` next to its examples:

```json
{ "variant": "midi-off", "cell": "v14", "generation": 14, "foundry": "14.367", "pinned": null }
```

The cell name keeps the major (`v14`), because the major also names variables such as `FOUNDRY_V14_URL` and `TEST_CLIENT_ID_V14`, and `FOUNDRY_V14.367_URL` is not a legal variable name. `foundry` is the build that filled the cell, and `pinned` says if a person chose it. `pnpm docs:matrix-assets` copies both into the docs manifest, thus the version selector on the docs site labels each version with its build, as in `v14 (14.367)`.

**The drift warning.** The suite compares the build of the run against the build that the committed captures record. A difference prints a warning:

```
WARNING: Foundry build drift: docs/examples/matrix/midi-off/v14 records 14.365,
this run uses 14.367. Set FOUNDRY_V14_BUILD=14.367 to make the build an explicit
input, or recapture the cell.
```

The warning does not fail the run. It says that upstream moved the major tag. Then either pin the build, or capture the cell again.

### Database Backend (SQLite or Postgres)

```bash
scripts/test-docker.sh 13                       # SQLite (default)
DB_BACKEND=postgres scripts/test-docker.sh 13   # Postgres
POSTGRES_IMAGE_TAG=17 DB_BACKEND=postgres scripts/test-docker.sh 13   # Postgres 17 (the default is 16)
pnpm test:docker:postgres 13                    # the same, through pnpm
```

`DB_BACKEND` selects the database that the relay uses for the run. The default is `sqlite`, so an existing command behaves as before. `postgres` adds a `postgres:16` service from `docker-compose.postgres-test.yml`, sets `DB_TYPE=postgres` and `DATABASE_URL` on the relay, and deletes the database volume at teardown. One run thus cannot see the rows of the run before it.

The Postgres pass exercises the migrations and the SQL that differs between the two backends. It does four things that a SQLite run does not:

1. **Fresh schema.** The relay starts against an empty database, so `db.Migrate()` runs its create path. The harness then makes sure that the columns of this release are present.
2. **Upgrade path.** The harness takes the schema back to the 3.4.1 shape and restarts the relay. 3.4.1 is the last published release, so its schema is the only pre-upgrade state a real self-hosted relay can have: `ApiKeys` has no `keyPrefix` and holds the plaintext key next to its hash, `KeyRequests` has no `encryptedApiKey` columns, and there is no `Webhooks` table at all. The migrations must add the new columns, create the `Webhooks` table, fill in the key prefix, and replace the plaintext key. The harness checks each result, and it also checks that the old key still authenticates. It also seeds rows with the scope names that this release renamed. No published release wrote those names, so they stand for the development and staging databases of the maintainers; `POSTGRES_DEV_STATE=0` leaves them out.
3. **Gated Go tests.** `go test ./...` runs with `TEST_DATABASE_URL` set to the test server. `TestKeyScrubMigrationPostgres`, `TestScopeRenameMigrationPostgres`, `TestConnectionTokenDeleteOwnership_Postgres` and the `internal/model` Postgres tests skip without it. The harness stops the run if one of them reports a skip. `TEST_DATABASE_URL` names a second database (`relay_gotest`), not the relay database. The `internal/model` tests drop and rebuild the `Users` table on the database they connect to, which would destroy the relay schema. After the tests, the harness makes sure the relay schema is still whole.
4. **Suite on Postgres.** The full integration suite then runs against the relay as usual.

Captured examples stay with SQLite. A Postgres run copies `docs/examples` aside before the suite, and puts it back after. The committed captures thus do not churn. Set `EXAMPLES_READONLY=0` to let a Postgres run write them.

| Variable | Default | Purpose |
| --- | --- | --- |
| `DB_BACKEND` | `sqlite` | `sqlite` or `postgres` |
| `POSTGRES_HOST_PORT` | `55432` | Host port for the test server. The script goes up to the next free port if this one is busy. |
| `POSTGRES_TEST_USER` | `relay` | Database user |
| `POSTGRES_TEST_PASSWORD` | a new random value per run | Database password. It only takes effect on the first start of a data volume, so tear a `KEEP_RUNNING` stack down with `down -v` before the next run. |
| `POSTGRES_TEST_DB` | `relay_test` | Database name for the relay |
| `POSTGRES_GOTEST_DB` | `relay_gotest` | Database name for the Go tests |
| `POSTGRES_SCENARIO` | `both` | `fresh`, `upgrade` or `both` |
| `POSTGRES_DEV_STATE` | `1` | `0` drops the renamed-scope rows from the upgrade scenario |
| `POSTGRES_SKIP_GO_TESTS` | unset | `1` skips the gated Go tests |
| `EXAMPLES_READONLY` | `1` on Postgres | `0` lets the run write `docs/examples` |

### GPU or SwiftShader

```bash
scripts/test-docker.sh 13                # GPU (default)
TEST_GPU=off scripts/test-docker.sh 13   # SwiftShader
pnpm test:docker:nogpu 13                # the same, through pnpm
```

Foundry needs WebGL for its canvas. `TEST_GPU` selects how the two browsers in a run get it: the headless session of the relay, and the second Chrome that the cross-client suites start on the host.

- `on` (default): the relay keeps `CHROME_GPU_MODE=auto`, and the host Chrome gets `--use-gl=angle --use-angle=vulkan`. The relay falls back to SwiftShader if Chrome cannot start with the GPU.
- `off`: the relay gets `CHROME_GPU_MODE=swiftshader`, and the host Chrome gets `--enable-unsafe-swiftshader`. Use it on a host with no GPU.

The harness publishes the database port because the Go tests run on the host. `TEST_DATABASE_URL` points at that port. The port is published on `127.0.0.1` only: the database user is the initdb superuser.

### Staging Relay

The maintainers also have a harness that runs the suite against a remote staging relay. It is not part of the public setup.

### Test Matrix

```bash
scripts/test-matrix.sh                                 # the default shape
DB_BACKENDS="sqlite postgres" scripts/test-matrix.sh   # the full cross-product
pnpm test:matrix:postgres                              # every variant on Postgres
```

The matrix has three dimensions: module variant, Foundry version, and database backend. Version coverage does not depend on the backend, so the default shape does not run every cell twice:

- every variant on SQLite, across all the given versions;
- one added pass on Postgres, with the variant in `POSTGRES_VARIANT` (the first variant by default).

The default thus covers each variant/version cell on SQLite, and the Postgres migrations and SQL paths one time. It does not cover the other variants on Postgres. Use `DB_BACKENDS="sqlite postgres"` for that. `SKIP_POSTGRES=1` runs the SQLite sweep alone.

### Billing tests with Stripe test keys

The billing tests are a separate suite in `tests/billing`. They test the Stripe paths of the relay: the webhook `POST /api/webhooks/stripe` and the routes below `/api/subscriptions`. `pnpm test` and `scripts/test-docker.sh` do not run them.

```bash
pnpm test:billing
```

`scripts/test-billing.sh` starts Postgres and the relay in Docker (`docker-compose.billing.yml`, project `fvtt-relay-billing`, relay on host port `3011`). Then it runs Jest with `jest.billing.config.js` and removes the stack and its volumes. The suite needs no Foundry and no Stripe CLI. The tests read the Stripe events from `GET /v1/events` and deliver them to the relay webhook with a valid signature. Thus a test controls the order of the deliveries: it can send an old event again, and it can send the events in reverse order.

The suite has three groups:

| Group | Needs | Covers |
|-------|-------|--------|
| A | No Stripe account | Events that the test signs: a bad signature, a signature that is too old, an event type that the relay does not handle, an event of the other key mode (`livemode`), an event with no subscription, the body limit, and the status of a new account. With no key, it also checks that the relay logs the key fault at start and fires the alert `stripe_config_fault`. |
| B | `STRIPE_TEST_SECRET_KEY` | Real test-mode subscriptions: a new subscription, a failed payment at the renewal, an immediate cancel, a cancel at the end of the period, trials, the status `paused`, two subscriptions of one customer, a checkout request for an active account (409), an old event that comes again, events in reverse order, and the deleted event. Four cases use a Stripe test clock. |
| C | `STRIPE_TEST_KEY_NO_SUBSCRIPTION_READ` | The script starts the stack a second time with a key that cannot read subscriptions. A subscription event gets 500, and the relay log has the key fault. |

With no key, the script runs Group A only. The relay then gets the dummy key `sk_test_dummy`, which Stripe refuses. The script prints each group that it skipped, and the reason.

#### Make the keys

Use a Stripe sandbox (test mode). Do not use an account with live data.

1. Open the Stripe Dashboard and go to the sandbox.
2. Open **Developers > API keys**.
3. For Group B, copy the secret key (`sk_test_...`). This is the simplest key. As an alternative, select **Create restricted key** and give it these permissions:
   - Customers: Write
   - Subscriptions: Write
   - Payment Methods: Write
   - Checkout Sessions: Write
   - Events: Read
   - Test clocks: Write
   - Prices: Read, or Write if you do not set `STRIPE_TEST_PRICE_ID`
   - Products: Write, only if you do not set `STRIPE_TEST_PRICE_ID`
4. For Group C, select **Create restricted key** and keep **Subscriptions** at **None**. The other permissions have no effect on Group C.

If a restricted key cannot do a call, the error message from Stripe gives the name of the permission to add. The relay in the stack uses the same key as the tests.

#### Configuration

```bash
cp .env.test.billing.example .env.test.billing
```

| Variable | Necessary | Description |
|----------|-----------|-------------|
| `STRIPE_TEST_SECRET_KEY` | For Group B | A test key (`sk_test_` or `rk_test_`). |
| `STRIPE_TEST_PRICE_ID` | No | A recurring price of the sandbox. Without it, the script finds or makes a monthly price with the lookup key `relay_billing_test_monthly`. |
| `STRIPE_TEST_KEY_NO_SUBSCRIPTION_READ` | For Group C | A restricted test key (`rk_test_`) that cannot read subscriptions. |
| `RELAY_HOST_PORT` | No | The host port of the relay. The default is `3011`. The script refuses `3010`. |

Git ignores `.env.test.billing`. A value from the shell wins over a value in the file. The script refuses each key that does not start with `sk_test_` or `rk_test_`, and it does not print a key.

#### What the tests do in Stripe

The tests make and delete test-mode objects only: customers, subscriptions and test clocks. Each object has the metadata `relay_billing_test=<run ID>`. At the end of the run, also after a failure, the tests delete the customers and the test clocks. Stripe then cancels their subscriptions. Stripe cannot delete a price, thus the price with the lookup key `relay_billing_test_monthly` and its product stay in the sandbox for the next run.

The account addresses have the form `billing-<run ID>-<n>@example.com`. The tests send no personal data to Stripe.

The script saves the relay log in `test-results/billing-relay.log`. Set `BILLING_KEEP_STACK=1` to keep the stack after the run.

#### How an account gets a Stripe customer

Where possible, a test uses the normal path: `POST /api/subscriptions/create-checkout-session` makes the Stripe customer. The test does not open the checkout page, because that needs a browser. It makes the subscription with the Stripe API and a test card (`pm_card_visa`, `pm_card_chargeCustomerFail`).

A customer for a test clock must be made on the clock, thus the relay cannot make it. For those cases, and for the synthetic events of Group A, `linkStripeCustomer` in `tests/helpers/billingRelay.ts` writes the `stripeCustomerId` column with `psql` in the Postgres container of the stack. The relay has no route for this.

### Reverse proxy tests with Caddy and nginx

The proxy tests are a separate suite in `tests/proxy`. They put the relay behind Caddy, behind nginx and behind SWAG. They check what [Host Your Own Relay](./installation#https-with-a-reverse-proxy) tells about a reverse proxy, and the nginx site files of the [Relay + App + DNS Example](./relay-app-duckdns-example). `pnpm test` and `scripts/test-docker.sh` do not run them.

```bash
pnpm test:proxy
```

`scripts/test-proxy.sh` starts the stack of `docker-compose.proxy-test.yml` (project `fvtt-relay-proxytest`). Then it runs Jest with `jest.proxy.config.js` and removes the stack and its volumes. The suite needs Docker, and it needs no Foundry and no `.env.test`. One run takes approximately 7 minutes. The first run also downloads the images of SWAG and Pebble.

The stack has these services:

| Service | Function |
|---------|----------|
| `relay` | A relay with `TRUST_PROXY=true`, `FRONTEND_URL` and `ADMIN_SECURE_COOKIES=true` |
| `relay-plain` | A relay with none of these settings. It shows what the settings change |
| `caddy` | Caddy with `test/proxy/Caddyfile`: the Caddyfile of the docs with `tls internal`, and one site with no `tls internal` that gets its certificate through ACME |
| `nginx` | nginx with `test/proxy/nginx.conf`: the nginx lines of the docs in a full configuration, and servers that change one line each |
| `swag` | The `linuxserver/swag` image with the site files of the contributor guide. The script copies them from `documentation/full_docker_example` and puts a local name in place of the DuckDNS name. certbot in the container gets the certificate with `VALIDATION=http`, as the guide tells |
| `pebble` | [Pebble](https://github.com/letsencrypt/pebble), the ACME test server of Let's Encrypt. Caddy and SWAG get certificates from it |
| `acme-shim` | nginx with `test/proxy/acme-shim.conf`. SWAG has no setting for a different ACME server, thus the name of the Let's Encrypt staging server is an alias of this container in the test network. It sends the requests to Pebble |
| `client-a` to `client-f` | Containers with fixed addresses. A test sends a login from one of them, thus the proxy sees a known client address |

No relay port is open on the host. The tests reach the relays only through the proxies, which listen on `127.0.0.1`. The names of the proxy sites end in `.proxytest.test`. The tests resolve these names to `127.0.0.1` themselves, and they check each certificate against the CA of its proxy. No request of the suite goes to Let's Encrypt or to DuckDNS.

The suite has no Foundry world. Where a route needs a connected world, a WebSocket of the test connects to `/relay` with the connection token of a pairing, as the module does. This stand-in world answers only the upload request.

For Caddy, for nginx and for SWAG, the suite checks:

| Subject | Check |
|---------|-------|
| HTTPS | `/api/health`, the dashboard page and the admin page answer through the proxy with a valid certificate |
| Sessions | A user login and a session route. An admin login, the `__Host-` cookie with the `Secure` flag, and an admin route |
| Links | With `FRONTEND_URL`, the pairing link and the key approval link start with it. Without it, they have the public name and port of the proxy and `https`. Behind SWAG they have no port, because SWAG sends `Host $host` |
| `/ws/api` | The `connected` message for a scoped key, a `ping`, and the close code `4002` with its reason for a bad key, for a key with no connected world, and for a connection token |
| `/relay` | The first-message auth with the token of a pairing gives `auth-success`. A bad token gets the close code `1008`. A `token` URL parameter gets `400` |
| Event stream | The first event of `/hooks/subscribe` comes immediately |
| Upload | A 20 MB body of `POST /upload` arrives complete at the stand-in world. With no `path`, the answer is the `400` of the relay and not a `413` of the proxy |
| Idle connections | An event stream and two WebSocket connections stay open for 50 seconds with no traffic but the keepalive and the ping of the relay |
| Client address | With `TRUST_PROXY`, the sixth login from one client address gets `429` and a different address is not limited. A client cannot leave the limit with its own `X-Forwarded-For` or `X-Real-IP`. Without `TRUST_PROXY`, all clients behind the proxy share one limit |

For nginx only, the suite also checks what occurs without the lines of the docs: the `413` page of nginx for a 2 MB upload, a WebSocket that does not open, an event stream that gives no byte, and a link with no port when the configuration has `Host $host`. A server with `proxy_read_timeout 25s` keeps the idle connections open for 50 seconds, and a server with `proxy_read_timeout 5s` cuts an idle event stream.

The suite also checks the certificates from the ACME server:

- Caddy gets a certificate for the site that has only the Caddyfile lines of the docs, and the relay answers through that site. The certificate is from Pebble and not from the CA of `tls internal`.
- certbot in SWAG gets one certificate for the two names of the site files. The script then restarts SWAG one time, as the guide does after it adds the site files.
- The site files in the page of the guide and in `documentation/full_docker_example` are the same.

Pebble is not Let's Encrypt, and the suite uses no DuckDNS name. Thus the suite does not check that your DNS name and your router let Let's Encrypt reach port `80`.

#### Configuration

| Variable | Description |
|----------|-------------|
| `PROXY_CADDY_PORT` | The host port of Caddy. The default is `8441`. The script refuses `3010` |
| `PROXY_NGINX_PORT` | The host port of nginx. The default is `8442`. The script refuses `3010` |
| `PROXY_SWAG_PORT` | The host port of SWAG. The default is `8443`. The script refuses `3010` |
| `PROXY_TEST_SUBNET` | The first three numbers of the `/24` Docker network of the stack. The default is `10.213.77`. Change it if a network on your machine uses this range |
| `PROXY_KEEP_STACK` | `1` keeps the stack after the run |
| `PROXY_COMPOSE_PROJECT` | The Docker Compose project name. The default is `fvtt-relay-proxytest`. Two runs at the same time need different names, ports and subnets |

The script stops if one of the three ports is in use. Arguments go to Jest, for example `pnpm test:proxy -t "login limit"`. A test of the login limit needs the tests before it in the file, thus run a full `describe` group and not one test.

The script saves the logs of the relays and the proxies in `test-results/proxy/`. It makes the certificates of nginx and of `acme-shim` with `openssl` for each run, in `test-results/proxy/certs/`.

### What Happens During a Test Run

1. **Session Setup** (`session-endpoints.test.ts`)
   - Creates or validates Foundry sessions
   - Stores client IDs, session data, and system IDs for other tests

2. **Entity Creation** (`entity-endpoints.test.ts`)
   - Fetches entity data from system compendiums (e.g., `dnd5e.heroes` for actors)
   - Falls back to minimal `type: 'base'` entities if compendium lookup fails
   - Creates test actors, items, journals, macros
   - Registers entities for automatic cleanup

3. **Auth Validation** (`auth-requirements.test.ts`)
   - Dynamically scans all route files for endpoints
   - Verifies API key and clientId requirements on every endpoint

4. **Scene + Canvas** (`scene-endpoints.test.ts`, `canvas-endpoints.test.ts`)
   - Creates and activates a test scene
   - Tests full CRUD on all 8 canvas document types (tokens, tiles, drawings, lights, sounds, notes, templates, walls)
   - Creates a persistent token for utility/encounter tests

5. **Core Functionality Tests**
   - Structure, search, roll (including SSE streaming), sheet, macro endpoints
   - Utility endpoints (select, players, world info, token movement, measure distance)
   - Encounter management (uses persistent token on the test scene, and rolls initiative when compendium actors are available)
   - File system operations (upload, download, browse)
   - Chat (including SSE streaming, whisper, flush)
   - Playlist control and sound playback

6. **Permission Filtering** (`permission-filtering.test.ts`)
   - Dynamically scans route files for all endpoints accepting `userId`
   - Tests invalid userId rejection on every endpoint
   - Tests player permission scoping (if `TEST_PLAYER_USER_ID` is configured)

6b. **Feature Tests**
   - Scoped API key management and auto-routing
   - Hook and combat event subscriptions (WebSocket)
   - Scene screenshots and raw background images
   - User CRUD operations
   - WebSocket API relay

7. **System-Specific Tests** (`dnd5e-endpoints.test.ts`)
   - Only runs on Foundry instances with the matching system
   - Sets up system-specific test data (gives actor spells and consumables from compendiums)
   - Tests actor details, modify experience, use abilities/spells/items
   - Skill checks, ability saves, death saves, short/long rest
   - Concentration tracking and saves
   - Inventory management (equip, attune, transfer currency)

8. **Cleanup** (`cleanup-entities.test.ts`, `scene-cleanup.test.ts`, `end-sessions.test.ts`, `world-switch.test.ts`, `auth-cleanup.test.ts`)
   - Deletes all created test entities
   - Restores the original active scene and deletes the test scene
   - Closes headless sessions (if applicable)

### Running Specific Tests

:::caution Test Dependencies
You cannot run most test files individually. Tests depend on shared state (client IDs, entity UUIDs) from earlier tests in the sequence. For example, `entity-endpoints.test.ts` needs `session-endpoints.test.ts` to run first and set up the client ID.

**Always run the full test suite with `pnpm test`** to keep the correct test order and state management.

A future update can improve this.
:::

```bash
# Run the full test suite
pnpm test
```

### Skipping Cleanup (For Debugging)

To keep test entities for inspection:

```bash
SKIP_CLEANUP=true pnpm test
```

### Validate Setup

Before running full tests, validate your configuration:

```bash
node scripts/validate-setup.js
```

This checks:
- The `.env.test` file exists and has the required variables
- Relay server connectivity (at `TEST_BASE_URL`)
- Foundry instance availability (for each `FOUNDRY_VX_URL`)
- API key authentication

## Test Architecture

### Directory Structure

```
tests/
├── integration/                        # API integration tests
│   ├── session-endpoints.test.ts       # Session management (runs first)
│   ├── client-endpoints.test.ts        # Connected client listing
│   ├── entity-endpoints.test.ts        # Entity CRUD (creates test data)
│   ├── auth-requirements.test.ts       # Auth validation (scans all routes)
│   ├── auth-endpoints.test.ts          # Auth endpoint CRUD tests
│   ├── scene-endpoints.test.ts         # Scene CRUD + activate test scene
│   ├── canvas-endpoints.test.ts        # All canvas document types
│   ├── structure-endpoints.test.ts     # World structure queries
│   ├── search-endpoints.test.ts        # Search functionality
│   ├── roll-endpoints.test.ts          # Dice rolling + SSE streaming
│   ├── sheet-endpoints.test.ts         # Actor sheet screenshots
│   ├── macro-endpoints.test.ts         # Macro execution
│   ├── utility-endpoints.test.ts       # Utility endpoints (select, players, world-info, etc.)
│   ├── encounter-endpoints.test.ts     # Combat/encounters
│   ├── fileSystem-endpoints.test.ts    # File operations
│   ├── chat-endpoints.test.ts          # Chat messages + SSE streaming
│   ├── permission-filtering.test.ts    # userId permission scoping
│   ├── scoped-keys-endpoints.test.ts   # Scoped API key CRUD + auto-routing
│   ├── playlist-endpoints.test.ts      # Playlist control + sound playback
│   ├── hooks-subscribe.test.ts         # Hook event subscriptions (SSE/WS)
│   ├── combat-subscribe.test.ts        # Combat event subscriptions (WS)
│   ├── scene-image.test.ts             # Scene screenshots + raw backgrounds
│   ├── user-endpoints.test.ts          # User CRUD (self-contained)
│   ├── websocket-api.test.ts           # Raw WebSocket API relay
│   ├── effects-endpoints.test.ts       # ActiveEffect CRUD + status effects list
│   ├── dnd5e-endpoints.test.ts         # D&D 5e system tests (includes concentration + inventory)
│   ├── cleanup-entities.test.ts        # Deletes test entities
│   ├── scene-cleanup.test.ts           # Restores original scene
│   ├── end-sessions.test.ts            # Session cleanup
│   ├── world-switch.test.ts            # Two worlds in one browser (stops the world, so it runs after the sessions end)
│   └── auth-cleanup.test.ts            # Auth test user cleanup
├── helpers/                            # Test utilities
│   ├── apiRequest.ts                   # HTTP request helper
│   ├── captureExample.ts               # Documentation capture (HTTP)
│   ├── captureWsExample.ts             # Documentation capture (WebSocket)
│   ├── compendiumData.ts               # Compendium entity fetching
│   ├── endpointMetadata.ts             # Dynamic endpoint discovery
│   ├── globalVariables.ts              # Cross-file state
│   ├── multiVersion.ts                 # Multi-version test runner
│   ├── systemSetup.ts                  # Per-system test data setup
│   ├── testEntities.ts                 # Entity lifecycle management
│   ├── testSequencer.ts                # Test execution order
│   ├── testVariables.ts                # Environment variables
│   └── wsClient.ts                     # WebSocket test client
├── setup.ts                            # Jest setup (loads .env.test)
└── globalTeardown.ts                   # Cleanup after all tests
```

### Test Execution Order

Tests run in a specific order defined in `tests/helpers/testSequencer.ts`. The order follows these phases:

1. **Session Setup** - Creates/validates Foundry sessions
2. **Entity Creation** - Creates test actors, items, journals, etc. (compendium-sourced when possible)
3. **Auth Validation** - Verifies authentication requirements
4. **Scene + Canvas** - Creates a test scene, activates it, tests canvas CRUD for all document types
5. **Core Functionality** - Tests all remaining API endpoints (structure, search, roll, sheet, macro, utility, encounter, fileSystem, chat)
6. **Permission Filtering** - Tests userId validation and player permission scoping
7. **System-Specific** - D&D 5e tests (only on dnd5e systems)
8. **Cleanup** - Deletes test entities, restores original scene, closes sessions

:::caution Important
You **must** add new test files to `TEST_ORDER` in `testSequencer.ts` at a suitable position. Tests that are not in this array do not run as part of the suite. See the actual file for the current test order.
:::

## Test Helpers

### Multi-Version Testing (`multiVersion.ts`)

Run tests across all configured Foundry versions:

```typescript
import { forEachVersion } from '../helpers/multiVersion';

forEachVersion((version, getClientId) => {
  describe(`/my-endpoint (v${version})`, () => {
    test('GET /my-endpoint', async () => {
      const clientId = getClientId();
      // ... test code
    });
  });
});
```

For system-specific tests:

```typescript
import { forEachVersionWithSystem } from '../helpers/multiVersion';

forEachVersionWithSystem('dnd5e', (version, getClientId) => {
  describe(`D&D 5e tests (v${version})`, () => {
    // Only runs on clients with dnd5e system
  });
});
```

### Compendium Data (`compendiumData.ts`)

Fetch properly initialized entity data from the compendiums of the active system:

```typescript
import { fetchCompendiumEntityData } from '../helpers/compendiumData';

// Fetch any actor from the system's compendiums
const actorData = await fetchCompendiumEntityData(version, 'Actor');

// Fetch from a specific pack
const heroData = await fetchCompendiumEntityData(version, 'Actor', {
  packFilter: 'heroes',
});

// Fetch a specific entry by name
const spellData = await fetchCompendiumEntityData(version, 'Item', {
  packFilter: 'spells',
  entryFilter: 'fireball',
});
```

Compendium data is:
- **Cached** per version+entityType+options (one `/structure` call per combination per run)
- **Cleaned** for creation (`_id`, `_stats`, `folder`, `ownership`, `flags` removed)
- **Prefixed** with `test-` in the name for identification
- **System-agnostic** — works with any system (dnd5e, pf2e, etc.) by filtering packs by `systemId`

### System Setup (`systemSetup.ts`)

Set up system-specific test data on actors (spells, consumables, etc.):

```typescript
import { setupSystemTestData } from '../helpers/systemSetup';

const result = await setupSystemTestData(version, actorUuid);
// result: { spellName: 'Acid Splash' | null, consumableName: 'Potion of Healing' | null }
```

To add support for a new system, add a `SystemTestConfig` entry to the `SYSTEM_CONFIGS` map in `systemSetup.ts`:

```typescript
const pf2eConfig: SystemTestConfig = {
  id: 'pf2e',
  compendiumPacks: { actors: 'heroes', spells: 'spells-srd', consumables: 'equipment-srd' },
  giveSpell: async (version, actorUuid) => { /* pf2e-specific logic */ },
  giveConsumable: async (version, actorUuid) => { /* pf2e-specific logic */ },
};
SYSTEM_CONFIGS['pf2e'] = pf2eConfig;
```

### Entity Management (`testEntities.ts`)

Create test entities with automatic cleanup. Actors and Items are automatically sourced from system compendiums when available, falling back to minimal `type: 'base'` entities:

```typescript
import { createTestEntities, getEntityUuid } from '../helpers/testEntities';

// Create multiple entities (actors/items auto-sourced from compendiums)
await createTestEntities(version, [
  { key: 'primary', entityType: 'Actor', captureForDocs: true },
  { key: 'secondary', entityType: 'Actor' },
  { key: 'expendable', entityType: 'Actor' },  // For delete tests
], { capturedExamples });

// Later, retrieve the UUID
const actorUuid = getEntityUuid(version, 'Actor', 'primary');
```

Entity types supported:
- `Actor`, `Item`, `JournalEntry`, `Scene`, `Macro`, `RollTable`, `Playlist`

### API Request Helper (`apiRequest.ts`)

Make API requests with a configuration:

```typescript
import { ApiRequestConfig, makeRequest, replaceVariables } from '../helpers/apiRequest';
import { testVariables } from '../helpers/testVariables';

const requestConfig: ApiRequestConfig = {
  url: {
    raw: '{{baseUrl}}/get',
    host: ['{{baseUrl}}'],
    path: ['get'],
    query: [
      { key: 'clientId', value: '{{clientId}}' },
      { key: 'uuid', value: 'Actor.abc123' }
    ]
  },
  method: 'GET',
  header: [
    { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
  ]
};

const resolvedConfig = replaceVariables(requestConfig, testVariables);
const response = await makeRequest(resolvedConfig);
```

### Global Variables (`globalVariables.ts`)

Share state across test files using file-based persistence:

```typescript
import { setGlobalVariable, getGlobalVariable } from '../helpers/globalVariables';

// Store a value
setGlobalVariable('13', 'clientId', 'foundry-abc123');

// Retrieve it in another test file
const clientId = getGlobalVariable('13', 'clientId');
```

### Capturing Examples (`captureExample.ts`)

Capture API requests and responses for documentation:

```typescript
import { captureExample, saveExamples } from '../helpers/captureExample';

const captured = await captureExample(
  requestConfig,
  testVariables,
  '/my-endpoint - Description'
);

// Assertions on the captured response
expect(captured.response.status).toBe(200);

// Save examples for documentation generation
capturedExamples.push(captured);

afterAll(() => {
  saveExamples(capturedExamples, 'docs/examples/my-examples.json');
});
```

Captured examples include auto-generated code snippets in:
- JavaScript (fetch)
- TypeScript (axios)
- Python (requests)
- cURL
- Emojicode (for fun!)

## Writing New Tests

### Basic Test Structure

```typescript
/**
 * @file my-endpoints.test.ts
 * @description My Endpoint Tests
 * @endpoints GET /my-endpoint, POST /my-endpoint
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig } from '../helpers/apiRequest';
import { testVariables, setVariable } from '../helpers/testVariables';
import { captureExample, saveExamples } from '../helpers/captureExample';
import { forEachVersion } from '../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

describe('My Endpoint', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../docs/examples/my-examples.json');
    saveExamples(capturedExamples, outputPath);
  });

  forEachVersion((version, getClientId) => {
    describe(`/my-endpoint (v${version})`, () => {
      test('GET /my-endpoint', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          // ... request configuration
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/my-endpoint'
        );
        capturedExamples.push(captured);

        // Assertions
        expect(captured.response.status).toBe(200);
      });
    });
  });
});
```

### Adding to Test Order

Add your test file to `tests/helpers/testSequencer.ts` in the `TEST_ORDER` array at an appropriate position:

- Add **after** any tests that create data your tests depend on
- If your tests need canvas documents (tokens, lights, walls), add them **after** `scene-endpoints.test.ts` and **before** `scene-cleanup.test.ts`
- System-specific tests go in the "System-specific" block of `TEST_ORDER` (after the core endpoints, before cleanup)
- Add **before** cleanup tests (`cleanup-entities.test.ts`, `scene-cleanup.test.ts`, `end-sessions.test.ts`)

:::caution Important
Tests that are not in `TEST_ORDER` do not run as part of `pnpm test`.
:::

### Adding a System-Specific Test

1. Create `tests/integration/system/mysystem-endpoints.test.ts` using `forEachVersionWithSystem('mysystem', ...)`
2. Add a system config to `tests/helpers/systemSetup.ts` in the `SYSTEM_CONFIGS` map
3. Add the test file to the "System-specific" block of `TEST_ORDER`
4. The test auto-skips on Foundry instances that do not have your system

## Documentation Generation

### Capturing Examples During Tests

Tests automatically capture API examples when they call `captureExample()`. The examples go to `docs/examples/`.

### Generating API Documentation

```bash
# Generate API docs from route files
pnpm docs:generate

# Update docs with captured examples
pnpm docs:examples

# Full documentation update
pnpm docs:update

# Full documentation update and build (does all of the above + builds the site)
pnpm docs:full
```

The doc generator automatically expands parameterized routes (like `/canvas/:documentType`) into concrete endpoints (e.g., `/canvas/tokens`, `/canvas/walls`, etc.) using the `ROUTE_PARAM_EXPANSIONS` table in `generateApiDocs.js`.

:::caution Documentation Changes
Test runs capture real API responses and update the `docs/examples/*.json` files. This regenerates code examples with current response data. It can modify documentation for endpoints that you did not touch.

**Before you commit**, discard changes to documentation files for endpoints outside your work:
```bash
# Review what changed
git diff docs/

# Discard changes to files you didn't intentionally modify
git checkout docs/examples/entity-examples.json  # example
```

Only commit documentation changes that are relevant to your PR.
:::

### Building Documentation Site

```bash
# Install docs dependencies
pnpm docs:install

# Build docs site
pnpm docs:build
```

## Troubleshooting

### Common Issues

**"No clientId found for version X"**
- Make sure the session tests ran successfully
- Check that `USE_EXISTING_SESSION` is properly set
- Verify `TEST_CLIENT_ID_VX` environment variable

**"Invalid client ID"**
- The Foundry client possibly disconnected
- Restart Foundry and re-run tests
- Check relay server logs for connection issues

**"Session creation failed"**
- Make sure Foundry runs with the world open
- Check username/password credentials
- Make sure no popup dialog blocks the page

**"Request timed out" (408)**
- Increase timeout in test: `}, 30000);`
- Check network connectivity between relay and Foundry
- Verify the REST API module is active in Foundry
- For system-specific tests: rebuild the Foundry module and refresh the page

**"User not found" on permission tests**
- The `TEST_PLAYER_USER_ID` must match a real Foundry user ID or username
- Check the `/players` endpoint to see available users

**Compendium data not loading**
- Session tests must run first (they store `systemId`)
- Check that the Foundry world has system compendium packs
- Look for `⚠ No compendiumPacks` warnings in test output

**Cookie isolation issues (multi-version testing)**
- Use different browser profiles for each Foundry version
- Or use headless mode (`USE_EXISTING_SESSION=false`)

### Debugging

:::tip Debugging with Examples
Check the `docs/examples/` folder to see the full requests, responses, and auto-generated code examples captured during tests. This is very helpful for debugging API issues.
:::

### Browser Console Logging

To debug headless session problems, capture the console output of the browser to log files. Set the `CAPTURE_BROWSER_CONSOLE` environment variable:

```bash
CAPTURE_BROWSER_CONSOLE=debug pnpm test
```

Valid levels (each includes levels above it):
- `error` — page errors and failed requests only
- `warn` — warnings + errors
- `debug` — all console output

The relay writes logs to `data/browser-logs/` with filenames like `{world}_{username}_{foundryVersion}_{timestamp}.log`. A new session automatically removes the previous logs for the same world and username.

You can also pass `captureBrowserConsole` in the request body of `POST /start-session` to enable logging for individual sessions.

### Debugging Test Output

After running tests, check the generated outputs for debugging:

**Test Reports** (generated in `test-results/`):
- `test-report.html` - Visual HTML report of all test results
- `junit.xml` - JUnit format report for CI/CD integration

**Captured Examples** (generated in `docs/examples/`):
- JSON files containing full request/response data for each endpoint
- Auto-generated code snippets (JavaScript, Python, cURL, etc.)
- Useful for verifying API behavior and debugging failures

:::note
The `tests/.global-vars.json` file stores state during test execution but is automatically deleted after tests complete.
:::

## Best Practices

1. **Use semantic entity keys**: `primary`, `secondary`, `expendable` instead of `test1`, `test2`
2. **Always register for cleanup**: Use `createTestEntities()` to automatically track entities
3. **Capture examples for docs**: Use `captureExample()` for endpoints that need documentation
4. **Test all versions**: Use `forEachVersion()` to confirm compatibility
5. **Extended timeouts**: Use longer timeouts for complex operations: `}, 30000);`
6. **Descriptive assertions**: Test specific response properties, not just status codes
7. **Data-driven tests**: Use tables/loops for endpoints with multiple variants (see canvas tests)
8. **Graceful degradation**: System-specific tests should skip gracefully when data is not available

## Test Data and Entities

Write test files by hand, following an existing suite in `tests/integration/` and the
[Writing New Tests](#writing-new-tests) guide above. For dynamic values, use the helpers
rather than hard-coded ids:

- `getEntityUuid(version, 'Actor', 'primary')` gets a UUID from the test entities
- `getGlobalVariable(version, 'key')` gets a value another test stored
- `setGlobalVariable(version, 'key', value)` stores a value for other tests

### Creating Additional Test Entities

If your tests need specific entities that do not exist, add them in `entity-endpoints.test.ts`:

```typescript
await createTestEntities(version, [
  { key: 'my-special-actor', entityType: 'Actor', data: { /* custom data */ } },
], { capturedExamples });
```

These entities will be automatically cleaned up after tests complete.

## Useful Resources

- **Foundry VTT API Documentation**: [https://foundryvtt.com/api/](https://foundryvtt.com/api/)
- **Project Discord**: [https://discord.gg/U634xNGRAC](https://discord.gg/U634xNGRAC)
- **Contributing Guide**: [Contributing Documentation](./contributing.md)
