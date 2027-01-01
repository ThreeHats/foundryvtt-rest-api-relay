---
id: headless-sessions
title: Headless Sessions and Auto-Start
sidebar_position: 6.5
---

# Headless Sessions and Auto-Start

A headless session is a Chrome browser that the relay runs with no window. The browser opens your Foundry world and logs in as a Gamemaster. The REST API module in that browser then connects to the relay, and your API calls work when no person has the world open.

Only a self-hosted relay has headless sessions. The public relay at `foundryrestapi.com` sets `ALLOW_HEADLESS=false`.

You can start a session in two ways:

- **Auto-start:** the relay starts the session when an API request comes for a world that is offline. This page is the setup guide for it.
- **Manual start:** your app calls `POST /session-handshake` and then `POST /start-session`. See the [Session API reference](/api/session).

## Before you start

- Foundry must run, and the world must be active or selectable. The relay does not start the Foundry server.
- The relay must be able to open the Foundry URL. See [The Foundry URL](#the-foundry-url).
- The world must have the REST API module, and you must pair the world with this relay one time from a normal browser. The relay starts only a world that it knows. See [Foundry VTT Module Setup](./foundry-module).
- The Foundry user for the session must be a **Gamemaster** (role 4). The module connects only for a Gamemaster. An Assistant Gamemaster or a player cannot hold a session, and the start fails with an error that names the user.

## Set up auto-start

1. Open the relay dashboard and log in.
2. Click **Credentials** in the menu. The **Foundry Credentials** page opens.
3. Add a credential: a name, the Foundry URL, the name of the Gamemaster user and the password of that user.
4. If the Foundry server has more than one world, put the world title or the world id in the **World** field.
5. Open the **Connections** page and find the world.
6. Select the credential in the **Credential** list of the world.
7. Set the **Auto-start** checkbox of the world.
8. Copy the client ID of the world. It starts with `fvtt_`.
9. Close each browser that has the world open, to make the world offline.
10. Send an API request with a scoped API key and the client ID:

    ```bash
    curl -H "x-api-key: YOUR_SCOPED_KEY" \
      "http://localhost:3010/players?clientId=fvtt_your_client_id"
    ```

The relay keeps the password encrypted with AES-256-GCM. The key is `CREDENTIALS_ENCRYPTION_KEY`, which the relay makes at the first start and saves in `<DATA_DIR>/.secrets.env`. Keep a backup of that file. With a different key, the relay cannot read the stored passwords.

## When the session starts

The session does not start when the relay starts. It starts at the first API request for the offline world. That request waits until the module connects, and then the relay sends it to the world. The first request can thus take much longer than the subsequent requests.

The relay must know which world to start, thus the request must name it:

- Send `clientId` as a query parameter, as in the example above.
- Or bind the scoped key to exactly one world in the dashboard. Then the request needs no `clientId`.

A request with no `clientId` and a key that is not bound to one world does not start a world. If no world of the account is connected, it gets 404. The relay does not read an `x-client-id` header.

If the start fails, the request gets 404 with `"error": "Invalid client ID"`. The relay log gives the cause. After a start that failed, the relay refuses a new start of the same world for 2 minutes. This also applies after you correct a setting: wait 2 minutes before the next request. During that time, the `error` field in the log ends with `(auto-start blocked for 1m59s, retry after cooldown)`.

## Headless rendering

The default `HEADLESS_RENDER_MODE=continuous` keeps Foundry drawing normally. If the relay runs a background GM on a server with software rendering, try `HEADLESS_RENDER_MODE=ondemand` in the relay environment. Use a binary or image built from this version, restart the relay and open a new session. The setting affects both manual launches and auto-start. Run only one rendering adjustment per tab. Disable any equivalent script in a reverse proxy before enabling this one.

On a top-level game page, including a prefixed path such as `/table/game`, the relay listens for Foundry’s `canvasReady` hook. For a private PIXI application ticker it removes the automatic render callback and limits remaining ticks to at most 10 per second. It also stops the pause animation. The renderer remains available to callers that draw explicitly. Shared and system tickers are left alone. No client preferences change in storage or in players’ browsers.

Check CPU while the same scene is idle, then read an actor and request a fresh map through your integration. This setting targets idle CPU use. It does not remove world loading or shorten authentication. Screenshots, streaming or modules that expect a fresh frame every tick can display stale content. Set `HEADLESS_RENDER_MODE=continuous` and restart to restore normal rendering. If the Foundry hooks or ticker API change, repeat these checks after upgrading.

## When the session stops

The relay stops a session after `HEADLESS_SESSION_TIMEOUT` seconds with no activity (default: `600`). Each API call to the world resets the timer. Set `0` to keep the session until the relay stops. The next API request after a stop starts a new session.

During an orderly stop, the relay releases the account and fleet slots before waiting for its game tabs to close. Give the process time to drain HTTP requests first. The local and PostgreSQL Compose examples allow 40 seconds. An abrupt kill or a Redis outage can still leave a slot until it expires.

## The Foundry URL

The headless browser runs on the relay host. Thus the Foundry URL must be the address of Foundry as the relay sees it, not as your computer sees it.

For a relay in a Docker container, `localhost` is the container itself. A Foundry URL of `http://localhost:30000` then fails with `ERR_CONNECTION_REFUSED`. Use one of these:

- **The LAN address of the Foundry host**, for example `http://192.168.1.42:30000`.
- **The compose service name**, for example `http://foundry:30000`, when Foundry is a service in the same compose file as the relay.
- **`http://host.docker.internal:30000`**, when Foundry runs on the Docker host. Docker Desktop has this name. On Linux with Docker Engine, add these lines to the relay service:

    ```yaml
    extra_hosts:
      - "host.docker.internal:host-gateway"
    ```

- **The public URL of Foundry**, for example `https://foundry.example.com`.

The relay also has a guard on outbound URLs. It refuses a loopback address, a CGNAT address (`100.64.0.0/10`, which Tailscale uses) and an IPv6 ULA address unless `FOUNDRY_URL_ALLOWLIST` permits it. It accepts a private LAN address (`10.x`, `172.16.x` to `172.31.x`, `192.168.x`) unless you set `SSRF_DENY_PRIVATE_RANGES=true`. The compose files of the project set `FOUNDRY_URL_ALLOWLIST=*`. If you run the binary or `docker run` with no compose file, set the variable yourself. See [Outbound Request Security](./configuration#outbound-request-security-ssrf).

## Settings

| Variable | Function |
|----------|----------|
| `ALLOW_HEADLESS` | `false` turns headless sessions off. Default: `true` |
| `MAX_HEADLESS_SESSIONS` | Maximum number of sessions for one account at the same time |
| `MAX_HEADLESS_SESSIONS_FLEET` | Maximum number of sessions for the full deployment. It needs Redis |
| `HEADLESS_RENDER_MODE` | `continuous` (default) or `ondemand` for explicitly rendered scenes |
| `HEADLESS_SESSION_TIMEOUT` | Seconds with no activity before the relay stops a session. Default: `600` |
| `FOUNDRY_URL_ALLOWLIST` | Hosts, addresses and CIDRs that the URL guard also permits |
| `CAPTURE_BROWSER_CONSOLE` | Saves the console output of the headless browser to `<DATA_DIR>/browser-logs/` |

[Server Configuration](./configuration#headless-sessions) has the full list and each default. Each session is a full Foundry world in a browser, thus it uses memory: see [Requirements](./installation#requirements).

## Find the cause in the log

Read the relay log with `docker compose -f docker-compose.local.yml logs -f relay`. See [Read and limit the log](./installation#read-and-limit-the-log).

A start that is successful writes these messages, in this sequence:

```
Client not found, checking auto-start
Headless auto-start requested for offline world
Headless auto-start: resolving credentials for offline world
Launching headless session with seeded connection token
Selecting world
Logging in
Waiting for game canvas
Headless session established (seeded-token, exact match)
Headless auto-start succeeded for remote-request
```

`Selecting world` shows only when Foundry is on its world list.

These messages show why a start did not occur or failed:

| Message | Cause and correction |
|---------|----------------------|
| `No client is connected, and no target clientId can auto-start. Pass ?clientId=<world>, or bind the API key to one client` | The request did not name a world. Add `clientId` |
| `Headless auto-start blocked: this account has no known client with that clientId` | The relay does not know the world. Pair the world one time from a normal browser, and make sure that the `clientId` is correct |
| `Headless auto-start blocked: auto-start is not enabled for this client (turn it on in the Connections tab)` | Set the **Auto-start** checkbox of the world |
| `Headless auto-start blocked: no credential assigned to this client (select one in the Connections tab)` | Select a credential for the world |
| `Headless auto-start blocked: could not decrypt the stored password` | `CREDENTIALS_ENCRYPTION_KEY` changed. Save the credential again |
| `Client offline and auto-start unavailable (headless disabled via ALLOW_HEADLESS=false)` | Headless sessions are off on this relay |
| `Headless navigation blocked by the SSRF policy` | The URL guard refused the Foundry URL. Set `FOUNDRY_URL_ALLOWLIST` |
| `Auto-start headless failed` | The start failed. The `error` field of the line gives the cause |

A request with `clientId` can get 404 while the log shows no auto-start message. The log then has only the line `request error="Invalid client ID"` with `status=404`. The relay refused the request before the auto-start, for one of these causes:

- The **Auto-start** checkbox of the world is not set.
- The `clientId` is wrong, or the world belongs to a different account.

The `error` field of `Auto-start headless failed` can have these values:

- `navigate to Foundry: ... ERR_CONNECTION_REFUSED`: the relay cannot reach the Foundry URL. See [The Foundry URL](#the-foundry-url).
- `login failed`: the user name or the password is wrong.
- `the Foundry user "..." is not a Gamemaster`: use a credential of a Gamemaster user.
- `wrong world loaded`: Foundry runs a different world. Set the **World** field of the credential.
- `seeded headless client did not register within 1m0s`: the page loaded, but the module did not connect. Make sure that the module is active in the world and that the relay URL of the world is the URL of this relay.

When the session stops because of no activity, the log shows `Cleaning up inactive headless session`.
