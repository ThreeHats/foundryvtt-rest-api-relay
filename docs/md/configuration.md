---
id: configuration
title: Server Configuration
sidebar_position: 10
---

# Server Configuration

You configure the relay with environment variables. Copy `.env.example` to `.env` and change it for your setup.

An on/off variable accepts `true`, `1`, `yes` and `on` for on, and `false`, `0`, `no` and `off` for off, in upper or lower case. An empty value gives the default. For each other value, and for a number that the relay cannot read, the relay uses the default and writes a warning to the log with the name of the variable. The relay does not stop for such a value.

---

## Core

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `3010` | Port the server listens on |
| `APP_ENV` | `development` | Environment mode. Set to `production` for live deployments. It makes admin sessions shorter and turns off `RETURN_RESET_TOKEN`. It does not change the database connection: for TLS to PostgreSQL, add `sslmode=require` to `DATABASE_URL` |
| `DB_TYPE` | `sqlite` | Database backend: `sqlite` (default, self-hosted) or `postgres` (production/scaled) |
| `DATABASE_URL` | none | PostgreSQL connection string. Required when `DB_TYPE=postgres`. Example: `postgresql://user:pass@host:5432/db` |
| `LOG_LEVEL` | `info` | Zerolog log level: `debug`, `info`, `warn`, `error` |
| `DATA_DIR` | `../data` | Directory for persistent data (SQLite DB, browser logs). It is relative to the working directory, thus a server started in `go-relay/` writes to the `data/` folder of the project. It resolves to an absolute path at startup. The Docker image sets `/app/data` |
| `SQLITE_PATH` | `<DATA_DIR>/relay.db` | Override the SQLite file path. Only used when `DB_TYPE=sqlite` |

---

## Auth & Registration

| Variable | Default | Description |
|----------|---------|-------------|
| `ADMIN_EMAIL` | none | If set, the relay creates this admin account at startup if the account does not exist |
| `ADMIN_PASSWORD` | none | Password for the auto-created admin account |
| `ADMIN_PASSWORD_RESET` | none | Recovery for a lost admin password when the relay has no SMTP. At startup, the relay sets the password of the existing admin account in `ADMIN_EMAIL` to this value and ends each session of that account. The value must obey the password rules of registration: 8 characters or more, with an uppercase letter, a lowercase letter and a number. The relay applies one value one time. A restart with the same value does not change the password again, thus a later change in the dashboard stays. Remove the variable after the restart, because it holds the password in plain text. The relay logs an error and starts as usual when the value is not valid or the account is not an admin |
| `DISABLE_REGISTRATION` | `false` | When set, new users cannot register |
| `CREDENTIALS_ENCRYPTION_KEY` | none | AES-256 key that encrypts the stored Foundry credentials and the webhook signing secrets. When it is absent, the relay generates one and saves it in `<DATA_DIR>/.secrets.env`. Generate: `openssl rand -hex 32` |
| `RETURN_RESET_TOKEN` | `false` | **Testing only.** The response of `POST /auth/forgot-password` gives the raw password reset token. The variable has an effect only when `APP_ENV` is `development` or `test`. With each other value, the relay ignores it and logs a warning |
| `BLOCKED_EMAIL_DOMAINS` | none | Comma-separated list of extra email domains to refuse at registration. The relay adds them to the built-in disposable-domain list |
| `CONNECTION_TOKEN_BIND_GRACE_MINUTES` | `60` | How long a connection token can stay unbound to a world. An unbound token takes the id of the first world that uses it, thus it can claim any world of the account until it binds. Each flow that mints a token uses it at once. A pairing binds at mint time, and a headless token connects in seconds. The relay refuses an older unbound token, and its world must pair again. `0` turns the check off |

---

## Admin Dashboard

[Admin Panel](./admin-panel) tells how to make the admin account and how to use the panel.

