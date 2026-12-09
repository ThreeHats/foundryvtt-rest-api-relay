---
id: admin-panel
title: Admin Panel
sidebar_position: 10.5
---

# Admin Panel

The admin panel is for the operator of a relay. It shows each account, each key and each connected world of the relay. A user of the relay does not need it.

## Make the admin account

Set `ADMIN_EMAIL` and `ADMIN_PASSWORD`, then start the relay. The relay makes the account at start if it does not exist. [The first admin account](./installation#the-first-admin-account) gives the steps.

An admin account is also a user account. Thus the same email and password open the dashboard.

## Open the panel

The address is the address of your relay with `/admin`, for example `http://localhost:3010/admin`. The dashboard of an admin account also has an **Admin Panel** link.

The panel has its own sign-in. Enter the email and the password of the admin account again. A session stays open for 8 hours at most. `ADMIN_SESSION_MAX_HOURS` changes that time.

If the sign-in fails, the panel shows one of these messages:

| Message | Cause |
|---------|-------|
| The email address or the password is not correct. | The email, the password, or the two are wrong. The message is the same for an account that is not an admin |
| Too many failed sign-in attempts. Wait, then try again. | The relay slows down sign-in after failed attempts. See `ADMIN_LOGIN_RATE_LIMIT` and `ADMIN_LOCKOUT_THRESHOLD` in [Admin Dashboard](./configuration#admin-dashboard) |
| The relay does not permit an admin sign-in from this address. | Your address is not in `ADMIN_ALLOWED_IPS` |

## Limit who can open the panel

Each person who can reach the relay can open the sign-in page of `/admin`. The relay has two settings that make the panel safer on a public address.

### `ADMIN_ALLOWED_IPS`

`ADMIN_ALLOWED_IPS` is a list of IP addresses and CIDR ranges with commas between them:

```bash
ADMIN_ALLOWED_IPS=127.0.0.1,192.168.1.0/24
```

- With no value, each address can open `/admin`.
- With a value, the relay gives `403` to each `/admin` request from a different address.
- The relay ignores an entry that is not valid and logs a warning. If no entry is valid, the relay refuses each `/admin` request.

Behind a reverse proxy, the relay sees the address of the proxy. Set `TRUST_PROXY=true`, or the list compares the wrong address. See [Which address counts as the client IP](./configuration#which-address-counts-as-the-client-ip).

### `ADMIN_SECURE_COOKIES`

Set `ADMIN_SECURE_COOKIES=true` when you open the panel through HTTPS. The browser then sends the session cookie only through HTTPS.

Do not set it when you open the panel through plain HTTP. The browser then refuses the cookie, and the sign-in does not stay.

## The tabs

| Tab | What it is for |
|-----|----------------|
| **Users** | Shows each account with its role, status and request counts. You can search and filter the list. For one account you can change the status to **Disabled**, change the verification and the subscription status, send a password reset, revoke all keys, set the rotation flag, or delete the account. You can also revoke the keys of many accounts or delete many accounts in one step |
| **Clients** | Shows the worlds that are connected now, with the Foundry version, the game system and the address. **Disconnect** closes the connection of one world |
| **All Keys** | Shows the scoped API keys of all accounts with their scopes and their use in this month. You can disable, enable or revoke a key. The panel shows only the prefix of a key |
| **Audit Logs** | Shows the activity log of all accounts, and below it the actions that admins did in this panel |
| **Metrics** | Shows the number of requests in the last minute, hour and day, the number of errors, the endpoints with the most requests, and the accounts with the most requests |
| **Alerts** | Sets where the relay sends alerts, and shows the last alerts. See [Alerts](#alerts) |
| **Health** | Shows the status and the version of the relay, the number of WebSocket connections and pending requests, the memory use, and the Redis status |
| **Sessions** | Shows the headless sessions that run now. **Stop** closes the browser of a session and disconnects its world. The tab is absent when `ALLOW_HEADLESS=false` |
| **Subscriptions** | Shows the number of accounts for each subscription status and the active subscribers. The tab shows only when billing is on |
| **Ops** | Has two switches: `disable_registration` and `maintenance_mode`. See [Ops switches](#ops-switches) |
| **Tests** | For development of the relay. See [The test runner](#the-test-runner) |

**Revoke All Keys** stops the scoped API keys, the connection tokens and the login sessions of the account. Its connected worlds disconnect, and each world must pair again. The stored Foundry credentials stay.

**Flag Rotation** makes the relay refuse each request of the account until the user signs in and resets the credentials.

### Send a password reset

**Send Reset** on the **Users** tab sends a reset link to the email of the account. The link is good for 1 hour.

- The link starts with `FRONTEND_URL` when that variable is set.
- If `FRONTEND_URL` is not set, the link starts with the address in your browser when you clicked the button. Thus open the panel through the address that your users can reach. A link that starts with `http://localhost:3010` works only on the computer of the relay.
- Without SMTP, the relay sends no mail. Set `LOG_PASSWORD_RESET_LINK=true` to get the link in the log. See [Email](./configuration#email-password-reset--notifications).

## Alerts

The relay raises an alert when it sees an event that an operator must know. Examples are many failed sign-ins, a sign-in to the admin panel, a burst of `execute-js` calls, and a relay that is not healthy.

On the **Alerts** tab:

1. Enter a **Discord Webhook URL**, an **Email Destination**, or the two. **Test** sends a test message to that destination.
2. For each alert type, select **Discord**, **Email**, or the two. The types are in three groups: **Security**, **Operations** and **Analytics**.
3. Click **Save Settings**.

Email alerts need SMTP. See [Email](./configuration#email-password-reset--notifications).

**Recent Events** shows the last alerts. The list gets new data each 15 seconds.

## Ops switches

| Switch | Effect when on |
|--------|----------------|
| `maintenance_mode` | Each request gets `503`, except `/admin`, `/api/health` and `/api/status` |
| `disable_registration` | `POST /auth/register` gives 403 while the switch is on. The switch is in memory: it applies to one relay instance, and it is off again after a start of the relay. For a permanent setting, use `DISABLE_REGISTRATION=true` |

The relay keeps these switches in memory. A restart sets the two to off. With more than one relay instance, a switch applies only to the instance that got the request.

## The test runner

The **Tests** tab can start the integration tests and the documentation build of the relay. It is for a person who develops the relay.

**Run Full Test Suite** and **Regenerate Docs** start a process on the host of the relay. They are off by default, and the relay answers `403`. To turn them on, set `ADMIN_ENABLE_TEST_RUNNER=true`.

When the switch is on, a person with an admin session can run commands on the host. Keep it off on a relay that you do not develop on. See [Testing](./testing).

## If you lose the admin password

With SMTP, click **Forgot your password?** on the sign-in page of the dashboard. An admin account is also a user account.

Without SMTP, use `ADMIN_PASSWORD_RESET`:

1. Set `ADMIN_EMAIL` to the email of the admin account, and set `ADMIN_PASSWORD_RESET` to the new password. The password must have 8 characters or more, with an uppercase letter, a lowercase letter and a number.
2. Start the relay again. The relay sets the password and ends each session of the account.
3. Sign in with the new password.
4. Remove `ADMIN_PASSWORD_RESET`, because it holds the password in plain text.

The relay applies one value one time. A restart with the same value does not change the password again.

## All settings

[Admin Dashboard](./configuration#admin-dashboard) lists each `ADMIN_` variable with its default.
