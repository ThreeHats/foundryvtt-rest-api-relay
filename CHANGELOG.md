# Changelog

## Unreleased

- Add optional on-demand rendering for headless game sessions. The default remains continuous.
- Release headless session slots before waiting for Chrome on shutdown and remove stale entries left by a concurrent Redis refresh.
- Allow a longer graceful stop in the local and PostgreSQL Compose examples.

## [4.0.1] 2026-12-14

### Added

- **Each GitHub release has the files `openapi.json`, `asyncapi.json` and `api-docs.json`**, with the release version in them. The same files in the git tree of a tag give the version `dev`, as they did for 4.0.0.

### Fixed

- **A headless session starts again after Foundry starts again**. Before, the relay continued to list the world as connected, and each request for it got 408 until the relay started again. Now the relay ends the session when its page leaves the game, and the next request starts a new session.

## [4.0.0] 2026-12-09

Read the [4.0.0 migration guide](https://foundryrestapi.com/docs/migration-v4) before you update. It gives the steps for app authors and for self-hosters, and the exact values for each change in this list.

### Highlights

- **Safer keys**. A scoped key can have a list of endpoints that it can call, and a list that it cannot call. `GET /key` tells an app what its key can do.
- **`POST /batch`** runs up to 25 operations in one call. An operation can depend on the result of the operation before it.
- **Signed webhooks** send Foundry events to your own URL, thus your app needs no open connection.
- **An MCP server** (`mcp/`) gives the API to an AI assistant as tools. It can only read until you permit more.
- **Many new endpoints**: world time, pause, tables, compendiums, journal pages, ownership, fog, targeting, player prompts, roll requests and more.
- **Larger uploads and longer connections**. `POST /upload` accepts binary data up to 500 MB by default. An event stream and a headless session in use no longer end after 10 minutes.
- **A security review** closed many gaps. Some of these fixes change the API. The two lists of breaking changes tell you what to do.

### Breaking changes for API users

An app that calls the HTTP API with a scoped key usually needs only a check of its scopes. The step numbers refer to [Steps for app authors](https://foundryrestapi.com/docs/migration-v4#steps-for-app-authors).

- **`/ws/api` accepts only a scoped API key**. A connection token or a master key gets close code 4002. Make a scoped key for the app (step 1).
- **`/ws/api` applies the scopes, the endpoint rules and the world list of the key to each message**. A message needs the scope of its HTTP route. A subscription needs `events:subscribe`, and an interactive sheet session needs the new scope `sheet:interact` (steps 3 and 6).
- **`/ws/api` requests count toward the request limits of the key and the account**. Before, `/ws/api` had no limit. A refused request gets a `<type>-result` with an `error`, and the connection stays open (step 7).
- **Three actions need a scope that they did not need in 3.4.1**. `POST /select` needs `canvas:write`, a `User` write needs `user:write`, and a `Setting` write needs `world:control`. Without the scope, the call gets 403 (step 3).
- **A new key with the default scopes cannot change D&D 5e data**. The `dnd5e` scope is now `dnd5e:read` and `dnd5e:write`, and only `dnd5e:read` is a default scope. Select `dnd5e:write` for such a key. A key from 3.x keeps its access (step 3).
- **Actor and scene events have a new shape**. On the SSE streams, fields such as `eventType` and `actorUuid` are at the top level of the event JSON. On `/ws/api`, read `data` where you read `data.data` (step 8).
- **The chat stream names each event by its type**: `chat-create`, `chat-update` or `chat-delete`. Before, each chat event had the name `chat-create`. Add listeners for the two new names (step 9).
- **A key that is limited to one Foundry user cannot read the hooks, actor and scene streams**. It gets 403 on SSE and an error message on `/ws/api`. Use a key with no Foundry user for these streams (step 10).
- **On the combat and roll streams, a key that is limited to one Foundry user gets only what that user can see**. With a module before 4.0.0, it gets no combat event and only the rolls of its user. Update the module (step 11).

### Breaking changes for self-hosters

The step numbers refer to [Steps for self-hosters](https://foundryrestapi.com/docs/migration-v4#steps-for-self-hosters).

- **Make a backup of the database, then stop each 3.x relay before the first 4.0 start**. The first start changes the stored keys. After that, 3.x cannot use the database, and only the backup takes you back (steps 1 and 2).
- **A Foundry on localhost or on a Tailscale address needs `FOUNDRY_URL_ALLOWLIST` for headless sessions**. The 4.0 compose files set it to `*`, but a 3.x compose file does not. LAN and public addresses need no change. Webhook URLs have `WEBHOOK_URL_ALLOWLIST` (steps 3 and 10).
- **Behind a reverse proxy, set `TRUST_PROXY=true`**. Without it, the relay sees only the address of the proxy, thus all users share one login limit. The proxy must add the client address to `X-Forwarded-For` (step 4).
- **Without SMTP, the relay no longer writes the password reset link to the log**. Set `LOG_PASSWORD_RESET_LINK=true` to get the link in the log again. For a lost admin password, you can also use the new `ADMIN_PASSWORD_RESET` (step 5).
- **SQLite now keeps two more files adjacent to the database file**. A backup must also copy the `-wal` and `-shm` files. As an alternative, stop the relay before the backup (step 6).
- **Module 4.0.0 does not connect with `ws://` to a relay on a public address**. Put the relay behind HTTPS and set the `wss://` URL in the module before you update the module. Localhost, LAN and Tailscale addresses need no change (step 7).
- **Update the Foundry module to 4.0.0 in each world**. A 3.4.1 module still connects, and each 3.4.1 route works with it. A route that is new in 4.0 answers `409` at once with a text that tells you to update the module. A world whose ID changed after it paired must pair again (steps 7 and 8).

### Other behavior changes (most users need no action)

These changes affect only an unusual client or a large deployment. [All changes in detail](https://foundryrestapi.com/docs/migration-v4#all-changes-in-detail) gives the exact values.

- **Removed route:** `GET /proxy-asset/*` is gone, and no route replaces it.
- **`requestId`** has the new format `<type>_<millis>_<counter>-<hex>`. Compare it as a full string and do not parse it.
- **Account routes:** `POST /auth/key-request` returns a code of 8 characters, not 6. `POST /auth/regenerate-key` returns no `apiKey`, and `POST /auth/register` returns no `verificationToken`.
- **Key limits:** a `monthlyLimit` of 0 on a scoped key now means no limit. Set `enabled` to false to block a key.
- **Stricter input:** the key and pairing routes give 400 for input that 3.4.1 ignored. Examples are a past `expiresAt`, a `monthlyLimit` that is not a whole number, invalid JSON and a field that is too long.
- **Key and pair requests** give their key or code one time only. The relay deletes a request 24 hours after its expiry time.
- **Parallel uploads:** `POST /upload` runs at most 2 uploads at one time for one account or one world. One more upload gets 503 with `Retry-After: 30`.
- **Error codes:** some error answers have a more exact status code. For example, `GET /sheet` with no `clientId` gives 404 when no world is connected.
- **Per-address limits:** login, registration, password reset, pairing and key requests now count each address correctly. A script that repeats these calls can thus get 429. The status routes of key requests and pair requests permit 120 calls each minute.
- **Connection limits:** the relay now has limits for message size, slow readers and waiting requests. They apply to WebSockets, streams and cross-world requests. A normal client does not reach them.
- **Sessions:** a password change or a password reset ends the other sessions of the account. Log in again.
- **Blocked accounts:** an account cannot connect a world or use `/ws/api` when it is disabled, has no verified email or must reset its credentials. In 3.4.1 the HTTP API already refused such an account.
- **Pairing:** a connection token now belongs to one world, and a token that reaches no world expires in one hour. A second module connection replaces the first only when it uses the same token.
- **Dashboard:** one account can hold at most 250 known worlds. The dashboard and the approval pages no longer open in a frame on a different site.
- **On/off variables** now accept `yes`, `on`, `no` and `off`, thus a line such as `DISABLE_REGISTRATION=yes` now takes effect. `RETURN_RESET_TOKEN` works only when `APP_ENV` is `development` or `test`.
- **Metrics and admin access:** Prometheus `/metrics` moved to the `ADMIN_INTERNAL_PORT` listener, and `ADMIN_ALLOWED_IPS` guards `/admin` only. An `ADMIN_ALLOWED_IPS` with no valid entry now refuses each `/admin` request.
- **Postgres compose file:** `docker-compose.postgres.yml` publishes the database port on `127.0.0.1` only. It reads the password from `POSTGRES_PASSWORD` (default `postgres`).
- **Billing:** the relay does not start with a `STRIPE_SECRET_KEY` and no `STRIPE_WEBHOOK_SECRET`. A restricted Stripe key needs the permission "Subscriptions: Read". A checkout for an account that has an active, trial or past-due subscription gets 409.
- **Redis:** `MAX_HEADLESS_SESSIONS` is the limit for each account, and the new `MAX_HEADLESS_SESSIONS_FLEET` is the limit for the whole deployment. All instances must use the same `ADMIN_JWT_SECRET`.
- **Admin API:** `POST /admin/api/users/{id}/revoke-keys` replaces `rotate-key`. The test runner is off until you set `ADMIN_ENABLE_TEST_RUNNER=true`. Three admin routes now answer 404, 501 or 500 where they answered 200.
- **`POST /create`:** with module 4.0.0, the `folder` inside `data` applies when the request has no `folder` parameter. Before, the document went to the root. With `override`, a request that names no folder leaves the document in its folder.
- **`POST /create-folder`:** a request with no `name` gets `'name' or 'path' is required`. Before, the text was `'name' is required`.

### Added

- `GET /get` takes `fields`, a comma list of dot paths such as `name,system.attributes.hp`. The answer then has only those fields, with `_id` and `uuid`. With a module before 4.0.0, the answer has the full document.
- `GET /search` takes `hasPlayerOwner`, `ownerActive` and `assignedCharacter`. They keep only the documents of players, for example the player characters. A module before 4.0.0 ignores them.
- `POST /create-folder` takes `path`, for example `Campaign/NPCs/Town`. It makes each folder that is absent. This needs module 4.0.0.
- `POST /batch` runs up to 25 operations in sequence in one call. The API reference gives its limits.
- Signed webhooks (`/webhooks`): the relay sends Foundry events to your URL and signs each delivery. The key needs `webhooks:manage` and `events:subscribe`. See the Webhooks page.
- An MCP server (`mcp/`) for AI assistants. It can only read until you set `MCP_ALLOW_DESTRUCTIVE`.
- Endpoint rules for each key: `endpointAllowlist` and `endpointDenylist`, on `POST /auth/api-keys`, on `PATCH /auth/api-keys/{id}` and on the dashboard key form. A request that the rules refuse gets 403.
- `GET /key` returns the scopes, worlds, Foundry user and limits of the calling key. `DELETE /key` deletes the calling key.
- 60 new endpoints. The API reference gives the parameters of each one.
  - **Batch and key:** `POST /batch`, `GET /key`, `DELETE /key`, `GET /audit-log`.
  - **Documents:** `PATCH /patch`, `POST /filter`, `POST /add-item`, `POST /add-resource`, `GET /ownership`, `PUT /ownership`, `DELETE /ownership`.
  - **Actors:** `GET /actors/summary`, `POST /actors/{actorId}/hp`.
  - **Journal pages:** `GET` and `POST /journals/{uuid}/pages`, `GET`, `PATCH` and `DELETE /journals/{uuid}/pages/{pageId}`, `PUT /journals/{uuid}/pages/order`.
  - **Roll tables:** `GET` and `POST /tables`, `GET`, `PATCH` and `DELETE /tables/{tableId}`, `GET /tables/{tableId}/results`, `POST /tables/{tableId}/roll`, `POST /tables/{tableId}/reset`.
  - **Compendiums:** `GET /compendium`, `GET /compendium/index`, `POST /compendium/index/rebuild`, `GET /compendium/{pack}/{id}`.
  - **World time:** `GET /time`, `PUT /time`, `PUT /time/date`, `POST /time/advance`, `POST /time/advance-to`, `POST /pause`, `POST /resume`.
  - **Canvas:** `POST /spawn-token`, `POST /canvas/ping`, `PUT /canvas/walls/{wallId}/door`, `POST /fog/reveal`, `POST /fog/hide`, `POST /fog/reset`, `GET /targets`, `PUT /targets`, `DELETE /targets`.
  - **Encounters:** `PATCH /encounters/{encounterId}/combatants/{combatantId}/initiative`, `POST /encounters/{encounterId}/combatants/{combatantId}/reroll`.
  - **Players:** `POST /players/prompt`, `GET /players/prompt/{promptId}`, `POST /players/show-image`, `POST /rolls/request`, `GET /rolls/request/{rollRequestId}`.
  - **Webhooks:** `GET` and `POST /webhooks`, `PATCH` and `DELETE /webhooks/{webhookId}`.
  - **Export:** `GET /chat/export`, `GET /environment-export`.
- The scopes `webhooks:manage`, `world:control`, `sheet:interact`, `player:interact` and `environment:export`. None of them is a default scope.
- The dnd5e `use-*` routes take `advantage`, `disadvantage`, `bonus` and `placeTemplate`. `GET /scene/image` takes `actorUuid` and then shows what the token of that actor sees.
- An audit log of the API calls of your account: `GET /audit-log`.
- Rate limit headers on each response: `X-RateLimit-Limit`, `X-RateLimit-Remaining` and `X-RateLimit-Reset` for the per-minute limit, and `X-RateLimit-Monthly-Limit` and `X-RateLimit-Monthly-Remaining` for the monthly limit. A 429 from the per-minute limit has `Retry-After`.
- New response fields: `maxUploadSizeMB` in `GET /api/status` and for each world in `GET /clients`, `bootId` in `GET /api/health`, `lastUsedAt` in `GET /auth/api-keys`, `x-required-scope` in `openapi.json`, and `hp` in combat events (module 4.0.0).
- For operators: `ADMIN_PASSWORD_RESET` sets a lost admin password at start. New alerts report repeated failed admin logins to one account and a Stripe configuration fault (`stripe_config_fault`).

### Changed

- `docker-compose.local.yml` sets `PER_MINUTE_REQUEST_LIMIT` to 0, thus a local relay has no request limit by default. The default of the relay itself stays 300 for each key.
- `POST /upload` sends the file to Foundry in parts, and relay memory no longer grows with the file. `MAX_UPLOAD_SIZE_MB` now defaults to 500. A module before 4.0.0 takes a file of at most 250 MB.
- `MAX_JSON_BODY_SIZE_MB` now has an effect on every route but upload and batch. The default is 250 MB, which 3.4.1 accepted, thus the default needs no action.
- With module 4.0.0, `GET /scene/image` renders a scene that the GM client does not show. Such a render has the background, the foreground and the tiles only, and the response has `X-Image-Offscreen: true`. Before, the call gave an error.
- `POST /create`, `PUT /update` and `DELETE /delete` wait 30 seconds for the module, not 10. Thus a write of a large document no longer gets 408 after 10 seconds.
- A headless session start stops at once with a clear error in two cases. The Foundry user is not a Gamemaster, or a different relay has the pairing of the world. Before, the start waited 5 minutes.
- Dashboard: the key form asks for a player for each world of the key. The key approval page has an "All worlds" option and refuses an empty selection. The upgrade button shows the price from Stripe. The credential reset and the account deletion use in-app dialogs.
- The relay logs a warning at start when it sends mail and `FRONTEND_URL` is not set. A self-hosted relay must set `FRONTEND_URL` to its own address, or the links in mail go to `https://foundryrestapi.com`. A reset that an admin starts in the admin panel now uses the address of the admin panel in that case.

### Fixed

- Behind a reverse proxy with `TRUST_PROXY=true`, the relay records the address of the browser of each world. Before, it recorded the address of the proxy, thus `/clients` showed the proxy and the reconnect rule compared proxy addresses.
- An event stream now works through nginx with its default buffer settings. The log has no color codes when the output is not a terminal, for example in `docker compose logs`.
- The `disable_registration` switch on the Ops tab of the admin panel now stops registration. Before, it did nothing.
- `POST /upload` with binary data now works, and a large upload no longer stops after 30 seconds. A `multipart/form-data` body gets 415: send the file as binary data or as JSON.
- An SSE stream no longer ends 10 minutes after it opens. A headless session no longer ends 10 minutes after its start while API calls, events or an upload use it.
- A route with a timeout above 30 seconds, such as `GET /download`, gets its full timeout.
- Filters that 3.4.1 ignored now take effect: `userId` on `GET /rolls/subscribe` and on the `roll-events` channel, `whisperOnly` on `GET /chat/subscribe`, and `userId` on `POST /upload`. Send the Foundry user ID, not the user name.
- The expiry and the monthly limit that you set on the dashboard or on the key approval page now take effect. Release 3.4.1 dropped them. Look at each key and set them again.
- `POST /start-encounter` now adds the tokens in `tokens` to the encounter. The dnd5e `use-*` routes no longer wait for a click on the canvas. Thus a call with no person at the screen no longer times out.
- Headless sessions: login works on Foundry 14.366 and later, and the relay starts a new browser after Chrome stops. A failed start no longer blocks `/clients` and `/session`. The session count stays correct after a redeploy.
- When the database cannot answer, the relay no longer reports a bad token or a bad key. It closes the WebSocket with code 1011 or answers 500. Thus the module and your app keep their credentials and try again.
- SQLite now waits for a busy database. In 3.4.1 a locked database failed at once.
- When the relay stops, it closes each WebSocket with code 4005 and ends each stream at once. A second stop signal stops it immediately. The Foundry module connects again without a new pairing.
- `/ws/api`: a request gets an error at once when its world disconnects. A client that does not read its messages closes with code 1013. `execute-js` and `macro-execute` now send the owner notification, as the HTTP routes do.
- Self-hosted links: `approvalUrl`, `pairUrl` and the dashboard curl example use the address of your own relay, not foundryrestapi.com.
- Request counts: the relay makes up a monthly reset that it missed while it was down. An edit of a key or an account no longer sets the counts back. A request refused with 'Too many concurrent requests' no longer runs in Foundry.
- Pairing: the cross-world permissions of a world no longer go to a different world with the same world ID. A denied pair request no longer keeps them.
- Browser apps: `POST /session-handshake` accepts its `x-foundry-url`, `x-username` and `x-world-name` headers from a page on a different origin. On a relay with more than one instance, a forwarded request no longer fails after 20 seconds.
- Notification mail now works when `SMTP_FROM` has a display name, and with an SMTP server that offers no AUTH. Alert mail has the subject prefix `[ALERT]`.
- Billing: the relay now reads each subscription from Stripe. Thus a late or repeated event no longer sets the wrong plan. A failed event runs again when Stripe retries it. A password change or an admin edit of an account can no longer put an old plan back.
- Dashboard and admin panel: the key lists show the monthly limit and the usage. The Connections page updates at once. `ADMIN_AUDIT_LOG_RETENTION_DAYS` and the headless session limit of one user now take effect.
- The deletion of an account now deletes all its data: the stored Foundry credentials, the known worlds and their Foundry users, the notification settings, the sessions, the pairing data and the logs of connections and API calls. Release 3.4.1 deleted only the account, its keys and its connection tokens. The log of the admin panel stays, and it ends after `ADMIN_AUDIT_LOG_RETENTION_DAYS`. The deletion of one key now also deletes the notification settings of that key.

### Security

- **A key could do more than its owner permitted**. On some routes, on the event streams and on `/ws/api`, a key acted at GM level. It could also reach worlds outside its list. Each route now applies all the limits of the key.
- **One account could reach a different account**. A caller needed only the ID of a world, a session or a token. It could then send actions to that world, end the session or disconnect it. The relay now checks the account on each call.
- **A deleted or changed key kept its access for some time**. A delete, a disable, an expiry or a scope change of a key now closes its `/ws/api` connections and its event streams. After you change a key, connect again.
- **Callers could get past the limits**. A key past its monthly limit still got most of its requests. A client could send a false address to get past the per-address limits. A stream now ends when its key or account reaches the monthly limit.
- **A user-supplied URL could make the relay call internal addresses**. The relay now checks each Foundry URL, each webhook URL and each redirect. See Outbound Request Security in the configuration page.
- **Secrets were in the log and in the database**. The log had password reset links, pairing codes, key request codes and a Discord webhook URL. The database had the plaintext of scoped keys. The relay no longer logs or stores them.
- **The admin panel had gaps**. The test report needed no login, and ten failed logins locked the operator out. Now a correct password always works, and a failed login past `ADMIN_LOCKOUT_THRESHOLD` gets 429 for `ADMIN_LOCKOUT_MINUTES`.
- A search with a key that is limited to one Foundry user counts only the documents that the user can see. Before, hidden documents took places in `limit`. This needs module 4.0.0.
- Smaller fixes: alert mail escapes its text, and a Foundry login name cannot move a log file out of the log directory. Admin answers hold no database error text. Go 1.26.6 closes six standard-library advisories.


## [3.4.1] 2026-07-01

### Added
- **Diagnostic logging for headless auto-start**: when a request to an offline world doesn't spawn a headless session, the relay now logs exactly why at every decision point instead of silently returning `404 No connected Foundry clients found`. Covered cases: headless disabled (`ALLOW_HEADLESS=false`) logged at startup and per request; no `clientId` to target (the common trip-up — the `x-client-id` header is not read, so the id must be a `?clientId=<world>` query param or the API key must be bound to a single client); client not a known client for the account; auto-start not enabled in the Connections tab; no credential assigned; the assigned credential missing/unowned; and password decryption failing (e.g. `CREDENTIALS_ENCRYPTION_KEY` changed since the credential was saved). Each blocked reason is greppable via a stable `Headless auto-start blocked: …` message. Logs include `clientId`/`userId`/`credentialId` but never passwords, tokens, or API keys.

### Fixed
- **Docs: incorrect quick-start / permission-filtering examples**: the docs landing-page cURL example told users to pass the client id as an `x-client-id` header (never read by the relay) and hit `/api/search` (wrong — API routes have no `/api` prefix), which is what led self-hosters to get `404 No connected Foundry clients found`. It now uses `GET /search` with `clientId` as a query parameter (and `filter=Actor` instead of the non-existent `type` param). `permission-filtering.md` similarly used non-existent `/api/entity/get`, `/entity/get`, `/api/entity/update`, and `/api/utility/execute-js` paths; corrected to the real root-level routes (`/get`, `/update`, `/execute-js`).
- **D&D 5e roll endpoints on Foundry v14 (dnd5e 5.x)**: `/dnd5e/skill-check`, `/ability-check`, `/ability-save`, `/death-save`, and `/concentration-save` returned no roll `total` (death-save errored) on the dnd5e 5.x system. Fixed in the module's dnd5e adapter (companion change — see the module changelog): rolls now branch on the dnd5e system version and use the 5.x config-based advantage API. The integration suite now runs green on Foundry **v12, v13, and v14**; the `transfer-currency` test funds the source actor first (dnd5e 5.x heroes start with no currency) rather than assuming a starting balance.

## [3.4.0] 2026-07-01

### Added
- **Admin Users tab — search, filter, sort, and inline management**: the operator admin panel's Users tab now supports full-text search (matches email or user ID), server-side filtering by role, status, email-verified, rotation-required, and subscription, and click-to-sort on every column (id, email, role, status, verified, rotation, subscription, requests today/month). Subscription, email-verified, and account status are now editable inline per row, and a new **Send Reset** action emails the user a password-reset link (1-hour expiry, prior tokens invalidated). The email and subscription columns are width-capped (email truncates with a hover tooltip) so the per-row action buttons stay visible without horizontal scrolling. All new endpoints stay behind the existing admin JWT + IP allowlist, validate inputs server-side, only interpolate whitelisted sort columns (values are always parameterized), and write audit-log entries. Verified against both SQLite and PostgreSQL, with integration coverage for search/filter/sort, subscription/verified edits, and the password-reset action.
- **Default world on stored credentials**: the Foundry Credentials page now has an optional **World** field (a world title or id). When a headless session auto-starts from a credential and Foundry is on the setup/world-list screen, the relay launches this world; if left blank it falls back to the world that Known Client last connected as. Closes the gap where auto-start had no world to select. World matching on the setup screen now accepts either the world's display title or its id.

### Changed
- **Actor SSE subscriptions can omit `actorUuid`**: subscribing to the `actor` SSE channel with no (or an empty) `actorUuid` now streams events for *all* actors on the client instead of returning `400 'actorUuid' is required`. Pass a specific `actorUuid` to filter to a single actor as before.

### Fixed
- **Headless auto-start never triggered for direct REST/SSE calls to an offline world** (e.g. a Discord bot using a scoped key). `AuthMiddleware` rejected a request whose `?clientId=` pointed at an offline client with a `404 Invalid client ID` *before* the handler's auto-start logic could run. It now lets the request through when the client is offline but owned by the account and flagged for auto-start, so the handler can spawn the headless session. The SSE subscribe endpoints (`/chat`, `/rolls`, `/encounters`, `/scene`, `/hooks`, `/actor` `…/subscribe`), which previously had no auto-start path at all, now attempt it too. Concurrent calls join the single in-flight launch.
- **Timestamps showing `12/31/1969` in the dashboard** (credential "Created", and any other `SQLiteTime` date): `SQLiteTime.Scan` couldn't parse the formats actually stored in SQLite — Go's `time.Time.String()` output (with its `m=+…` monotonic-clock suffix, written when a `Create` binds a raw `time.Time`) and legacy Sequelize `… +00:00` strings — so they decoded to the zero time (epoch). `Scan` now strips the monotonic suffix and tries the real-world layouts, preserving each value's timezone offset. Read-side fix: existing rows render correctly with no migration.
- **Combat SSE events were emitted with the module's wrapped envelope**: `fanoutCombatEvent` read `eventType`/`encounterId` from the outer `{type, data:{…}}` message instead of the nested `data`, so per-encounter SSE filtering never matched and subscribers received a doubly-nested payload. The relay now unwraps the inner payload so `eventType`/`encounterId` are top-level and encounter-scoped subscriptions filter correctly. (Companion to the module's combat-event changes — combatant names, `started` flag, and active-scene events.)

## [3.3.0] - 2026-06-03

### Added
- **Per-server identity for pairing**: worlds sharing a `worldId` slug on different Foundry servers no longer collide. The module sends a stable per-server fingerprint and its server origin when pairing; the relay matches fingerprint → stored clientId → worldId+origin to reuse the right `clientId` on re-pair (preserving cross-world settings, credentials, and notification config) and only mints a fresh id for a genuinely different server. The v3.0 `UNIQUE(userId, worldId)` constraint is retired accordingly.
- **`publicUrl` on known clients**: the browser `Origin` header is captured at pair/connect time and returned in `get-known-clients`, so modules can redirect players to the correct server address after a cross-server transfer without manual URL configuration.
- **Wildcard cross-world target**: "Allow all worlds" (`*`) can be granted from the dashboard's cross-world editors; mixed `["*", <id>, …]` selections collapse to just `["*"]`.
- **Cross-world approval page**: pre-populates the world's current scopes, targets, and rate limit; already-granted scopes are shown with a badge (and remain deselectable); warns when scopes are selected without targets or vice versa.
- Notification settings: new **"Cross-world activity occurs"** toggle — opt out of cross-world request notifications without disabling the activity log (previously always-on).
- New remote-request scope mappings (previously denied by default): `get-canvas-documents` (`canvas:read`); `create-canvas-document`, `update-canvas-document`, `delete-canvas-document`, `move-token` (`canvas:write`); `server-url` (`world:info`).
- **Docker-based integration testing** via `scripts/test-docker.sh [11|12|13|14]`: builds the relay image and spins up a quicksilvervtt-lite-managed Foundry (module pre-installed, passwordless GM) and runs the full suite against the stack — no manually-run Foundry needed. Configs in `test/foundry-configs/`; credentials via `.env.test.docker` (see `.env.test.docker.example`); host port configurable via `RELAY_HOST_PORT`.

### Changed
- Dashboard routes (`/auth/credentials`, `/auth/connection-tokens`, `/auth/api-keys`, approvals, audit logs, etc.) now use a dedicated session-only middleware: Bearer session tokens only, no x-api-key fallback, and invalid sessions return `"Invalid or expired session. Please log in again."` instead of the misleading `"API key is required"`. `AuthMiddleware` likewise rejects an invalid Bearer outright instead of falling through to x-api-key (integrations that send only `x-api-key` are unaffected).
- Dashboard logs out automatically when any authenticated request returns 401, instead of appearing logged-in with a dead session.
- Entity `create`: added `fullSync` option.
- Connections tab polish: world cards wrap on narrow screens, action buttons are smaller and stay inside the card, expanding one world's inactive browsers no longer re-renders all cards, and the Cross-world button shows a `●` when configured instead of a target count.
- Removed the redundant `shm_size`/`CHROME_ENABLE_SHM` guidance from compose files and GPU docs — Chrome runs with `--disable-dev-shm-usage` by default, so `/dev/shm` was never required for GPU acceleration.

### Security
- Wildcard `["*"]` in `requestedTargetClients` from the unauthenticated `POST /auth/pair-request` is stripped before storage — only the account owner can grant "all worlds" via the dashboard.
- `publicUrl` (browser Origin) is validated to a bare `http(s)` origin (no path/query/fragment, ≤ 512 chars) before storage, so a non-browser client can't plant an arbitrary redirect URL.
- A world can no longer send a cross-world remote request to its own clientId (a `*` allow-list would otherwise match the source itself).

### Fixed
- **Key-request approval was broken on PostgreSQL**: the approve UPDATE referenced camelCase columns unquoted, which Postgres case-folds to lowercase — the device flow stayed `"pending"` after a "successful" approval and web-flow exchange codes were never persisted, with the error silently swallowed. Identifier quoting is fixed in the shared `Col()` mapper and all key-request status updates now surface errors. (SQLite was unaffected; verified against both backends.)
- **Passwordless GMs can now log in headlessly**: the worker POSTs `/join` directly instead of submitting Foundry's login form, which drops an empty password field on submit.
- Cross-world rate limits chosen during pair-request approval are persisted through the pairing exchange instead of being reset to 0 (unlimited).
- Reconnects no longer blank out stored client metadata: the KnownClient upsert preserves existing values when an incoming field is empty (e.g. a connect that omits the custom name).
- Notification settings no longer overwrite `created_at` on every save.
- Deleting a world from the dashboard now removes its clientId from every sibling world's cross-world allow-list (wildcard lists are left untouched).
- Auto-start (`autoStartIfOffline`) hardening: concurrent requests for the same offline target join the in-flight launch instead of spawning parallel browsers; failures impose a 2-minute per-client cooldown that reports the original error; wrong world, unknown user, already-logged-in user, and rejected logins fail fast instead of burning the poll timeout (now 60s, down from 5 minutes).

### Testing
- The integration suite now runs cleanly against a remote/staging relay in pre-provisioned mode: session-only suites log in with `TEST_USER_EMAIL`/`TEST_USER_PASSWORD` (token cached across files), existing-session runs resolve `systemId`/`worldId` from `GET /clients`, `TEST_SKIP_ADMIN=true` (editable in the admin test-runner) skips the admin suites, a failed admin login stops retrying before tripping the login lockout, and WS rejection tests tolerate TLS-proxy close latency. Assorted test-correctness fixes (vacuous assertions, empty-password handling, auto-resolve client counting).

---

## [3.1.1] - 2026-05-06

- Updated deploy workflow version bump step to update docgen version number

## [3.1.0] - 2026-05-04

### Added
- Integration test runner now samples CPU, RAM, GPU utilization, and VRAM every 3 seconds during the test run and prints a formatted resource usage report (with bar charts and peak/average/min stats) after all tests complete, alongside total test suite and test pass/fail counts
- `POST /dnd5e/modify-currency` — add or remove currency from a single actor (use a negative `amount` to deduct)
- `POST /dnd5e/prepare-spell` — toggle a spell's prepared state; only applies to spellcasters that prepare spells
- `ownedByUserId` query parameter on entity search — filter results to documents the specified Foundry user owns (by ID or username)
- `regions` canvas document type — full CRUD for Scene Regions (Foundry v12+); `regions` is the replacement for `templates` on Foundry v14+

### Changed
- Foundry module `module.json` `verified` updated from `"13"` to `"14"`
- `GET /clients` now includes offline known-client records alongside live connections; each entry has an `isOnline` field
- `CREDENTIALS_ENCRYPTION_KEY` and `ADMIN_JWT_SECRET` are no longer required at startup — both are auto-generated on first run and persisted to `<DATA_DIR>/.secrets.env` (mode 0600). Environment variables still take precedence when set. If the encryption key is lost, users will need to re-enter any stored Foundry credentials.
- Docker Compose files (`docker-compose.local.yml`, `docker-compose.postgres.yml`) no longer require a `.env` file to start
- NVIDIA headless rendering now uses ANGLE Vulkan + native NVIDIA Vulkan ICD (`--use-angle=vulkan --use-vulkan=native --ozone-platform=headless`) — provides true hardware-accelerated WebGL; VirtualGL and all its dependencies have been removed from the image
- `NVIDIA_VISIBLE_DEVICES=all` and `NVIDIA_DRIVER_CAPABILITIES=graphics,utility` are now baked into the Dockerfile `ENV` — NVIDIA Option A users no longer need to add these variables to their compose file; the NVIDIA container runtime picks them up automatically at runtime and they have no effect when NVIDIA is not active
- `go-relay/Dockerfile` now explicitly installs `libvulkan1`, `mesa-vulkan-drivers`, `xvfb`, `libgl1-mesa-dri`, `libegl-mesa0`, `libegl1`, and `libglu1-mesa` to cover all rendering paths (NVIDIA Vulkan, Intel/AMD Mesa DRI, Xvfb software)

### Fixed
- `CONFIG.statusEffects` is now read correctly on Foundry v14, which changed the value from an Array to an Object keyed by ID; the `kill` entity action now correctly applies the dead/defeated status effect on v14
- Reconnects from the same IP address (e.g. after a network drop) no longer receive a `DuplicateConnection` (4004) rejection; the stale connection is silently replaced
- Headless session startup now polls for world-list readiness instead of checking once — fixes intermittent launch failures on Foundry v14 where the world list is rendered by JavaScript after initial page load
- Stale `isOnline` flags left by a crash or unclean shutdown are now cleared at startup on single-instance deployments
- Email verification page now renders styled HTML with distinct messaging for each state (expired link, invalid token, already verified, success)
- Admin users panel now shows each account's email verification status
- Dashboard Connections page memory leak: `tokenRow` snippet was defined inside the `{#each clients}` loop, causing a new closure to be created per client on every re-render; moved to component scope with an explicit `activeTokenId` parameter
- Dashboard Connections page: Map and Set reactive state (`worldNotifSettings`, `worldNotifOpen`, `worldNotifSaving`, `worldNotifTesting`, `worldNotifMsg`, `selectedTokenIds`, `expandedInactive`) now mutated in-place via Svelte 5 reactive proxy methods (`.set()`, `.add()`, `.delete()`, `.clear()`) instead of create-copy-assign, eliminating intermediate object allocations on every state change
- Xvfb virtual display now starts at 24-bit color depth (was 16-bit); fixes OpenGL/GLX context creation failures that caused canvas operations to silently produce blank output
- `libegl1` (GLVND EGL dispatcher) and `libglu1-mesa` are now explicitly installed in the image, fixing NVIDIA Vulkan ICD initialization

---

## [3.0.3] - 2026-04-20

### Added
- Cross-instance HTTP request forwarding: requests arriving at a Fly.io instance that doesn't have the target client connected are automatically forwarded to the correct instance

### Fixed
- SSE connections now correctly re-establish across multi-instance Fly.io deployments

---

## [3.0.2] - 2026-04-20

### Fixed
- Additional database stability fixes

---

## [3.0.1] - 2026-04-19

### Fixed
- Database schema migration errors on fresh 3.0.0 installs
- Email verification token hashing and validation corrected; resend flow fixed
- Existing accounts without a verification record are automatically marked verified on upgrade when SMTP is not configured

---

## [3.0.0] - 2026-04-19

### New Features

#### Scoped API Key Permission System
Every API endpoint is now gated by a named scope. Master keys pass all scope checks automatically; scoped keys must explicitly include the required scope.
- 32 scope constants defined: `entity:read`, `entity:write`, `roll:read`, `roll:execute`, `chat:read`, `chat:write`, `encounter:read`, `encounter:manage`, `macro:list`, `macro:execute`, `macro:write`, `scene:read`, `scene:write`, `canvas:read`, `canvas:write`, `effects:read`, `effects:write`, `user:read`, `user:write`, `file:read`, `file:write`, `playlist:control`, `world:info`, `clients:read`, `sheet:read`, `session:manage`, `events:subscribe`, `execute-js`, `search`, `dnd5e`, `structure:read`, `structure:write`
- `DefaultScopes` — safe read-only set assigned to new keys
- `ActionToScopeRequired` map — all WS action types mapped to their required scope
- All routes wrapped in `scope(model.Scope...)` groups
- `RequireScope` middleware enforces scopes on HTTP requests
- Scoped key form updated with full scope checklist and danger warnings

#### World Pairing & Connection Tokens
A new device-flow pairing model replaces direct API key sharing.
- **Pair Request flow**: Foundry module initiates pairing without credentials; user approves in dashboard
  - `POST /auth/pair-request` — module sends world metadata and requested scopes
  - `GET /auth/pair-request/{code}/status` — module polls for approval
  - `POST /auth/pair-request/{code}/approve` — user grants access, optionally with cross-world settings
  - `POST /auth/pair-request/{code}/deny` — user rejects
  - Supports `upgradeOnly` mode for updating existing world permissions
- **Connection Tokens** (replaces raw API key in WebSocket URL):
  - `POST /auth/connection-tokens` — generate token from pairing code
  - `GET /auth/connection-tokens` — list all tokens
  - `PATCH /auth/connection-tokens/{id}` — update cross-world settings, rate limits
  - `DELETE /auth/connection-tokens/{id}` — revoke and force-disconnect live sessions
  - Tokens stored hashed (never in plaintext); bound to a specific client/world
- **Self-unpair**: `POST /api/self-unpair` — module can disconnect itself and clean up its token
- **PairApprovalPage** in dashboard for users to review and approve pairing requests with cross-world configuration

#### Cross-World Remote Request Tunnel
Worlds in the same account can now execute actions against each other over the relay.
- New `remote-request` WebSocket action: source world sends a request targeting another world
- Permission checks: target must be in `AllowedTargetClients`, scope must be in `RemoteScopes`
- Per-token rate limiting (`RemoteRequestsPerHour`)
- Auto-start headless session on target world if it is offline and `AutoStartOnRemoteRequest` is enabled
- Full audit log (`RemoteRequestLog`) with source token, target client, action, success/failure
- `RemoteRequestsPage` in dashboard shows all cross-world activity

#### OAuth-Style Key Request Flow
Third-party apps can request API keys without pre-shared credentials.
- `POST /auth/key-request` — app submits request with requested scopes, client list, suggested limits
- `GET /auth/key-request/{code}/status` — app polls for user approval
- `GET /auth/key-request/{code}` — fetch request details for dashboard approval UI
- `POST /auth/key-request/{code}/approve` — user grants scopes and selects accessible worlds
- `POST /auth/key-request/{code}/deny`
- `POST /auth/key-request/exchange` — web-flow code exchange to retrieve the approved key
- `KeyApprovalPage` in dashboard with scope matrix, danger warnings, client selector, rate limit and expiry configuration

#### Stored Foundry Credentials
- Users can store encrypted Foundry server credentials (URL, username, password) using AES-GCM encryption
- Used by headless sessions for automatic world login
- `GET/POST/PUT/DELETE /auth/credentials` endpoints
- `CredentialsPage` in dashboard to manage saved credentials
- A world can be linked to a specific stored credential for headless auto-start

#### Known Clients Registry
- `KnownClient` records track paired Foundry worlds, their metadata, and cross-world settings
- `KnownUser` records track individual Foundry players per world (for scoped key references)
- `GET /auth/known-clients` — list all paired worlds with live/offline status
- `PATCH /auth/known-clients/{id}` — update cross-world tunneling settings (allowed targets, scopes, rate limit)
- `PATCH /auth/known-clients/{id}/credential` — link a stored credential for headless auto-start
- `PATCH /auth/known-clients/{id}/auto-start` — toggle auto-start on remote-request
- `DELETE /auth/known-clients/{id}` — unpair a world
- `GET /auth/known-clients/{id}/users` — list stored Foundry users for a world
- `GET/PUT/DELETE /auth/known-clients/{id}/notification-settings` — per-world notification config
- `get-known-clients` WebSocket action returns world list with `canAutoStart`, `tokenScopes`, `tokenAllowedTargets`
- `ConnectionsPage` in dashboard for managing paired worlds and cross-world permissions

#### Notification System
Users can receive Discord or email alerts for events in their connected worlds.
- Per-user account-level settings (`NotificationSettings`):
  - Toggle events: new client connect, connect/disconnect, metadata mismatch, settings change, execute-js, macro-execute, remote requests
  - Dual destination: Discord webhook URL and email address
  - Debounce window — suppress duplicate events within N seconds
  - Remote request batch window — group cross-world activity into a single alert per N minutes
- Per-API-key notification settings
- Per-world notification settings
- Cross-world requests are batched over a configurable window into a single summary notification
- Events dispatched to all configured destinations simultaneously
- `NotificationSettingsForm` in dashboard for configuring channels and toggles
- Test notification button to verify webhook/email config

#### Activity Log
- Unified event feed across all activity types: connections, cross-world requests, module events
- Filters: type, world/client ID, action name, failures only, date range, user ID (admin)
- Auto-refresh every 30 seconds, pagination (50 per page)
- `ActivityLog` component in dashboard
- Three underlying log tables: connection events, cross-world requests, module events

#### Module Event Auditing
- `module-notify` WebSocket message type — module sends security-relevant events
- Tracked events: `settings-change`, `execute-js`, `macro-execute`
- Stored in `ModuleEventLog` and routed to the notification system

#### Admin Dashboard
Full operator-only dashboard at `/admin` with JWT cookie authentication (separate from user auth).
- **AdminLogin** — email/password login, httpOnly cookie session, CSRF token
- **AdminUsers** — list/paginate all users; disable, enable, rotate key, delete; audit-logged
- **AdminClients** — live connected client list (auto-refresh 5s); force-disconnect
- **AdminKeys** — browse all API keys system-wide; enable/disable/revoke
- **AdminAuditLogs** — dual log view: user activity feed + admin action log
- **AdminMetrics** — per-minute/hour/day request counts, error totals, top endpoints, top users
- **AdminAlerts** — configure Discord webhook / email notification destination; enable/disable 20+ alert types by channel; view recent alert events
- **AdminHealth** — system status, WebSocket count, pending requests, goroutines, memory, GC stats, Redis status
- **AdminSessions** — headless Foundry session list; kill sessions
- **AdminSubscriptions** — Stripe subscription status summary and subscriber table (when billing enabled)
- **AdminOps** — maintenance mode toggle and other operational flags
- **AdminTestRunner** — run integration test suite or regenerate docs from the UI, with live ANSI-colored output via EventSource; edit `.env.test` variables in-browser

#### Admin Security Middleware
- `RequireAdmin` middleware — validates JWT cookie, applies CSRF, sliding session refresh, checks denylist
- `AdminIPAllowlist` — restrict `/admin` to whitelisted IPs/CIDRs
- `AdminLoginRateLimiter` — per-IP rate limiting on login endpoint
- `AdminLockoutTracker` — account lockout after repeated failures
- `JWTDenylistEntry` — immediate session revocation before natural JWT expiry
- `AdminCSP` — strict Content Security Policy headers for admin panel

#### Prometheus Metrics
- New `metrics/` package exposes a Prometheus-compatible endpoint
- Counters: HTTP requests by method/path/status, rate limit hits, auth failures by reason, admin login outcomes, WS round-trip timeouts
- Histograms: HTTP request duration by method/path (11 buckets: 5ms–10s)
- Gauges: active WS connections, pending requests, headless sessions, SSE connections
- `MetricsMiddleware` emits structured access logs with userId and key prefix

#### Rolling Window Metrics
- In-memory per-minute, per-hour, and per-day request counters
- Per-user and per-endpoint lifetime request counts since startup, surfaced in the admin dashboard

#### Playlist Endpoints
- `GET /playlists` — list all playlists
- `POST /playlist/play` — play a playlist
- `POST /playlist/stop` — stop a playlist
- `POST /playlist/next` — skip to next sound
- `POST /playlist/volume` — set playlist volume
- `POST /play-sound` — play a specific sound
- `POST /stop-sound` — stop a specific sound

#### User Management Endpoints
- `GET /users` — list Foundry VTT users in the connected world
- `GET /user` — fetch a single Foundry user (by query param: `id` or `name`)
- `POST /user` — create a Foundry user
- `PUT /user` — update a Foundry user
- `DELETE /user` — delete a Foundry user

#### Canvas Document Endpoints
Full CRUD access to all 8 Foundry canvas document types:
- `GET /canvas/{documentType}` — get canvas documents
- `POST /canvas/{documentType}` — create a canvas document
- `PUT /canvas/{documentType}` — update a canvas document
- `DELETE /canvas/{documentType}` — delete a canvas document
- Supported `documentType` values: `tokens`, `tiles`, `drawings`, `lights`, `sounds`, `notes`, `templates`, `walls`
- Requires `canvas:read` (GET) or `canvas:write` (POST/PUT/DELETE) scope

#### Scene Image Endpoints
- `GET /scene/image` — captures the rendered scene canvas as PNG/JPEG; supports viewport capture, custom dimensions, grid display, overlay hiding
- `GET /scene/image/raw` — returns the raw background texture without lighting, tokens, or other rendered layers

#### D&D 5e System Endpoints
New 5e-specific endpoints:
- `GET /dnd5e/concentration` — check whether an actor is currently concentrating
- `POST /dnd5e/break-concentration` — remove an actor's concentration effect
- `POST /dnd5e/concentration-save` — roll a Constitution save to maintain concentration after taking damage
- `POST /dnd5e/equip-item` — toggle an item's equipped state
- `POST /dnd5e/attune-item` — toggle attunement on a magic item
- `POST /dnd5e/transfer-currency` — move currency from one actor to another
- `POST /dnd5e/modify-item-charges` — adjust a consumable item's remaining uses
- `POST /dnd5e/modify-experience` — grant or remove XP from an actor
- `POST /dnd5e/use-spell`, `POST /dnd5e/use-ability`, `POST /dnd5e/use-feature`, `POST /dnd5e/use-item` — activate items and abilities

#### Entity & Search Improvements
- `minified=true` query parameter — returns only `uuid`, `id`, `name`, `img`, `documentType` (smaller payloads)
- `excludeCompendiums=true` query parameter — excludes compendium entries from search results
- Macro and execute-js script validation blocks forbidden patterns before forwarding to Foundry

#### Client Active Check
- `GET /api/clients/{clientId}/active` — returns `{"active": true/false}`
- Public endpoint; used by the Foundry module to detect whether a world is currently connected

#### Email Verification on Registration
- When SMTP is configured, new accounts require email verification before their key is active
- Verification link expires after 24 hours
- Accounts on servers without SMTP are automatically verified immediately

#### Interactive Session Improvements
- Headless manager expanded: auto-start on remote request, credential injection, multi-instance coordination via Redis, configurable inactivity timeout

#### WebSocket Client API Expansion
- Connection tokens authenticate via first WebSocket message (avoids token exposure in URL)
- New WS actions for connection tokens, known clients, remote requests, and module notifications

#### Body Size Limits
- Configurable maximum request body size enforced on all endpoints (default 250 MB)

---

### Changed

#### Authentication
- Password hashing strengthened (bcrypt cost raised from 10 → 12)
- Email format validated at registration
- Session-based auth (cookie) added for the dashboard alongside API key auth

#### Scoped Key Form
- Complete rebuild with full scope checklist
- Danger warnings for high-privilege scopes (`execute-js`, `macro:execute`, `macro:write`)
- World/client selector for per-key access restriction

#### Dashboard
- Updated to show scoped key summary, usage stats, and connection status

#### Docker Compose
- `docker-compose.yml` renamed to `docker-compose.local.yml`
- `docker-compose.postgres.yml` updated

#### Dockerfile
- `go-relay/Dockerfile` updated for image size reduction and build optimizations

#### Fly.io Config
- `fly.toml` and `fly.staging.toml` updated

#### Documentation
- All API doc pages rewritten to match current endpoint behavior
- New pages: `events.md`, `playlist.md`, `user.md`, `cross-world-modules.md`, `security-model.md`
- `configuration.md` updated with all new environment variables
- Three new interactive docs components: `SseTester`, `WsMessageTester`, `WsTester`
- `ApiTester` component updated

---

### Removed
- Old static frontend (`public/index.html`, CSS, JS) replaced by Astro/Svelte build
- Legacy static pages (`privacy.html`, `sheet-test.html`, etc.) consolidated into Astro pages

---

### Environment Variables Added
| Variable | Description | Default |
|---|---|---|
| `ADMIN_JWT_SECRET` | Signing secret for admin sessions (required) | — |
| `ADMIN_SECURE_COOKIES` | Enable `Secure` + `__Host-` prefix for admin cookie | `false` |
| `ADMIN_IP_ALLOWLIST` | Comma-separated IP/CIDR allowlist for `/admin` (empty = open) | — |
| `HEADLESS_SESSION_TIMEOUT` | Session inactivity timeout in seconds (`0` = never) | `600` |
| `MAX_INTERACTIVE_SESSIONS_PER_KEY` | Per-key limit on interactive sheet sessions | `3` |
| `REMOTE_REQUEST_BATCH_WINDOW_SECS` | Notification batch window for cross-world activity | — |
| `LOG_CROSS_WORLD_REQUESTS` | Toggle remote request audit logging per user | — |