| Variable | Default | Description |
|----------|---------|-------------|
| `ADMIN_JWT_SECRET` | generated | JWT signing secret for admin sessions. When it is absent, the relay generates one and saves it in `<DATA_DIR>/.secrets.env`. All instances of a deployment must use the same value. Generate: `openssl rand -base64 32` |
| `ADMIN_ALLOWED_IPS` | none (allow all) | Comma-separated IP allowlist for the `/admin` routes. Example: `127.0.0.1,10.0.0.5`. An empty list leaves `/admin` open, which keeps its own gates: a session cookie, CSRF, and a login slow-down. The relay ignores an entry that is not an IP address or a CIDR range and logs a warning for it. If the variable is set and no entry is valid, the relay refuses each `/admin` request with 403 and logs an error at startup. On Fly.io, `fdaa::/16` lets only the private network in. Reach `/admin` with `flyctl proxy` |
| `ADMIN_INTERNAL_PORT` | `0` (disabled) | If set, opens a second listener on this port. It serves the same routes as the public port, plus the Prometheus `/metrics` endpoint. `/metrics` is on this listener alone, thus an unset `ADMIN_INTERNAL_PORT` gives no Prometheus endpoint at all. The second listener does not hide `/admin`: the public port still serves it, behind the session cookie, CSRF and login slow-down. Bind the port to a private network (Fly.io private networking, a Docker network, or a firewall rule) |
| `ADMIN_SESSION_MAX_HOURS` | `8` | Maximum admin session duration in hours. In dev mode, the JWT TTL is the full window. You do not have to log in again in this window |
| `ADMIN_AUDIT_LOG_RETENTION_DAYS` | `90` | How many days to keep admin audit log entries |
| `ADMIN_LOGIN_RATE_LIMIT` | `10` | Max admin login attempts per IP per 15-minute window |
| `ADMIN_LOCKOUT_THRESHOLD` | `10` | Failed logins for one account from one source address before the relay slows that pair down. After that, each failed login gets 429 until the window ends. A correct password is never refused, and it clears the count |
| `ADMIN_LOCKOUT_MINUTES` | `30` | Length (minutes) of the slow-down window |
| `ADMIN_ACCOUNT_FAILURE_THRESHOLD` | `10` | Failed logins for one account, counted across every source address, before the relay delays each failed answer and raises an alert. It catches a guess that comes from many addresses, which the per-address slow-down does not see. `0` turns the count off |
| `ADMIN_ACCOUNT_FAILURE_WINDOW_MINUTES` | `15` | Length of the window in minutes for the count above. A correct login clears the count |
| `ADMIN_SECURE_COOKIES` | `false` | Set to `true` to enable the `Secure` cookie flag and `__Host-` prefix for the admin session cookie. This works only when the relay serves the admin panel over HTTPS. The default is `false`, thus plain HTTP self-hosted deployments work with no change |
| `ADMIN_ENABLE_TEST_RUNNER` | `false` | Set to `true` to let the admin panel start the test suites with `POST /admin/api/tests/run` and `POST /admin/api/tests/docs/run`. Both routes give `403` while it is off. It starts a process on the host. Thus, when it is on, an admin session can run commands on the host. Keep it off on a relay you do not develop on |

---

## API Usage Limits

:::info Self-hosted deployments
In the Docker image, the monthly limit is **`0` (unlimited)** by default. Set it only if you want a quota on your own instance. When `STRIPE_SECRET_KEY` is not set, the relay hides the subscription UI (plan badge, upgrade button). You do not have to configure this.
:::

| Variable | Default (Docker) | Description |
|----------|---------|-------------|
| `MONTHLY_REQUEST_LIMIT` | `0` (unlimited) | Monthly request quota for free-tier users, for HTTP requests and `/ws/api` request actions together. `0` = unlimited. Paid subscribers (Stripe active) are always unlimited. The commercial hosted relay uses `5000` |
| `AUDIT_LOG_MAX_ROWS` | `50000` | Row cap for the API-call audit log (`GET /audit-log`). The hourly cron prunes the oldest entries beyond the cap |

---

## Log Retention

| Variable | Default | Description |
|----------|---------|-------------|
| `CONNECTION_LOG_RETENTION_DAYS` | `90` | How many days to keep world connection log entries |
| `REMOTE_REQUEST_LOG_RETENTION_DAYS` | `30` | How many days to keep cross-world request log entries |
| `MODULE_EVENT_LOG_RETENTION_DAYS` | `7` | How many days to keep module event log entries |

---

## Rate Limiting

All rate limiters are per-IP unless noted. The next section tells which address counts as the IP.

