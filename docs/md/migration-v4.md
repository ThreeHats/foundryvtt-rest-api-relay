---
id: migration-v4
title: Migrating to 4.0.0
sidebar_position: 98
---

# Migrating to 4.0.0

Relay 4.0.0 closes access paths that 3.x left open. Some of these changes break existing setups. This page tells you what to do. The [CHANGELOG](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/main/CHANGELOG.md) has the short list of all changes.

## Who needs to do what

- **You have an app, a bot or a script that calls the hosted relay.** Do [the steps most apps need](#app-authors-the-steps-most-apps-need). Then read the conditions in [check these only if you use them](#app-authors-check-these-only-if-you-use-them), and do the steps that apply to your app.
- **You are a GM and you only use apps of other people.** Update the Foundry module to 4.0.0 in each world. If a world does not connect after that, pair it again in the module settings. If the relay URL starts with `ws://` and the relay is on a public address, ask the relay owner for a `wss://` URL: module 4.0.0 does not connect to such a relay without TLS.
- **You run your own relay with the default Docker setup (SQLite).** Do [the steps each setup needs](#self-hosters-the-steps-each-setup-needs). If you also write apps, do the steps for app authors.
- **You operate a larger deployment (Postgres, Redis, billing, a reverse proxy, the admin panel).** Do the steps each setup needs, then go through all of [check these only if you use them](#self-hosters-check-these-only-if-you-use-them).

On this page, "a key that is limited to one Foundry user" is a scoped key that you made for one player or GM of a world. Other pages name this a bound key. Such a key acts with the permissions of that Foundry user.

## Steps for app authors

### App authors: the steps most apps need

1. Use a scoped key. Request only the scopes that your app uses. See [Scoped API Keys](./scoped-keys). If your app connects to `/ws/api` with a connection token or a master key, change it to a scoped API key. The relay closes such a connection with code 4002.
2. At start, call `GET /key`. It gives the scopes, the client IDs, the Foundry user and the limits of the key. Compare the scopes with the scopes that your app needs, and show the missing scopes to the user. On a 403 `API key lacks required scope: <scope>`, call `GET /key` again.
3. Add the scopes that 4.0 needs to your key or to your key request:
   - `canvas:write` for `POST /select`, and for a `select` step in `POST /batch`.
   - `user:write` to write a `User` document.
   - `world:control` to write a `Setting` document.
   - `events:subscribe` for each subscription on `/ws/api`.
   - `sheet:interact` for an interactive sheet session on `/ws/api`. It is not a default scope.
   - `dnd5e:read` or `dnd5e:write` in place of `dnd5e`. The relay still accepts `dnd5e` and gives the two new scopes for it.
   - `dnd5e:write` when your app calls a D&D 5e route that changes the game and its key comes from the default selection of the dashboard key form. It is not a default scope now. Only `/dnd5e/get-actor-details` and `/dnd5e/concentration` work with `dnd5e:read`.
4. Do not parse `requestId`. Compare it as a full string with the value that the relay gave you.
5. Tell the GMs who use your app to update the Foundry module to 4.0.0. A 3.4.1 module still connects, and each 3.4.1 route works with it. A route that is new in 4.0 answers `409` with the error `This route needs Foundry REST API module 4.0.0 or later. Update the module in this world.` Your app can show this text to the GM. Module 4.0.0 also changes some actions: for example, the dnd5e `use-*` routes place a template only when you send `placeTemplate`, and the key then also needs `canvas:write`. Read "Migration to 4.0.0" in the [module CHANGELOG](https://github.com/ThreeHats/foundryvtt-rest-api/blob/main/CHANGELOG.md#migration-to-400).

### App authors: check these only if you use them

**If your app uses `/ws/api`:**

6. Make sure that the key has the scope of each message type that the app sends. A message needs the scope of the HTTP route that does the same action. The endpoint rules and the client list of the key also apply to each message.
7. Handle a `<type>-result` that has an `error` and a `retryAfter`. A refused interactive session start gets an `interactive-session-error` with the `requestId`. `/ws/api` now applies the per-minute limit and the monthly limits of the HTTP API. The connection stays open after such an error.

**If your app reads event streams (SSE or `/ws/api` subscriptions):**

8. Change the code that reads actor and scene events. On SSE, parse the `data` line and read the event fields from the top level of that JSON. On `/ws/api`, read `data` where you read `data.data`.
9. If your app reads the chat stream, add listeners for `chat-update` and `chat-delete`. Before, each chat event had the name `chat-create`.
10. If your app reads the hooks, actor or scene stream with a key that is limited to one Foundry user, use a key with no Foundry user for these streams. This applies to `/hooks/subscribe`, `/actor/subscribe` and `/scene/subscribe`, and to the `/ws/api` channels `hooks`, `actor-events` and `scene-events`.
11. If your app reads the combat stream or the roll stream with a key that is limited to one Foundry user, update the module of the world to 4.0.0. With an older module, such a key gets no combat event: the combat stream sends one `error` event that tells you to update the module. The roll stream gives only the rolls of its own user. With module 4.0.0, it gets the combatants and the rolls that its user can see.
12. If your app sends `userId` to `GET /rolls/subscribe` or `whisperOnly` to `GET /chat/subscribe`, make sure that you want the filter. Release 3.4.1 ignored these two parameters. `userId` is the Foundry user ID, not the user name.

**If your key is limited to one Foundry user:**

13. If the key writes `User` or `Setting` documents, make the key for a GM user, or use a key with no Foundry user.
14. To render a scene from the view of one actor, send `actorUuid` to `GET /scene/image`. The render then shows what the token of that actor sees. A key that is limited to one Foundry user ignores `actorUuid` and renders as its own user.

**If your app uploads files:**

15. Read the upload limit before you send a file. `GET /api/status` gives `maxUploadSizeMB` for the relay. Each world in `GET /clients` gives `maxUploadSizeMB` for that world. For a large file, use a binary upload.
16. If your app sends more than 2 uploads at the same time, send them in sequence, or try again after the `Retry-After` time of a 503.
17. If your app sends `multipart/form-data` to `POST /upload`, send the file as binary data or as JSON. A multipart body gets 415.
18. If your app sends `userId` to `POST /upload`, make sure that this Foundry user has the upload permission. Release 3.4.1 ignored `userId` and each upload ran as GM.

**If your app makes keys or accounts:**

19. If your app shows or checks the code of `POST /auth/key-request`, accept 8 characters.
20. If your app calls `POST /auth/regenerate-key`, do not read `apiKey` from the response. As in 3.x, the call deletes each scoped key and connection token of the account. After it, make a new scoped key and pair each world again.
21. If your app reads `verificationToken` from the response of `POST /auth/register`, remove that code. The token is only in the verification mail.
22. If your app makes keys with `monthlyLimit: 0` to block them, set `enabled` to false. A limit of 0 now means no limit. A `monthlyLimit` that is negative, a fraction or not a number now gets 400.
23. If you set an expiry or a monthly limit on a key with the 3.4.1 dashboard or the 3.4.1 key approval page, open the API Keys page and set it again. Release 3.4.1 did not save these values.
24. After a password change, log in again on each other device. The change revokes the other sessions of the account. After a password reset, log in again on each device.

**Other cases:**

25. If you send `tokens` to `POST /start-encounter`, make sure that you want these tokens in the combat. Before 4.0.0 the module ignored them.
26. Remove each call to `/proxy-asset/*`. No route replaces it.

## Steps for self-hosters

### Self-hosters: the steps each setup needs

Do the steps in this sequence. The configuration steps come before the first start of 4.0, because 4.0 does not reach Foundry without some of them.

1. Make a backup of the database. A 3.4.1 SQLite database is one file, `data/relay.db`. For a safe copy, stop the relay first. With the Postgres compose file, run `docker compose -f docker-compose.postgres.yml exec db pg_dump -U postgres foundryvtt_relay > backup.sql`. The update removes the plaintext of each scoped key, and you cannot undo it.
2. Stop each 3.x instance that uses this database. Do not let a 3.x instance and a 4.0 instance use the same database at the same time, also not for the short time of a rolling update. The first 4.0 start changes the stored keys and scopes, and a 3.x instance does not read them correctly. Do not start 4.0 before you did the configuration steps that follow.
3. Set `FOUNDRY_URL_ALLOWLIST` if headless Chrome must reach a Foundry on localhost, on a Tailscale address (`100.64.0.0/10`) or on a private IPv6 address (`fc00::/7`). Without it, `POST /session-handshake` gives 400 for such a URL, and auto-start fails. A Foundry on a LAN address (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`) or on a public address needs no change.
   - A compose file from 3.x does not set the variable, and `docker compose pull` keeps your old file. Add `- FOUNDRY_URL_ALLOWLIST=*` to the `environment:` list of the relay service, or download the 4.0 compose file again.
   - If you run the relay binary or `docker run` with no compose file, set `FOUNDRY_URL_ALLOWLIST=*` in the environment.
   - To open less than `*`, give a list of hosts, addresses or CIDRs. See [Outbound Request Security](./configuration#outbound-request-security-ssrf).
4. If the relay is behind a reverse proxy (nginx, Caddy, Traefik), set `TRUST_PROXY=true`. Without it, all users share one per-IP limit, for example 5 logins in 15 minutes for the whole relay, and `ADMIN_ALLOWED_IPS` compares the address of the proxy. The proxy must append the client address to `X-Forwarded-For` (nginx: `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;`). A proxy that sets only `X-Real-IP` is not sufficient.
5. If you have no SMTP and you read the password reset link from the log, set `LOG_PASSWORD_RESET_LINK=true`. Without it, the link is no longer in the log. If your users must be able to reset a password by mail, set `SMTP_HOST` and the other variables in [Email](./configuration#email-password-reset--notifications). For a lost admin password with no SMTP, you can also set `ADMIN_PASSWORD_RESET` and `ADMIN_EMAIL`, start the relay, then remove the variable.
6. Pull the 4.0 image and start it. See [Update the Docker image](./update-docker-image). After this start, SQLite runs in WAL mode: it keeps a `-wal` file and a `-shm` file adjacent to the database file. A later backup must also copy these two files, or you must stop the relay first.
7. Update the Foundry module to 4.0.0 in each world. Before you do: if a world connects with `ws://` to a public name or a public address, put the relay behind HTTPS first. Module 4.0.0 does not connect to such a URL, and it does not pair. Set the `wss://` URL in the Connection dialog of the module, then pair the world again. `ws://` still works for localhost, a LAN address and a Tailscale address. A 3.4.1 module connects to relay 4.0, and its world needs no new pairing. But a module before 4.0.0 has these limits:
   - It cannot take an upload over 250 MB.
   - It does not filter blind rolls.
   - A key that is limited to one Foundry user gets only the rolls of that user.
   - A key that is limited to one Foundry user gets no combat event.
8. Open the Connections page of the dashboard. If a world does not connect, open the module settings in that world and pair it again. This is necessary for a world whose id changed after it paired.
9. Open the API Keys page and look at the expiry of each key. The relay did not save an expiry that you set on the 3.4.1 dashboard. Set it again.

### Self-hosters: check these only if you use them

**Webhooks, mail and other settings of a small setup:**

10. If a webhook or a Discord notification target is on localhost, on a Tailscale address or on a private IPv6 address, set `WEBHOOK_URL_ALLOWLIST` in the same way as `FOUNDRY_URL_ALLOWLIST`. It is a separate list.
11. If a Foundry server or webhook target uses a link-local address (`169.254.0.0/16`, `fe80::/10`), move it to a different address. No allowlist opens these addresses.
12. If the relay sends mail, set `FRONTEND_URL` to the address of your relay. Without it, the password reset link and the verification link go to `https://foundryrestapi.com`, as in 3.4.1. The relay now logs a warning at start for this case.
13. Look at each on/off variable in your `.env`. The relay now reads `yes` and `on` as true and `no` and `off` as false, in any case. In 3.x only `true` and `1` were on, thus a line such as `ADMIN_SECURE_COOKIES=yes` or `DISABLE_REGISTRATION=on` now takes effect. A value that the relay does not know, such as `disabled`, now gives the default. For `ALLOW_HEADLESS` and `REDIS_ENABLED` the default is on. Use `false` to turn them off. The exception is `ADMIN_ENABLE_TEST_RUNNER`, which accepts only `true`.
14. If your users upload large files, make sure that the temp directory (`TMPDIR`, else `/tmp`) has space for 4 upload bodies of `MAX_UPLOAD_SIZE_MB`. The relay writes each upload to a temp file, and the default limit is now 500 MB. To keep the old limit, set `MAX_UPLOAD_SIZE_MB=250`. See [Request Body Limits](./configuration#request-body-limits).
15. If a world asks for a new pairing again after each pairing, open the admin panel and look at the account. A disabled account, an account with no verified email and an account with "rotation required" cannot connect a world. Reset the credentials of the account on the dashboard, or change the account status in the admin panel.
16. If an app connects to `/ws/api` with a master key, give it a scoped key. Give each key the scopes that it uses. A key with no scopes gets no access.
17. If you use `/proxy-asset/*`, remove these calls.

**Postgres, Prometheus and the admin panel:**

18. If you use `docker-compose.postgres.yml`, the database port is now open on `127.0.0.1` only. If you reached the database from a different machine, use an SSH tunnel, or change the bind address in the port line of the compose file (for example to the address of a private network interface). The stack starts with no change to `.env`, and an existing database keeps the password `postgres`. To change it, do the steps in [PostgreSQL Setup](./postgres-setup#change-the-database-password).
19. If you scrape `/metrics`, set `ADMIN_INTERNAL_PORT`. Then point the scraper at that port on the private network. `ADMIN_ALLOWED_IPS` does not guard `/metrics` on this port, thus do not publish the port.
20. If you set `ADMIN_ALLOWED_IPS`, make sure that each entry is a valid address or CIDR. A value with no valid entry now refuses each `/admin` request.
21. If you use the Tests page of the admin panel, set `ADMIN_ENABLE_TEST_RUNNER=true`.
22. If a script calls `POST /admin/api/users/{id}/rotate-key`, change it to `POST /admin/api/users/{id}/revoke-keys`. The user must then make new scoped keys and pair each world again.

**Billing, Redis and more than one instance:**

23. If billing is on (`STRIPE_SECRET_KEY` has a value), set `STRIPE_WEBHOOK_SECRET` before the first start. The relay does not start without it. If the key is a restricted key (`rk_...`), give it the permission "Subscriptions: Read" in the Stripe dashboard. Without it, no subscription change reaches the accounts. A standard secret key (`sk_...`) needs no change.
24. If you used `MAX_HEADLESS_SESSIONS` with Redis as a limit for the whole deployment, set `MAX_HEADLESS_SESSIONS_FLEET` to that number. `MAX_HEADLESS_SESSIONS` is now only the limit for each account.
25. If you run more than one instance, give each instance the same `ADMIN_JWT_SECRET`. With two proxies in sequence (a CDN, then nginx), `TRUST_PROXY=true` gives the relay the address of the first proxy.

### Rollback to 3.x

The first 4.0 start changes the database, and 3.x cannot use the result:

- 4.0 removes the plaintext of each scoped key. 3.x shows a placeholder where it showed the start of the key.
- 4.0 changes the `dnd5e` scope of each key to `dnd5e:read` and `dnd5e:write`. 3.x does not know these scopes, thus these keys get 403 on the D&D 5e routes.
- 3.x accepts a presented key that is equal to the value in the old key column. 4.0 puts a random placeholder there, and 3.x does not make sure that such a value is not a key.

To go back to 3.x:

1. Stop each 4.0 instance.
2. Restore the database backup from before the update. The keys, accounts and settings that 4.0 saved after the backup are lost.
3. Start 3.x.

## All changes in detail

This part is the reference. It gives the exact values for the changes that the CHANGELOG lists in short form. "Before" and "in 3.x" refer to release 3.4.1.

### Keys and scopes

- **The Foundry module 4.0.0 refuses a request with no `_scopes` list.** Module 3.x read an absent list as a master key with full access. The relay rule did not change: a key with no scopes gets no access, and each scoped route refuses it with 403.
- **`/ws/api` refuses a master key.** The relay closes the socket with code 4002. The HTTP API refused master keys in 3.x also.
- **A migration removes the plaintext of each scoped key from the database.** A rollback to 3.x cannot bring it back. Make a backup of the database before you update.
- **3.x and 4.0 cannot use one database at the same time.** Stop each 3.x instance before the first 4.0 instance starts. After 4.0 started on a database, do not start 3.x on it again. See [Rollback to 3.x](#rollback-to-3x).
- **`POST /select` needs `canvas:write`, not `entity:read`.** The same rule applies to the `select` step in `POST /batch` and to the cross-world tunnel.
- **A `User` write needs `user:write`, and a `Setting` write needs `world:control`.** If the key is bound to a Foundry user, that user must be a GM. A key with no user binding needs only the scope.
- **The `dnd5e` scope is now `dnd5e:read` and `dnd5e:write`.** A migration changes your keys, and the relay still accepts the old name.
- **The default scope set has `dnd5e:read`, not the full `dnd5e` scope.** The dashboard key form selects the default set for a new key. Such a key gets 403 on the D&D 5e routes that change the game. A key from 3.x keeps its access.
- **`POST /auth/regenerate-key` returns no `apiKey`.** As in 3.x, it deletes the scoped keys, connection tokens and sessions of the account. It now also ends the admin panel sessions.
- **`POST /auth/register` returns no `verificationToken`.** The token is only in the verification mail.
- **A password change or a password reset revokes the sessions of the account.** This includes the admin panel sessions. After a change, the session that makes the change stays valid, and the other sessions get 401. After a reset, each session ends and must log in again.
- **A disabled account, an account with no verified email and an account with the "rotation required" flag cannot connect a world or use `/ws/api`**. The relay closes the module socket with code 1008 or 4002, and the module then asks for a new pairing. A new pairing does not help while the account has this status. Before, only the HTTP API refused such an account, and its worlds stayed connected. For the "rotation required" flag, log in to the dashboard and reset the credentials, then pair each world again.
- **`/ws/api` refuses a connection token.** The relay closes the socket with code 4002. Use a scoped API key. A connection token connects only to `/relay`.
- **`/ws/api` applies the scopes, the endpoint rules and the client list of the key to each message.** A message needs the scope of the HTTP route that does the same action. A subscription needs `events:subscribe`. An interactive sheet session needs the new scope `sheet:interact`, which is not a default scope.
- **A key that is bound to a Foundry user cannot read the hooks, actor and scene streams.** `GET /hooks/subscribe`, `GET /actor/subscribe` and `GET /scene/subscribe` give 403 to it. The `/ws/api` channels `hooks`, `actor-events` and `scene-events` give an error message. The roll, chat and encounter streams stay open to a bound key.
- **On the combat stream, a key bound to a Foundry user gets only what that user can see**. The relay removes a hidden combatant that the user does not own. It gives the `hp` of a combatant only when the user owns it. The field `turn` is then the position in the list that the key receives, or `null`. With a module before 4.0.0, such a key gets no combat event, only one `error` event that tells you to update the module. Before, it received each event. Update the module, or use a key with no user binding.
- **A connection token binds to its world, and an unbound token expires in one hour**. Before this, it could claim any world of the account. A world with a drifted id must pair again. `CONNECTION_TOKEN_BIND_GRACE_MINUTES` changes the window, and 0 turns it off. If the relay cannot write the binding at first connect, it refuses the connect with close code 4000. The module keeps its token and tries again.
- **`POST /auth/key-request` returns a code of 8 characters, not 6.**
- On the roll stream, a key bound to a Foundry user now receives only the rolls that this user can see in Foundry. These are public rolls, rolls whispered to the user and the rolls of the user. With module 4.0.0 it does not receive the result of a blind roll, on the roll and chat streams. With a module before 4.0.0 it receives only the rolls of the user. Before, it received every roll.
- **A `monthlyLimit` of 0 on a scoped key means no limit**, as `null` and an absent field do. Before, a key with a limit of 0 got 429 on each call. The routes `POST /auth/api-keys`, `PATCH /auth/api-keys/{id}` and `POST /auth/key-request/{code}/approve` accept a JSON number or a string of digits. They give 400 for a negative value, a fraction, a value above 2147483647 or a value that is not a number. Before, the relay ignored a value that it could not read.
- `expiresAt` in the past gets 400 on `POST /auth/api-keys` and on `POST /auth/key-request/{code}/approve`. `PATCH /auth/api-keys/{id}` gives 400 for a past time on a key that is not expired: set `enabled` to false to stop a key. Before, the relay made a key that never worked.
- The expiry field of the dashboard key form now takes effect. In 3.4.1 the relay dropped the value with no error. Thus a key that got its expiry from the dashboard never expires. Look at the expiry of each key and set it again. `POST /auth/api-keys` and `PATCH /auth/api-keys/{id}` now give 400 for an `expiresAt` that they cannot read.
- The limit and the expiry on the key approval page now take effect. In 3.4.1 the page sent the limit under a name that the relay did not read, and the relay dropped the expiry. Thus each key from that page had no limit and no expiry. The approval pages and the key form now refuse a limit that is not a whole number of 0 or more.
- `GET /clients` gives a key with a client list only the worlds on that list. Before, it gave each world of the account.
- `DELETE /auth/connection-tokens/{id}` deletes only a token of the calling account, and gives 404 for the others.

### The `/ws/api` WebSocket

- **`/ws/api` applies the request limits of the HTTP API**. These are the per-minute limit of the key (`PER_MINUTE_REQUEST_LIMIT`), the monthly limit of the key and the monthly limit of the account. A request on each transport counts toward the same numbers. An interactive session start counts as one request. A ping, a subscription and an interactive input message do not count. A refused request gets a `<type>-result` with an `error`. A refused interactive session start gets an `interactive-session-error` with the `requestId`. Each has `retryAfter` in seconds for the per-minute limit. The connection stays open. Before, `/ws/api` had no limit.
- A `/ws/api` client that did not read its messages blocked the responses and events that the relay sent after them. Two messages that the relay sent at the same time could also break the connection. A connection that does not read its messages now closes with code 1013.
- When the database cannot answer, `/ws/api` closes a new connection with code 1011, not with the bad-key code 4002. An open connection stays open. Thus a client keeps its key and tries again.
- A `/ws/api` request gets an error at once when its Foundry world disconnects. Before, it waited 30 seconds.
- `execute-js` and `macro-execute` on `/ws/api` now send the owner notification, write the event log row and count toward the execute-js burst alert. Before, only the HTTP routes did this.
- A delete, a disable, an expiry or a scope change of a scoped key now closes the `/ws/api` connections that the key opened. It also ends the SSE streams of the key. This applies on each relay instance. Before, an open connection or stream kept the authority of the key. A `PATCH /auth/api-keys/{id}` that changes a field other than the name closes the `/ws/api` connections of the key with code 4002. The key stays valid, thus connect again. A change of the name only closes no connection. Each open connection and stream also checks its key every 30 seconds. A stream also ends when its key or its account reaches the monthly request limit. On `/ws/api`, the relay then ends the event subscriptions of the session with an `unsubscribed` message that gives the reason. It refuses a new subscription. The connection stays open.
- The WebSocket endpoints refuse a message over their size limit. They close the connection with code 1009. On `/ws/api` the limit is the `POST /batch` limit as base64, plus 1 MB. On the module socket it is `MAX_MODULE_MESSAGE_MB` (default 512). Before the auth, the limit is 64 KiB on both endpoints.

### Key requests and pairing

- A key request and a pair request give their key or pairing code one time. A second parallel call to the status route or to `POST /auth/key-request/exchange` gets 409. Before, the two calls got the secret.
- The relay deletes a key request and a pair request 24 hours after its expiry time. Before, the rows stayed, and an approved key request that no caller collected gave its key at any later time.
- `POST /auth/key-request/{code}/approve` and `POST /auth/pair-request/{code}/approve` give 400 for a body that is not valid JSON or that has a field of the wrong type. Before, the relay ignored the field or the full body, and approved with no expiry and no limit.
- `POST /auth/key-request` and `POST /auth/pair-request` refuse a body over 64 KB (413) and a field over its length limit (400): 255 characters for a name or an ID, 2000 for `appDescription`, 2048 for a URL, and 100 entries for a list.
- `GET /auth/key-request/{code}/status` has a limit of 120 calls each minute for each address (`KEY_REQUEST_STATUS_RATE_LIMIT`). Before, it had no limit. `GET /auth/pair-request/{code}/status` has its own limit of 120 (`PAIR_REQUEST_STATUS_RATE_LIMIT`). Before, it shared the limit of `POST /auth/key-request`, 20 calls in 15 minutes.
- The per-IP limits on login, registration, password reset, pairing and key requests now count each address. Before, a direct connection with no proxy got a new count for each TCP connection. Thus a caller that opened a new connection got past the limit. A script that logs in more than `AUTH_RATE_LIMIT` times (default 5) in a short time from one address now gets 429. It then gets one more login each 3 minutes. One IPv6 /64 network counts as one caller.
- For an upgrade, `POST /auth/pair-request/{code}/approve` gives 400 in two cases. In the first, the `clientId` of the request is not a world of the account. In the second, the request has no `clientId` and more than one world has its world ID. Before, the grants went to a world with the same world ID. The route gives 500 when the relay cannot read the world.
- `POST /auth/pair` gives 500 and keeps the pairing code valid when the relay cannot store the world. Before, it gave 200 with a token.
- `GET /auth/key-request/{code}/status` gives 500 when the relay cannot read the key of an approved request. Before, it gave `approved` with no key.
- A pair approve refuses a cross-world target that is not a world of the account. It gives 400, as the connection page does.
- A second module connection for one world from the same address replaces the first connection only when it uses the same connection token. With a different token it gets close code 4004 and waits. Before, each connection from the same address replaced the first one.
- A database error during the token check of a module closed `/relay` with 1008 "Authentication failed". The module then deleted its token, thus each GM had to pair again. The relay now closes with 1011, and the module keeps its token and connects again.
- `/relay` refuses a client ID over 128 characters, or with a character other than letters, digits, `_`, `-`, `.` and `:`. It answers 400. The Foundry module makes no such ID.
- One account can hold at most 250 known worlds. A new world past this limit connects, but the relay does not record it. Thus the dashboard does not show it. Delete a world that you do not use.
- A new pairing of a world no longer writes its cross-world grants to a different world of the account. Before, a world with the same world ID could get them. The pair approval page also showed the grants of such a world as the current grants.
- A denied pair request could keep the cross-world grants of a parallel approve.

### Removed routes

- **`/proxy-asset/*` is removed.** No route replaces it.
- **The public `/metrics` route is removed.** Prometheus `/metrics` is on the internal listener only. Set `ADMIN_INTERNAL_PORT` to open that listener on a private network.

### Responses and events

- **`requestId` is now `<type>_<millis>_<counter>-<hex>`.** A caller that matches `^<type>_\d+$` does not find the response.
- **Actor and scene events have a new shape.** Before, each event came in the module envelope `{type, data}`. On the SSE streams, the JSON of an event is now the event itself, with fields such as `eventType` and `actorUuid` at the top level. On `/ws/api`, the fields that were in `data.data` are now in `data`. The SSE event name now has its type, for example `actor-update`.
- **The chat stream names each event by its type**: `chat-create`, `chat-update` and `chat-delete`, on `GET /chat/subscribe` and in the `event` field on `/ws/api`. Before, each chat event had the name `chat-create`. A consumer that read edits and deletes on its `chat-create` listener must add listeners for `chat-update` and `chat-delete`.
- The `userId` filter of `GET /rolls/subscribe` and of the `/ws/api` channel `roll-events` now takes effect. The stream gives only the rolls of that Foundry user ID. Before, the relay ignored the filter and sent each roll. A user name does not match: send the user ID.
- `whisperOnly` on `GET /chat/subscribe` now takes effect: the stream gives only whispered messages. Before, the relay ignored it.
- The relay ends an SSE stream when a write to the subscriber does not complete in 30 seconds. An SSE stream keeps at most 64 events for a subscriber that reads slowly, and drops the events above that number. Before, the relay had no limit on a write.
- A stream request can wait for the headless start of its world. It gets 503 when the relay stops, or when a user deletes or changes its key, before the world connects.
- An SSE stream stays open. Before, each stream ended 10 minutes after it opened.
- `GET /sheet` and `GET /scene/image` with no `clientId` give 404 when no world is connected, and 400 with the list of worlds when more than one is connected. Before, the two cases gave 400 "'clientId' is required".
- `POST /create`, `PUT /update` and `DELETE /delete` wait 30 seconds for the answer of the module. Before, they waited 10 seconds, thus a write of a large document could get 408.
- A route with a timeout above 30 seconds, such as `GET /download`, gets its full timeout. Before, the relay could answer 408 after 30 seconds.
- A database fault during the account lookup of an API key gives 500. Before, it gave 401 "Invalid API key".
- `GET /api/health` gives `bootId`, a value that changes at each start of the relay process.

### Encounters

- **`tokens` on `POST /start-encounter` adds the tokens to the encounter.** Since 2.0.0 the relay sent `tokens` under a name that the module did not read, thus the module ignored them. The same is true for the `start-encounter` step in `POST /batch` and for `/ws/api`. A call that sends `tokens` now gets the tokens in the combat.

### Uploads

- **`MAX_JSON_BODY_SIZE_MB` now has an effect.** It is the limit for each route but `POST /upload` and `POST /batch`. The default is 250 MB, which each route accepted in 3.x, thus the default needs no action. A value of 0 means no limit.
- **`MAX_UPLOAD_SIZE_MB` defaults to 500.** Before, the default was 250.
- **Binary uploads work.** Send the raw bytes to `POST /upload` with a `Content-Type` that is not JSON, for example `application/octet-stream`. A binary upload can use the full limit. A JSON upload sends base64, thus its file is at most about 3/4 of the limit.
- **The relay sends an upload to module 4.0.0 in parts of 8 MB.** Thus a file of up to `MAX_UPLOAD_SIZE_MB` reaches a Chrome GM browser.
- **A module before 4.0.0 (for example 3.4.1) takes a file of at most 250 MB.** A larger file gets 413 and a message to update the module.
- **`POST /batch` has a body limit of 250 MB.** When `MAX_UPLOAD_SIZE_MB` is lower, the batch limit is that value. Send large files with `POST /upload`.
- **`POST /upload` refuses `multipart/form-data` with 415.** Send the file as binary data or as JSON. In 3.x such an upload failed with a module error.
- **`POST /upload` has limits on parallel uploads**. One instance runs at most 4 uploads at one time. A fifth upload gets 503 with `Retry-After: 30`. One account runs at most 2 of these uploads at one time, for all its API keys together. Its third upload also gets 503. One world with module 4.0.0 takes at most 2 uploads at one time. A third upload to that world also gets 503. Before, the relay had no such limit.
- `POST /upload` checks the world before it reads the body. An upload to a world that is not connected gets 404 at once.
- In a JSON upload, the fields other than `fileData` are at most `MAX_JSON_BODY_SIZE_MB`. A larger body gets 413.
- `MAX_UPLOAD_SIZE_MB` defaults to 500. A value of 0 means no limit: `maxUploadSizeMB` is then `1048576`, and `POST /batch` and `/ws/api` keep the limit of 250 MB. The relay reads a negative body limit as 0 and logs a warning.
- `POST /upload` gets 502 at once when the world disconnects during the upload. Before, it got 408 after 30 seconds.
- `POST /upload` with binary data now works, and it uses `MAX_UPLOAD_SIZE_MB`. Large uploads no longer stop after 30 seconds. The relay reads the body for 30 seconds plus 1 second for each MB of the `Content-Length`. A `multipart/form-data` body gets 415: send the file as binary data or as JSON.
- `userId` on `POST /upload` now takes effect: the module checks the upload permission of that Foundry user. Before, the relay ignored it and each upload ran as GM.

### Headless sessions

- `POST /session-handshake` gives 429 when 20 handshakes of one account, or 500 of one instance, wait for `POST /start-session`.
- A headless session start stops at once when a different relay has the pairing of the world. The log gives the cause. Before, the start waited 5 minutes for a connection that could not come. This check runs only on a relay with one instance and no Redis.
- A headless session start stops with a clear error when the Foundry user is not a Gamemaster (role 4). The module connects only for a Gamemaster. Before, the start waited 5 minutes and then gave "client connection timed out".
- A headless session ended 10 minutes after its start, also when API calls used it. Each API call to the world now resets the inactivity timer (`HEADLESS_SESSION_TIMEOUT`). Each event that an SSE stream sends does the same. A keepalive does not. An open upload keeps the session alive until it ends.
- With Redis and a headless session limit, an instance that stopped left its sessions in the count of the deployment. After a redeploy, the limit could thus refuse a start although no session ran. The relay now releases the slots when it stops. The slot of an instance that stopped without a release expires after 30 minutes.
- The relay no longer stops answering `/clients` and `/session` when a world disconnects during a headless session start. Before, only a restart helped. The close of a headless browser tab also no longer delays `GET /session` and other session starts.
- After the headless Chrome process stopped, no headless session started until a relay restart. The relay now starts a new browser.
- A headless session that a caller stopped during its launch could later show the browser of the GM as a headless session. The inactivity timeout then disconnected that GM.
- `POST /start-session` gives 503 at once when the relay cannot make the connection token of the session. Before, the session started with no token, and the call ended with 408 after the full wait.
- `DELETE /end-session` ends only a session of the calling account, and gives 404 for the others. Before, a key of any account could end a session by its id.
- `POST /start-session` refuses the handshake token of a different account with 400, the answer for an unknown token.

### Network and admin

- **The admin panel is private on the hosted relay.** On foundryrestapi.com only the private network can open `/admin`.
- **Behind a reverse proxy, set `TRUST_PROXY=true`.** Without it, the relay sees the address of the proxy for each request, thus all users share one per-IP limit and `ADMIN_ALLOWED_IPS` compares the proxy address. In 3.x the relay always read the client address from the proxy headers.
- **All instances of a fleet use the same `ADMIN_JWT_SECRET`.**
- **`ADMIN_ALLOWED_IPS` guards `/admin` only.** In 3.x it also guarded `/metrics`, which is now on the internal listener.
- **The relay does not start when billing is on and `STRIPE_WEBHOOK_SECRET` is empty.** Billing is on when `STRIPE_SECRET_KEY` has a value.
- **A restricted Stripe key needs the permission "Subscriptions: Read"**. Without it, no subscription change reaches the accounts. The relay checks the key at start. It logs an error and fires the alert `stripe_config_fault` when the key cannot read subscriptions. A standard secret key (`sk_...`) needs no change.
- **Without SMTP, the relay writes the password reset link to the log only when `LOG_PASSWORD_RESET_LINK=true`.** In 3.x it always wrote the link. The link is a credential: each person who can read the log can use it. For a lost admin password with no SMTP, you can also set `ADMIN_PASSWORD_RESET` and `ADMIN_EMAIL`, start the relay, then remove the variable.
- **`TRUST_PROXY=true` reads one address.** The relay reads the client address from the last `X-Forwarded-For` entry only. It does not read `X-Real-IP` or `True-Client-IP`. With two proxies in sequence (a CDN, then nginx), the relay sees the address of the first proxy.
- **With Redis, `MAX_HEADLESS_SESSIONS` no longer limits the whole deployment.** The value is the limit for each account, and with Redis the count for one account includes every instance. `MAX_HEADLESS_SESSIONS_FLEET` sets the limit of the whole deployment now. The default stays 0, which means no limit.
- **The relay no longer has `POST /admin/api/users/{id}/rotate-key`**. `POST /admin/api/users/{id}/revoke-keys` replaces it, and the admin panel button is now 'Revoke all keys'. It deletes the scoped keys, connection tokens and sessions of that user, ends their admin panel sessions and disconnects their worlds.
- **The admin test runner is off by default**. `POST /admin/api/tests/run` and `POST /admin/api/tests/docs/run` give 403 until you set `ADMIN_ENABLE_TEST_RUNNER=true`. Before, each admin could start `pnpm run test` on the host.
- **The relay always refuses link-local addresses and the cloud metadata address.** This applies to 169.254.0.0/16, fe80::/10 and fd00:ec2::254, for a Foundry URL and for a webhook URL, also with `FOUNDRY_URL_ALLOWLIST=*` or a named host.
- An on/off variable accepts `true`, `1`, `yes`, `on`, `false`, `0`, `no` and `off` in any case. Before, only `true` and `1` were on, thus `DISABLE_REGISTRATION=yes` left registration open. For a different value, the relay uses the default and logs a warning. It does the same for a number that it cannot read. The exception is `ADMIN_ENABLE_TEST_RUNNER`, which accepts only `true`.
- `ADMIN_ALLOWED_IPS` with no valid entry refuses each `/admin` request with 403, and the relay logs an error at startup. Before, such a value left `/admin` open to all addresses.
- `RETURN_RESET_TOKEN` works only when `APP_ENV` is `development` or `test`. Before, it worked with each value but `production`.
- The relay logs a warning at start when it sends mail, or writes the reset link to the log, and `FRONTEND_URL` is not set. The password reset link and the verification link then go to `https://foundryrestapi.com`, as in 3.4.1. A self-hosted relay must set `FRONTEND_URL` to its own address.
- `approvalUrl` of `POST /auth/key-request` and `pairUrl` of `POST /auth/pair-request` use the host of the request when `FRONTEND_URL` is not set. Before, they used the default of `FRONTEND_URL`, which is the public site. Thus a self-hosted relay with no `FRONTEND_URL` gave links that did not open its own pages.
- A second SIGTERM or SIGINT during the shutdown drain stops the relay at once.
- When the relay stops, it ends the open SSE streams at once. It closes each module and `/ws/api` WebSocket with code 4005. Before, the shutdown waited up to 15 seconds for an open stream, and the WebSockets closed with no close frame. The Foundry module keeps its connection token and connects again.
- Each response has `Content-Security-Policy: frame-ancestors 'self'` and `X-Frame-Options: SAMEORIGIN`. A page on a different origin can no longer show the dashboard or the approval pages `/approve/{code}` and `/pair/{code}` in a frame. Open them in a tab or a window.
- `DELETE /admin/api/keys/{id}` gives 404 for a key that does not exist. Before, it gave 200.
- `POST /admin/api/ops/rate-limit-override` answers 501. Before, it answered 200 and changed nothing.
- `GET /admin/api/alerts/config` answers 500 when the database read fails. Before, it answered 200 with empty destinations, and a save from the admin page then erased the stored destinations.
- The email of a notification with the severity "alert" (a metadata mismatch, a rejected duplicate connection) has the subject prefix `[ALERT]`.
- An alert for repeated failed admin logins to one account. The relay counts the failures from all addresses together. At `ADMIN_ACCOUNT_FAILURE_THRESHOLD` failures (default 10) in `ADMIN_ACCOUNT_FAILURE_WINDOW_MINUTES` (default 15), it sends the alert and delays the answer to each later failure. A threshold of 0 turns this off.
- An admin delete of a user now also deletes the connection tokens of the account and disconnects its worlds, as a delete by the owner does.
- `PUT /admin/api/alerts/config` with a subscription that is not valid changes nothing. Before, it saved the new destinations and then answered 400.
- `ADMIN_PASSWORD_RESET`: with `ADMIN_EMAIL`, it sets the password of the admin account one time at startup and ends the sessions of that account. Use it when the admin password is lost and the relay has no SMTP. Remove the variable after the restart.
- On a relay with more than one instance, a request that goes to a different instance gets 65 seconds. For `POST /batch` the time is 550 seconds. Before, a forwarded request that took more than 20 seconds failed with 502. The response also has each CORS and security header one time. Before, it had them two times, and a browser refused it.
- A browser page on a different origin can send the `x-foundry-url`, `x-username` and `x-world-name` headers of `POST /session-handshake`. Before, the CORS preflight refused them.
- The cross-instance forwarder caps a proxied response at two times `MAX_UPLOAD_SIZE_MB`, not at a fixed 256 MB.

### Dashboard

- The key form of the dashboard asks for a player for each world of the key when you select a player for one world. A key with a player for some of its worlds runs at GM level in the other worlds, as before, and such a key stays valid.
- The key approval page has an "All worlds" option. It is on when the application asked for no specific world. The key then reaches every world of the account. The page does not approve a request with no scope selected. It also does not approve a request with no world selected while "All worlds" is off. Before, an empty selection granted every requested scope and every world. The API does not change: an empty `clientIds` list in the approve call still grants every world.
- The credential reset and the account deletion on the dashboard use in-app dialogs, and the dialog hides the password.
- The dashboard and the admin key list show the monthly limit and the usage of a scoped key. The key form saves the limit. Before, the limit columns were always empty and the relay dropped the limit.
- The Connections page shows the bulk delete button, the notification panel of a world and a browser rename at once. Before, they showed only after the next refresh.
- A failed load of the notification settings no longer lets a save replace the stored settings with the defaults.
- The admin sign-in form tells a rate limit from a wrong password. An expired admin session shows the sign-in form.
- The dashboard curl example showed foundryrestapi.com to every self-hosted user. It shows the address of your own relay now.

### Billing

- `POST /api/subscriptions/create-checkout-session` gives 409 for an account that has an active, trial or past-due subscription. The relay asks Stripe, not only its database. Use the billing portal to change the subscription.
- The upgrade button on the dashboard shows the subscription price from Stripe, not a fixed price. `/api/status` sends it as `price`, or `null` when billing is off or Stripe does not answer.
- A Stripe event that failed now runs again when Stripe retries it.
- With billing on, the relay gets the subscription from the Stripe API for each subscription event and invoice event. It stores the status that Stripe gives. Before, a late event put an old status back. A `paused` subscription kept its paid limits. A second subscription of the customer replaced a paid one. An event for an unknown customer got 500.
- `POST /api/subscriptions/create-checkout-session` gives 502 when Stripe does not answer. Before, it made a new Stripe customer for the account, and the events of the old customer then changed no account.
- The alert `stripe_config_fault`. It fires when the Stripe key cannot read subscriptions, when an event and `STRIPE_SECRET_KEY` are of different modes (live and test), and when Stripe does not have the subscription of an event.

### Cross-world requests

- The relay works on at most 100 cross-world `remote-request` calls of one source world at the same time. It refuses the calls above that limit with the error `too many remote requests in flight`.
- The cross-world tunnel removes `userId` from a request. The target world runs the request with the remote scopes of the source world.

### New features

- `POST /batch` runs up to 25 chained operations. Its body limit is the smaller of `MAX_UPLOAD_SIZE_MB` and 250 MB. A batch stops when the caller disconnects. The results of one batch can hold 32 MB in total. An operation whose response does not fit fails with a `batch result budget exceeded` error. A batch refuses `download-file`, `sheet-screenshot` and `scene-screenshot`. It checks its key before each operation, and it stops when a user deleted, disabled or changed the key.
- Signed webhooks (`/webhooks`). A key bound to a Foundry user cannot hold `webhooks:manage`, and `POST /webhooks` and `PATCH /webhooks/{webhookId}` give 403 to it. A `url` is at most 2048 bytes and a `label` is at most 200 characters. A delivery goes to a new address only for a 307 or 308 redirect. Each delivery has an `X-Webhook-Id` header, and all retries of one delivery have the same value. The signature is the HMAC-SHA256 of the ID, a dot and the raw body. `POST /webhooks` needs a key with `events:subscribe` and gives 400 without it, and `PATCH` gives the same 400 when it enables a webhook or changes its events.
- An **MCP server** (`mcp/`). It generates its tools from `public/openapi.json` at build time. Until you set `MCP_ALLOW_DESTRUCTIVE`, it can only read. It hides and refuses each operation that is not a `GET`. `POST /filter` is the one exception, because it only reads. The server also hides the `GET` that returns the key of an approved key request. A tool call cannot replace the API key.
- Per-key endpoint rules. `POST /auth/api-keys` and `PATCH /auth/api-keys/{id}` take `endpointAllowlist` and `endpointDenylist`, and the dashboard key form has the same fields. An entry is a path, a route template or a prefix that ends in `*`. A request to a path on the deny list gets 403. When the allow list is not empty, a request to a path that is not on it also gets 403.
- The dnd5e routes `/dnd5e/use-ability`, `/dnd5e/use-feature`, `/dnd5e/use-spell` and `/dnd5e/use-item` take `advantage`, `disadvantage`, `bonus` and `placeTemplate`. `placeTemplate` puts the measured template of the ability on the active scene, and it also needs the `canvas:write` scope.
- An audit log of API calls: `GET /audit-log` with the account session. An hourly job keeps at most `AUDIT_LOG_MAX_ROWS` rows (default 50000). The log also has a row for each request action on `/ws/api`, with the method `WS`. The row of a batch names the operations that went to Foundry. An HTTP call that a limit refuses with 429 gets a row. Each key gets at most one such row in one minute.
- `DELETE /key` deletes the calling scoped key. The relay closes the WebSocket connections and the event streams of the key, and deletes its webhooks. The call does not count toward the monthly request limit, and it gets a row in the audit log.
- When the key or the account has a monthly request limit, each response has `X-RateLimit-Monthly-Limit` and `X-RateLimit-Monthly-Remaining`. They show the limit that has less left.
- When the per-minute limit of a key is on, each response has `X-RateLimit-Limit`, `X-RateLimit-Remaining` and `X-RateLimit-Reset`. A 429 from this limit also has `Retry-After`. A browser page on a different origin can read these headers and the monthly limit headers.
- With module 4.0.0, `GET /scene/image` renders a scene that the GM client does not show. The render has the background, the foreground and the tiles only: no tokens, lighting, fog, walls, drawings or notes. The response then has the header `X-Image-Offscreen: true`. Before, such a scene gave an error.