| Variable | Default | Window | Applies to |
|----------|---------|--------|------------|
| `PER_MINUTE_REQUEST_LIMIT` | `300` | 1 min | Per-API-key burst limit on all API endpoints and on each request action of `/ws/api`. Set to `0` to disable. `docker-compose.local.yml` sets `0` when the variable is absent |
| `AUTH_RATE_LIMIT` | `5` | 15 min | Register, login, regenerate-key endpoints |
| `PASSWORD_RESET_RATE_LIMIT` | `3` | 1 hour | Forgot-password / reset-password endpoints |
| `ACCOUNT_MGMT_RATE_LIMIT` | `10` | 1 hour | Change-password, delete-account, export-data endpoints |
| `PAIRING_RATE_LIMIT` | `10` | 15 min | Relay-to-Foundry pairing attempts |
| `KEY_REQUEST_RATE_LIMIT` | `20` | 15 min | Scoped key approval flow submissions |
| `KEY_REQUEST_STATUS_RATE_LIMIT` | `120` | 1 min | Status polls on a pending key request (`GET /auth/key-request/:code/status`) |
| `PAIR_REQUEST_STATUS_RATE_LIMIT` | `120` | 1 min | Status polls on a pending pair request (`GET /auth/pair-request/:code/status`) |
| `PROBE_RATE_LIMIT` | `60` | 1 min | Active-connection probe requests |

### Which address counts as the client IP

| Variable | Default | Description |
|----------|---------|-------------|
| `TRUST_PROXY` | `false` | Set to `true` behind one reverse proxy. The relay then reads the client IP from the last entry of `X-Forwarded-For`, which is the address that the proxy appended. It ignores the other entries, `True-Client-IP` and `X-Real-IP`. The proxy must append the client address to `X-Forwarded-For` (nginx: `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;`). A proxy that sets only `X-Real-IP` passes the `X-Forwarded-For` of the client through, and that is not safe. With two proxies in sequence (a CDN, then nginx), the relay sees the address of the first proxy, thus each client behind the CDN shares the per-IP limits. The proxy must set the header on each request, and the relay port must be reachable only through the proxy. If not, a client can spoof its IP and get past every per-IP limit above. On Fly.io (`FLY_ALLOC_ID` set), the relay ignores this variable |

On Fly.io the relay reads the client IP from the `Fly-Client-IP` header only, because the Fly edge keeps the other forwarded headers that a client sends. A request with no `Fly-Client-IP` comes from the private network, and its own address counts. The same is true for a request from the private network that has the header but no valid signature of a peer instance.

---

## Outbound Request Security (SSRF)

Before it connects, the relay checks each user-supplied URL, for example a Foundry URL for a headless session or a webhook destination. The scheme must be `http` or `https`. The address must not reach the infrastructure of the relay.

**Always refused, also with an allowlist entry or `*`:**

| Range | Why |
|-------|-----|
| `169.254.0.0/16`, `fe80::/10`, link-local multicast | Link-local. The cloud metadata service uses this range |
| `fd00:ec2::254` | The AWS metadata service on IPv6 |

The relay also resolves an allowlisted hostname and refuses it when it resolves to one of these addresses. Headless Chrome stops a tab that gets a response from one of these addresses.

**Refused unless an allowlist permits them:**

| Range | Why |
|-------|-----|
| `127.0.0.0/8`, `::1` | The admin panel and internal listener of the relay |
| `0.0.0.0/8` | Reaches localhost on Linux |
| `100.64.0.0/10` | CGNAT. Cloud-internal networks and Tailscale use this range |
| `fc00::/7` | IPv6 ULA. The Fly.io private network uses this range |
| `2002::/16`, `2001::/32`, `64:ff9b::/96` | 6to4, Teredo, NAT64. Each one embeds an arbitrary IPv4 |
| TEST-NET, benchmarking, multicast, unspecified | Reserved, and never a real destination |

**Allowed by default:** the private LAN ranges `10.0.0.0/8`, `172.16.0.0/12` and `192.168.0.0/16`. A self-hosted relay usually reaches Foundry at a `192.168.x.x` address on the same LAN, thus that case needs no configuration. A hosted relay cannot reach the LAN of a user in any case, thus a refusal there gives no protection.

Nothing above needs a variable. The settings below are for the deployments that want more or less than the default.

| Variable | Default | Description |
|----------|---------|-------------|
| `SSRF_DENY_PRIVATE_RANGES` | `false` | Set to `true` to refuse the private LAN ranges too. Use this for a relay in a corporate VPC, where an RFC 1918 address can reach a sensitive service |
| `FOUNDRY_URL_ALLOWLIST` | none (no exceptions) | Extra hosts that user-supplied Foundry URLs may reach, in addition to every public and LAN address. Set this for a Foundry on loopback, or on a range that `SSRF_DENY_PRIVATE_RANGES` closed. A Docker service name needs no entry unless `SSRF_DENY_PRIVATE_RANGES=true` |
| `WEBHOOK_URL_ALLOWLIST` | none (no exceptions) | The same, for outbound deliveries: webhooks and Discord notifications. It is separate from the Foundry allowlist. Thus a loopback exception for Foundry does not open deliveries to loopback |

Each allowlist takes comma-separated hostnames, IPs, or CIDRs. An entry **adds** an exception. It never restricts. A public destination stays permitted whether or not it appears, thus these lists cannot confine the relay to a set of hosts. `*` accepts every address for that list, except the scheme check and the always-refused addresses.

The self-host compose files (`docker-compose.local.yml`, `docker-compose.postgres.yml`) set `FOUNDRY_URL_ALLOWLIST=*`, thus headless Chrome can reach a Foundry on localhost, a LAN or Tailscale. If you run the binary or `docker run` with no compose file, set `FOUNDRY_URL_ALLOWLIST=*` yourself. Without it, headless Chrome cannot reach a Foundry on localhost or Tailscale. The hosted relay keeps the guard: `fly.toml` sets no allowlist and sets `SSRF_DENY_PRIVATE_RANGES=true`.

---

## Redis

Redis is optional. When Redis is on, many relay instances can send each request to the instance that holds the correct Foundry client. When `DB_TYPE=sqlite`, the relay turns Redis off.

| Variable | Default | Description |
|----------|---------|-------------|
| `REDIS_URL` | none | Redis connection URL. Example: `redis://default:password@host:6379`. With more than one relay instance, send `clientId` on each request to a world. Without it, the instance that gets the request serves it, and that instance can be one that has no connection to the world. |
| `REDIS_ENABLED` | `true` | Set to `false` to disable Redis even when `REDIS_URL` is set |

---

## Email (Password Reset & Notifications)

If `SMTP_HOST` is not configured, the relay sends no password reset link. It also does not write the link or the token to the log, because the token is a credential. A user who forgot the password then cannot reset it, thus configure SMTP before that occurs.

If you cannot configure SMTP, set `LOG_PASSWORD_RESET_LINK=true`. The relay then writes each reset link to the log, as 3.x did, and the operator gives the link to the user. Each person who can read the log can use the link for one hour, thus set this only when you control who reads the log. The variable has no effect when SMTP is configured.

On a self-hosted relay, set `FRONTEND_URL` to the public address of the relay, for example `https://relay.example.com` or `http://192.168.1.42:3010`. The password reset link and the email verification link start with this value. If you do not set it, they go to `https://foundryrestapi.com`, and your users cannot use them. The relay does not use the `Host` header of the request for these links. A client sets that header, thus a reset link from it could send the reset token of a user to the server of an attacker. The relay logs a warning at start when it makes these links and `FRONTEND_URL` is not set.

A reset that an admin starts in the [admin panel](./admin-panel#send-a-password-reset) is the one exception. That request has an admin session. Thus, when `FRONTEND_URL` is not set, its link starts with the address that the admin used to open the panel.

| Variable | Default | Description |
|----------|---------|-------------|
| `SMTP_HOST` | none | SMTP server hostname |
| `SMTP_PORT` | `587` | SMTP port |
| `SMTP_USER` | none | SMTP username |
| `SMTP_PASS` | none | SMTP password |
| `SMTP_FROM` | `noreply@foundryvtt-relay.com` | From address for outgoing emails |

---

## Stripe (Subscription Billing)

When `STRIPE_SECRET_KEY` is not set, Stripe is fully off.

| Variable | Default | Description |
|----------|---------|-------------|
| `STRIPE_SECRET_KEY` | none | Stripe API secret key (`sk_test_...` for dev, `sk_live_...` for production). A restricted key (`rk_...`) also works. See the permissions below |
| `STRIPE_WEBHOOK_SECRET` | none | Stripe webhook signing secret (`whsec_...`). The relay does not start without it when `STRIPE_SECRET_KEY` has a value |
| `STRIPE_PRICE_ID` | none | Stripe Price ID for the subscription product |
| `STRIPE_PORTAL_URL` | none | Stripe Customer Portal URL for self-service subscription management |
| `FRONTEND_URL` | `https://foundryrestapi.com` | Base URL for the Stripe checkout redirect URLs and the links in mail. A self-hosted relay that sends mail must set it: see [Email](#email-password-reset--notifications). When you set it, `approvalUrl` and `pairUrl` also use it. When you do not set it, those two links use the host of the request. Set it if your reverse proxy does not pass the `Host` header and `X-Forwarded-Proto` |

A standard secret key (`sk_...`) has full access and needs no permission setup.

A restricted key (`rk_...`) needs the permission **Subscriptions: Read**. The relay gets the subscription from the Stripe API for each subscription event and invoice event. Without this permission, no subscription change reaches the accounts. **Subscriptions: Write** includes the read permission. The relay also uses Customers: Write, Checkout Sessions: Write and Prices: Read. To cancel the subscription when a user deletes the account, it uses Subscriptions: Write.

At start, the relay makes one read of subscriptions to check the key. If Stripe refuses the key or the permission, the relay logs an error and fires the alert `stripe_config_fault`. The relay continues to run.

`STRIPE_SECRET_KEY` and `STRIPE_WEBHOOK_SECRET` must be of the same Stripe account and the same mode (live or test). The relay refuses an event of the other mode with 500 and changes no account.

---

## WebSocket & Connection Tuning

| Variable | Default | Description |
|----------|---------|-------------|
| `WEBSOCKET_PING_INTERVAL_MS` | `20000` | Interval (ms) for WebSocket keepalive pings |
| `CLIENT_CLEANUP_INTERVAL_MS` | `15000` | Interval (ms) to check for and remove dead clients |
| `AUTH_CACHE_TTL_SECONDS` | `30` | How long to keep API key lookups in a memory cache. This decreases the DB load |

---

## Headless Sessions

Headless sessions use Chromium to automate Foundry logins.

| Variable | Default | Description |
|----------|---------|-------------|
| `ALLOW_HEADLESS` | `true` | Set to `false` to fully disable the creation of headless sessions. **Note:** the public hosted relay disables headless sessions. To use this feature, host your own relay |
| `MAX_HEADLESS_SESSIONS` | `0` (no limit) | Max concurrent headless browser sessions **per account**. Each session is a full Foundry world in its own browser, thus with no limit one account can use all the host memory. Set a number such as `5` on a relay that more than one person uses. When Redis is configured, the count for one account covers every relay instance |
| `MAX_HEADLESS_SESSIONS_FLEET` | none (no limit) | Max concurrent headless browser sessions for the whole deployment, every account together. `MAX_HEADLESS_SESSIONS` limits one account, thus this variable limits the host. Redis is necessary: one instance cannot count the sessions of another. An absent, `0` or non-numeric value applies no deployment-wide limit |
| `HEADLESS_RENDER_MODE` | `continuous` | Use `ondemand` to skip automatic scene redraws on a private PIXI ticker in relay game tabs. See [Headless rendering](headless-sessions.md#headless-rendering) for limitations. |
| `HEADLESS_SESSION_TIMEOUT` | `600` | Seconds of inactivity before the relay stops a headless session. Each API call to the world resets the timer, and so does each event that an event stream sends. An open upload keeps the session alive. A stream that sends only keepalives does not. Set to `0` for no inactivity timeout |
| `MAX_INTERACTIVE_SESSIONS_PER_KEY` | `3` | Max interactive sheet sessions per scoped API key |
| `PUPPETEER_EXECUTABLE_PATH` | auto-detected | Path to Chrome/Chromium executable |
| `CAPTURE_BROWSER_CONSOLE` | none (disabled) | Log level for browser console output: `error`, `warn`, or `debug`. The relay saves the logs to `<DATA_DIR>/browser-logs/` |
| `BROWSER_LOG_RETENTION_DAYS` | `3` | How many days to keep captured browser log files |
| `CHROME_USER_DATA_DIR` | `<DATA_DIR>/chrome-profile` | Persistent Chrome profile directory. It keeps the V8 bytecode cache and the HTTP cache across restarts. This decreases the JS run time of a warm session by a large amount |
| `CHROME_JS_HEAP_MB` | `2048` | Max V8 old-space heap in MB. Increase it for a world with many heavy modules, to decrease GC pause spikes |
| `CHROME_WINDOW_WIDTH` | `1280` | Headless browser viewport width in pixels |
| `CHROME_WINDOW_HEIGHT` | `800` | Headless browser viewport height in pixels. Must be 768 or more (the Foundry minimum). It also sets the resolution of canvas and entity screenshots |
| `CHROME_ENABLE_SHM` | `false` | Allow Chrome to use `/dev/shm` for IPC. Enable it when the host or container has 256 MB or more of shared memory (`--shm-size=256m` in Docker) |
| `CHROME_GPU_MODE` | `auto` | Chrome rendering backend. `auto` finds the best available option. `nvidia` = NVIDIA hardware acceleration through ANGLE Vulkan + native Vulkan ICD (requires nvidia-container-toolkit). `gpu` = Intel/AMD GPU through Mesa/DRI (Ozone headless + ANGLE GL, no display server required). `xvfb` = Mesa software rendering through Xvfb. `swiftshader` = software WebGL in Chrome (always works, the fallback). See [GPU acceleration in Docker](#gpu-acceleration-in-docker) below. |

---

## Fly.io / Infrastructure

Fly.io usually sets these variables. You do not have to set them.

| Variable | Default | Description |
|----------|---------|-------------|
| `FLY_ALLOC_ID` | `local` | Instance identifier for multi-instance request routing |
| `FLY_INTERNAL_PORT` | `3010` | Internal port on the Fly.io private network |
| `APP_NAME` | none | App name for Fly.io private networking |

---

## Request Body Limits

| Variable | Default | Description |
|----------|---------|-------------|
| `MAX_JSON_BODY_SIZE_MB` | `250` | Body limit in MB for every route but the two below. `0` means no limit |
| `MAX_UPLOAD_SIZE_MB` | `500` | Body limit in MB for `POST /upload`. `0` means no limit. `POST /batch` gets the smaller of this value and 250, and 250 when there is no limit. Through a Foundry module before 4.0.0, a file is at most 250 MB |
| `MAX_MODULE_MESSAGE_MB` | `512` | Size limit in MB for one WebSocket message from a Foundry module. `0` means no limit |

`POST /upload` and `POST /batch` carry file bytes, thus they get
`MAX_UPLOAD_SIZE_MB`. For `POST /batch`, the limit is at most 250 MB. Every
other route, the unauthenticated ones included, gets `MAX_JSON_BODY_SIZE_MB`. A
body past the limit gets `413 Request body too large`.

A value of `0` for `MAX_JSON_BODY_SIZE_MB` or `MAX_UPLOAD_SIZE_MB` means no
limit. The relay reads a negative value as `0` and writes a warning to the log.
With no upload limit, `POST /batch` and `/ws/api` keep the limit of 250 MB,
`GET /api/status` and `GET /clients` give `maxUploadSizeMB` as `1048576`, and
an upload without a `Content-Length` gets the read time of a 500 MB body. With
no limit, one request can fill the memory or the temp directory of the relay.
Use `0` only when each caller is one that you trust.

`GET /api/status` gives the upload limit as `maxUploadSizeMB`. A JSON upload
sends the file as base64, thus the file is at most about 3/4 of the limit. A
binary upload sends the raw bytes, thus the file can use the full limit. A
large upload gets more time: the relay reads the body for 30 seconds plus 1
second for each MB of the `Content-Length` of the request. A request without a
`Content-Length` gets the time for a body of `MAX_UPLOAD_SIZE_MB`. A body
that sends no data for 30 seconds gets `400`, and its upload slot is free
again. `POST /upload` does not accept `multipart/form-data`: such a request
gets `415`.

The relay writes each upload body to a temp file in the system temp directory
(`TMPDIR`, else `/tmp`), and sends the file to Foundry from that file. Thus the
relay memory does not grow with the size of the file. The relay deletes the
file when the request ends. One instance keeps at most 4 uploads in progress.
A fifth upload gets `503` with `Retry-After: 30`. Make sure that the temp
directory has space for 4 bodies of `MAX_UPLOAD_SIZE_MB`. One account
keeps at most 2 uploads in progress, for all its API keys together. A third
gets `503` with `Retry-After: 30`.

In a JSON upload, the fields other than `fileData` are at most
`MAX_JSON_BODY_SIZE_MB`. A larger body gets `413`. An upload to a world that
is not connected gets `404` before the relay reads the body.

The relay sends the file to a Foundry module 4.0.0 or later in parts of 8 MB.
Thus a file of up to `MAX_UPLOAD_SIZE_MB` reaches a Chrome GM browser. One
world gets at most 2 of these uploads at one time. A third upload gets `503`
with `Retry-After: 30`. When the GM browser does not read a part within 60
seconds, the upload stops with `504`. A module before 4.0.0 gets the file in
one message, thus it takes a file of at most 250 MB. A larger file gets `413`
and a message to update the module. `GET /clients` gives the limit of each
world as `maxUploadSizeMB`.

The WebSocket endpoints also have a size limit for each message. Before the
auth, the limit is 64 KiB on both endpoints. After the auth, the limit on
`/ws/api` is the size of the `POST /batch` limit as base64, plus 1 MB. A JSON
encoder that escapes `/` as `\/` makes base64 text longer. If you send a file
near the batch limit, do not escape `/`. On the module socket the limit is
`MAX_MODULE_MESSAGE_MB`. The largest message from a module is a file download,
a scene image or an environment export. Chrome cannot make a string longer
than about 512 million characters, thus the default is near the largest
message that a Chrome GM can send. A message past the limit closes the
connection with code 1009, and the relay logs the client ID.

Decrease `MAX_JSON_BODY_SIZE_MB` on a relay that strangers can reach. Keep it
as low as your integrations permit: a JSON body costs several times its own
size while the relay decodes it. `10` is sufficient for most calls to
`POST /create` and `PUT /update`.

---

## Deprecated / Legacy Names

These names still work as fallbacks. Do not use them in new deployments.

| Old name | Current name |
|----------|-------------|
| `FREE_API_REQUESTS_LIMIT` | `MONTHLY_REQUEST_LIMIT` |
| `NODE_ENV` | `APP_ENV` |
| `HEADLESS_INACTIVE_TIMEOUT` | `HEADLESS_SESSION_TIMEOUT` |
| `API_KEY_RATE_LIMIT` | `PER_MINUTE_REQUEST_LIMIT` |
| `FLY_APP_NAME` | `APP_NAME` |

---

## Documentation Site

You need these variables only to build or deploy the Docusaurus documentation site (`docs/`). The relay server does not use them.

When both `ALGOLIA_APP_ID` and `ALGOLIA_SEARCH_API_KEY` are set, the docs site enables Algolia DocSearch. If one of them is absent, the build has no search widget.

| Variable | Default | Description |
|----------|---------|-------------|
| `ALGOLIA_APP_ID` | none | Algolia application ID. Required to enable doc search |
| `ALGOLIA_SEARCH_API_KEY` | none | Algolia search-only API key (public, safe to expose in the browser) |
| `ALGOLIA_INDEX_NAME` | `foundryvtt-rest-api-relay` | Algolia index name to query |

---

## Docker Configuration

The repository has two compose files for self-hosting:

- **`docker-compose.local.yml`**: SQLite, no billing, unlimited requests. The recommended starting point for self-hosted setups.
- **`docker-compose.postgres.yml`**: Postgres + optional Redis. For self-hosted setups that prefer Postgres or need horizontal scaling. The database password is `postgres` unless you set `POSTGRES_PASSWORD` in `.env` before the first start (see [Postgres Setup](./postgres-setup)).

```yaml
# docker-compose.local.yml (self-hosted, SQLite), without its GPU comments.
# The .env file is optional. Copy .env.example to .env to set ADMIN_EMAIL, ADMIN_PASSWORD, SMTP and more.
services:
  relay:
    # For production, pin to a release tag (for example 4.0.0) instead of 'latest'
    image: threehats/foundryvtt-rest-api-relay:latest
    container_name: foundryvtt-rest-api-relay
    # Optional: put SMTP, rate limit and other settings in a .env file
    env_file:
      - path: .env
        required: false
    environment:
      - DB_TYPE=sqlite
      - APP_ENV=production
      # 0 = no per-minute limit for each API key
      - PER_MINUTE_REQUEST_LIMIT=${PER_MINUTE_REQUEST_LIMIT:-${API_KEY_RATE_LIMIT:-0}}
      # "*" lets headless Chrome reach a Foundry on localhost, a LAN
      # or Tailscale
      - FOUNDRY_URL_ALLOWLIST=${FOUNDRY_URL_ALLOWLIST:-*}
    volumes:
      - ./data:/app/data
    ports:
      - "3010:3010"
    restart: unless-stopped
```

A compose file from 3.x has no `FOUNDRY_URL_ALLOWLIST` line. See [Migrating to 4.0.0](./migration-v4#steps-for-self-hosters).

Start it with:

```bash
docker compose -f docker-compose.local.yml up -d
```

## GPU Acceleration in Docker

GPU acceleration makes all headless browser operations much faster and decreases the CPU load. The Foundry renderer (Pixi.js) depends much on the GPU. Without hardware acceleration, it runs on the CPU, which costs much. The relay finds the GPU mode itself. You only have to expose the device.

:::info Host OS support
- **Linux (Docker Engine)**: full GPU support for Intel, AMD, and NVIDIA.
- **Linux (Docker Desktop)**: GPU passthrough is **not supported**. Docker Desktop on Linux runs containers in a LinuxKit VM that cannot access the host GPU. Use [Docker Engine (CE)](https://docs.docker.com/engine/install/) for GPU support on Linux.
- **Windows**: Docker Desktop with the WSL2 backend supports an NVIDIA GPU (see [Windows setup](#windows-wsl2) below). Intel/AMD through DRI is not reliable in WSL2.
- **Mac**: GPU passthrough is not available. Docker on Mac runs containers in a Linux VM with no access to Metal or the host GPU. The relay uses SwiftShader as the fallback.
:::

### Intel / AMD (Linux)

Expose the DRI device to the container. The entrypoint script of the relay finds the GID of the host render group, thus you do not need `group_add`.

```yaml
services:
  relay:
    # ... your existing config ...
    devices:
      - /dev/dri:/dev/dri
```

### NVIDIA (Linux)

First, install [nvidia-container-toolkit](https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/install-guide.html) on the host.

There are two configuration options. Choose the one that fits your setup.

#### Option A: Default runtime (recommended)

Make nvidia the default Docker runtime. Then environment variables expose the GPU:

```bash
sudo nvidia-ctk runtime configure --runtime=docker --set-as-default
sudo systemctl restart docker
```

The relay image already sets `NVIDIA_VISIBLE_DEVICES=all` and `NVIDIA_DRIVER_CAPABILITIES=graphics,utility` through `ENV` in the Dockerfile. When nvidia is the default runtime, the compose file needs no change.

`CHROME_GPU_MODE=auto` (default) finds the NVIDIA GPU. Chrome uses ANGLE Vulkan with the native NVIDIA Vulkan ICD for hardware-accelerated WebGL.

#### Option B: CDI (no default runtime change)

Generate a CDI spec and expose the device directly. You do not have to change `default-runtime`:

```bash
sudo mkdir -p /etc/cdi
sudo nvidia-ctk cdi generate --output=/etc/cdi/nvidia.yaml
sudo systemctl restart docker
```

Add to the relay service:

```yaml
services:
  relay:
    # ... your existing config ...
    devices:
      - "nvidia.com/gpu=all"
```

When the GPU is exposed, `CHROME_GPU_MODE=auto` finds it. The relay needs no more configuration.

### Windows (WSL2)

Docker Desktop on Windows uses a WSL2 backend that supports NVIDIA GPU passthrough. The compose configuration is the same as on Linux. The toolkit runs in WSL2.

**One-time setup:**
1. Install an NVIDIA driver on Windows (version 471.11 or later). This driver includes the WSL2 GPU driver. Do not install a separate CUDA driver in WSL2.
2. In your WSL2 distribution, install nvidia-container-toolkit as the [Linux instructions](https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/install-guide.html).
3. Restart Docker Desktop.

Then, in WSL2, run the same two `nvidia-ctk` + `restart docker` commands as for Linux above. Use the same compose environment block.

WSL2 does not reliably support Intel/AMD GPU passthrough through `/dev/dri`. We do not recommend it.

### Fallback Behavior

If the GPU does not start, the relay uses SwiftShader (software WebGL) as the fallback. You do not have to do anything. At startup, the server logs show the mode that the relay selected.
