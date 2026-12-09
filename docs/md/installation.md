---
id: installation
title: Host Your Own Relay
sidebar_label: Host Your Own Relay
sidebar_position: 2
---

# Host Your Own Relay

This page is the full guide to run the relay server on your own machine with Docker. You do not need it for the public relay: see [Use the Hosted Relay](./hosted-relay).

A relay that you host has no monthly request limit and can run [headless sessions](./headless-sessions). You keep the accounts, the keys and the data on your machine.

The sequence is:

1. [Start the relay](#quick-start-with-docker-compose).
2. [Make the accounts](#accounts).
3. [Connect Foundry to your relay](#connect-foundry-to-your-relay).
4. Make a scoped API key and send [your first API call](./first-api-call).

The other sections are optional. Read [HTTPS with a reverse proxy](#https-with-a-reverse-proxy) before you open the relay to the internet.

## Requirements

- **Foundry VTT:** version 12, 13 or 14, with the [REST API module](./foundry-module). The module does not install on a version before 12.
- **Docker:** Docker Engine with Docker Compose 2.24 or later, or a current Docker Desktop. The command is `docker compose`, with a space. The old `docker-compose` command (Compose 1) cannot read the compose files of this project.
- **Processor:** the Docker image is for x86-64 (`amd64`). It contains Google Chrome, which has no Linux package for ARM.
- **Memory without headless sessions:** the public relay runs on machines with 1 GB of memory, with headless sessions off.
- **Memory with headless sessions:** plan for 4 GB. This number is an estimate from the maintainer and not a measured limit. Each headless session is a full Foundry world in a Chrome browser. A session uses an estimated 300 MB to 500 MB, and a world with many modules uses more. The JavaScript heap of Chrome can grow to `CHROME_JS_HEAP_MB` (default: `2048`).
- **Disk:** the project has no measured number. The image contains Ubuntu 24.04, Google Chrome and Node.js. The data directory (`./data`) holds the SQLite database, the Chrome profile cache and the browser logs.

To limit the memory of headless sessions, set `MAX_HEADLESS_SESSIONS`. See [Headless Sessions](./configuration#headless-sessions).

## Quick start with Docker Compose

**Install Docker first:**

- Linux: [Docker Engine](https://docs.docker.com/engine/install/) and the [Compose plugin](https://docs.docker.com/compose/install/linux/)
- Windows or Mac: [Docker Desktop](https://docs.docker.com/get-started/get-docker/)

1. Make a folder, download the compose file, and start the relay:

    ```bash
    mkdir foundry-relay && cd foundry-relay
    curl -O https://raw.githubusercontent.com/ThreeHats/foundryvtt-rest-api-relay/main/docker-compose.local.yml
    docker compose -f docker-compose.local.yml up -d
    ```

2. Make sure that the relay runs:

    ```bash
    curl http://localhost:3010/api/health
    ```

    The answer contains `"status":"ok"`.

3. Open `http://localhost:3010` in a browser. The page is the dashboard of your relay.

You do not have to clone the repository. The compose file uses the image `threehats/foundryvtt-rest-api-relay:latest` from Docker Hub and the SQLite database, which is one file. The relay listens on port `3010`. It keeps all its data in the `data` folder next to the compose file.

Do not add a `command:` line to the compose file. The image starts the relay itself.

Run each `docker compose` command of this page in the folder that holds the compose file.

## Settings

The relay reads its settings from environment variables. With the compose file, put them in a file with the name `.env` next to the compose file. The file is optional, and the relay runs on its defaults without it.

To start from the example file, which lists each variable as a comment:

```bash
curl -o .env https://raw.githubusercontent.com/ThreeHats/foundryvtt-rest-api-relay/main/.env.example
```

Or make an empty `.env` and add only the lines that you need. After each change, create the container again:

```bash
docker compose -f docker-compose.local.yml up -d
```

[Server Configuration](./configuration) lists each variable and its default.

## Accounts

The relay has two types of account:

- A **user account** owns worlds and API keys. Each person who uses your relay makes one on the dashboard.
- An **admin account** is a user account that can also open the admin panel.

If you are the only user, one admin account is sufficient.

### The first admin account

1. Add these lines to `.env`. Use a password of 8 characters or more, with an uppercase letter, a lowercase letter and a number. The relay does not check this value at start, thus a weak password also works. Do not use one:

    ```bash
    ADMIN_EMAIL=you@example.com
    ADMIN_PASSWORD=ChangeThisPassword1
    ```

2. Create the container again:

    ```bash
    docker compose -f docker-compose.local.yml up -d
    ```

At start, the relay makes this account if it does not exist. If a user account with that email exists, the relay makes it an admin. The relay does not change the password of an account that exists. After the first start you can remove `ADMIN_PASSWORD` from `.env`.

### The admin panel

The admin panel is for the operator of the relay, not for its users. Open `http://localhost:3010/admin` and log in with the admin email and password. The dashboard of an admin account also has an **Admin Panel** link.

In the panel you can:

- See each account, disable an account, and revoke its keys (**Users**).
- See the worlds that are connected and all the keys (**Clients**, **All Keys**).
- Read the audit log, the metrics and the alerts.
- See the relay version and the health of the relay (**Health**).
- See and stop headless sessions (**Sessions**).

To limit who can open `/admin`, set `ADMIN_ALLOWED_IPS`. See [Admin Dashboard](./configuration#admin-dashboard).

### User accounts

1. Open the dashboard of the relay.
2. Click **Sign Up**.
3. Enter an email and a password.

Without SMTP, the relay sends no mail, and a new account can be used immediately. With SMTP, the relay sends a verification mail, and the account must open the link in it before its keys and worlds work.

To stop new sign-ups after you made your accounts, set `DISABLE_REGISTRATION=true`.

## Connect Foundry to your relay

Install the module and pair the world with the steps in [Foundry VTT Module Setup](./foundry-module). In the pairing dialog, click **Edit URL** first and enter the URL of your relay. The default is the public relay.

The module accepts only a URL that starts with `ws://` or `wss://`. It refuses `http://` and `https://`.

| Where the relay is | Relay URL in the module |
|--------------------|-------------------------|
| On the machine of the browser that runs Foundry | `ws://localhost:3010` |
| On a different machine of your LAN | `ws://192.168.1.42:3010` (the LAN address of the relay host) |
| Behind a reverse proxy with HTTPS | `wss://relay.example.com` |

Three rules apply:

- **The address is the address as the browser of the GM sees it.** The module runs in that browser, not on the Foundry server. `localhost` is correct only when the browser and the relay are on the same machine.
- **`ws://` is for a private address only.** The module accepts `ws://` for `localhost`, a LAN address (`10.x`, `172.16.x` to `172.31.x`, `192.168.x`), a Tailscale address, a name with no dot (a Docker service name) and names that end in `.local`, `.lan`, `.internal`, `.home.arpa` or `.ts.net`. For each other host it shows "Use wss:// for a relay on a public host."
- **A Foundry page on `https://` needs a `wss://` relay.** A browser does not let an HTTPS page open a `ws://` connection. The only exceptions are `localhost` and `127.0.0.1`. If your players reach Foundry through HTTPS, put the relay behind HTTPS too.

The relay listens on all network interfaces, thus other devices of your LAN can reach it at the LAN address of the Docker host. If a device cannot reach the relay, make sure that the firewall of the host permits port `3010`.

The log shows two addresses at start:

```
INF Local URL url=http://localhost:3010
INF LAN URL (reachable from other devices on your network) url=http://172.18.0.2:3010
```

In Docker, do not use the address of the `LAN URL` line. It is the address of the container in the Docker network, and other devices cannot reach it. The line is correct only for a relay that runs without Docker.

Your apps use the same address with `http://` or `https://`, for example `http://192.168.1.42:3010/clients`.

A world pairs with one relay URL. If the URL of your relay changes, for example from `ws://` to `wss://`, pair the world again. The accounts and the API keys stay valid.

## HTTPS with a reverse proxy

A reverse proxy is a web server that receives the HTTPS requests and sends them to the relay. Use one when the relay must be reachable from the internet. Do not open port `3010` to the internet directly: the relay itself speaks only plain HTTP.

### What the proxy must do

- Pass WebSocket connections. The paths are `/relay` (the Foundry module) and `/ws/api` (apps).
- Pass the `Host` header, and set `X-Forwarded-Proto` to `https`. The relay uses them to build the pairing link and the key approval link when `FRONTEND_URL` is not set.
- Put the client address in the last entry of `X-Forwarded-For`. The proxy can append the address to the header of the client, or replace the header. The relay reads only the last entry, thus a client cannot change its address with a header of its own.
- Permit a large request body. `POST /upload` accepts up to `MAX_UPLOAD_SIZE_MB` (default: `500`).
- Not buffer the response of an event stream (the routes that end in `/subscribe`). Through a proxy that buffers, the client gets no event.
- Wait long for an answer. The first request to an offline world with headless auto-start can take more than one minute. The relay sends a WebSocket ping each 20 seconds and a stream keepalive each 15 seconds, thus an idle timeout of 60 seconds is sufficient for these connections.

### What you must set on the relay

Put these lines in `.env`:

```bash
TRUST_PROXY=true
FRONTEND_URL=https://relay.example.com
```

- `TRUST_PROXY=true` makes the relay read the client address from the last `X-Forwarded-For` entry. Without it, the relay sees the address of the proxy for each request, and all users share one rate limit. For example, the whole relay then gets 5 logins in 15 minutes. Set it only when the relay port is reachable through the proxy only.
- `FRONTEND_URL` is the public address of the relay. The links in mail, the pairing link and the key approval link start with this value. Without it, the password reset link and the verification link go to `https://foundryrestapi.com`.

If each person opens the admin panel through HTTPS, you can also set `ADMIN_SECURE_COOKIES=true`. The session cookie of the admin panel then has the `Secure` flag, and a browser sends it only through HTTPS.

### Example: Caddy

[Caddy](https://caddyserver.com/) gets a certificate from Let's Encrypt itself. It needs no extra configuration for the relay: it passes WebSocket connections and the `Host` header, sets `X-Forwarded-Proto`, replaces the `X-Forwarded-For` header of the client, sends an event stream with no buffer, and has no body limit and no idle timeout. This example uses the name `relay.example.com`. Before you start:

- The DNS name must point to the public address of your host.
- Ports `80` and `443` of the host must be reachable from the internet. On a home network, forward them in the router.

1. Stop the relay:

    ```bash
    docker compose -f docker-compose.local.yml down
    ```

2. Make a file with the name `Caddyfile` next to the compose file. Replace the name with your name:

    ```
    relay.example.com {
        reverse_proxy relay:3010
    }
    ```

3. Replace the content of `docker-compose.local.yml` with this content. The relay service has no `ports:` block now, thus only Caddy can reach it:

    ```yaml
    services:
      relay:
        image: threehats/foundryvtt-rest-api-relay:latest
        container_name: foundryvtt-rest-api-relay
        env_file:
          - path: .env
            required: false
        environment:
          - DB_TYPE=sqlite
          - APP_ENV=production
          - PER_MINUTE_REQUEST_LIMIT=${PER_MINUTE_REQUEST_LIMIT:-${API_KEY_RATE_LIMIT:-0}}
          - FOUNDRY_URL_ALLOWLIST=${FOUNDRY_URL_ALLOWLIST:-*}
        volumes:
          - ./data:/app/data
        restart: unless-stopped

      caddy:
        image: caddy:2
        ports:
          - "80:80"
          - "443:443"
        volumes:
          - ./Caddyfile:/etc/caddy/Caddyfile:ro
          - caddy_data:/data
          - caddy_config:/config
        restart: unless-stopped

    volumes:
      caddy_data:
      caddy_config:
    ```

4. Put the two lines of [What you must set on the relay](#what-you-must-set-on-the-relay) in `.env`, with your name.

5. Start the two services:

    ```bash
    docker compose -f docker-compose.local.yml up -d
    ```

6. Make sure that the relay answers through the proxy:

    ```bash
    curl https://relay.example.com/api/health
    ```

7. In Foundry, set the relay URL to `wss://relay.example.com` and pair the world again.

Your apps now use `https://relay.example.com`.

To try the example on a machine with no public name, add the line `tls internal` above `reverse_proxy` in the `Caddyfile`. Caddy then signs the certificate itself, and a client must trust the root certificate of Caddy or skip the certificate check (`curl -k`). Do not use `tls internal` for a relay that other people use.

### Notes for nginx

nginx needs more configuration than Caddy. These lines go in the `location /` block that sends the requests to the relay:

```nginx
proxy_pass http://relay:3010;
proxy_http_version 1.1;
proxy_set_header Upgrade $http_upgrade;
proxy_set_header Connection "upgrade";
proxy_set_header Host $host;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
client_max_body_size 500m;
proxy_buffering off;
proxy_request_buffering off;
proxy_read_timeout 300s;
proxy_send_timeout 300s;
```

Each group of lines has a function:

| Lines | Without them |
|-------|--------------|
| `proxy_http_version`, `Upgrade`, `Connection` | A WebSocket connection does not open. The client gets `400` |
| `Host`, `X-Forwarded-Proto` | The relay gets the name `relay:3010` and the scheme `http`. Without `FRONTEND_URL`, the pairing link and the key approval link then have an address that a browser cannot open |
| `X-Forwarded-For` | The relay sees the address of nginx for each request |
| `client_max_body_size` | The default of nginx is 1 MB. nginx refuses a larger upload with its own `413` page. Use the value of `MAX_UPLOAD_SIZE_MB` |
| `proxy_buffering off` | No effect with relay 4.0, which turns the buffer off for each event stream itself. With an older relay, the client of an event stream gets no event |
| `proxy_request_buffering off` | nginx writes each upload to its disk before it sends the upload to the relay |
| `proxy_read_timeout`, `proxy_send_timeout` | The default of nginx is 60 seconds. This is sufficient for an idle WebSocket and an idle event stream, but a request that waits for a headless start can get `504` |

`$host` does not contain the port. If the public port of the relay is not `443`, use `proxy_set_header Host $http_host;`, or set `FRONTEND_URL`. If you do not, the pairing link and the key approval link have no port.

The lines go in a `server` block that has `listen 443 ssl;` and your certificate.

### A full example with Foundry, SWAG and DuckDNS

[Relay + App + DNS Example](./relay-app-duckdns-example) is a full procedure from a contributor. It puts Foundry and the relay behind the SWAG proxy (nginx) with a free DuckDNS name, from the router setup to the certificates.

The proxy tests of this project run the nginx site files of that guide in a SWAG container with relay 4.0. These notes apply to the relay in that setup:

- Foundry is on port `443` of your name, and the relay is on port `3010` of the same name. Forward ports `80`, `443` and `3010` in the router.
- The relay URL in the module is `wss://your-name.duckdns.org:3010`. Your apps use `https://your-name.duckdns.org:3010`.
- SWAG sends the `Host` header with no port. Thus the relay must have `FRONTEND_URL` with the port, as the compose file of the guide has it. Without it, the pairing link and the key approval link go to port `443`, which is Foundry.
- The guide uses `VALIDATION=http`. Let's Encrypt then connects to port `80` of your name, and SWAG does not use `DUCKDNSTOKEN`. Only the `duckdns` container needs the token, to keep the address of your name current.
- For the first start, add `- STAGING=true` to the environment of the `swag` service. SWAG then uses the staging server of Let's Encrypt, which has high rate limits. A browser does not trust a staging certificate. When SWAG gets a certificate, remove the line and create the container again.
- Restart SWAG one time after its first start: `docker compose restart swag`. At the first start, SWAG starts nginx before the new certificate is in place, and nginx sends the self-signed certificate of the image until a restart.
- SWAG contains fail2ban. Its `nginx-unauthorized` jail counts each answer with the status `401` in the nginx log. After 5 of them in 10 minutes from one public address, it blocks that address for 10 minutes. The relay answers `401` for a wrong API key and for a wrong password. Thus an app with a wrong key can lose access to the relay and to Foundry. Private addresses are exempt. The jail settings are in `data/swag/config/fail2ban/jail.local`.

## Data, secrets and backups

All the data of the relay is in the `data` folder next to the compose file. In the container, it is `/app/data` (`DATA_DIR`).

| File | Content |
|------|---------|
| `data/relay.db`, `data/relay.db-wal`, `data/relay.db-shm` | The SQLite database: accounts, key hashes, worlds, stored credentials, logs |
| `data/.secrets.env` | `CREDENTIALS_ENCRYPTION_KEY` and `ADMIN_JWT_SECRET`. The relay generates the two values at the first start |
| `data/chrome-profile/`, `data/browser-logs/` | The cache and the console logs of headless Chrome. You do not have to back them up |

`CREDENTIALS_ENCRYPTION_KEY` encrypts the Foundry passwords for headless sessions and the webhook signing secrets. It must not change. With a different key, the relay cannot read these stored values, and you must enter them again.

To make a backup, stop the relay and copy the folder:

```bash
docker compose -f docker-compose.local.yml down
sudo cp -a data data-backup-$(date +%F)
docker compose -f docker-compose.local.yml up -d
```

On Linux, the copy needs `sudo`. The files belong to the user of the container (UID `1001`), and only that user can read `.secrets.env`. Without `sudo`, `cp` shows "Permission denied" and the copy has no `.secrets.env`.

Copy the full folder. The database and `.secrets.env` belong together, and a copy of `relay.db` without its `-wal` file can be incomplete while the relay runs.

To restore a backup, stop the relay, replace the `data` folder with the copy (`sudo cp -a`), and start the relay.

To move the relay to a different machine, copy the compose file, `.env` and the `data` folder. Keep the owner of the files: use `sudo cp -a`, `sudo rsync -a` or `sudo tar`.

If you set `CREDENTIALS_ENCRYPTION_KEY` or `ADMIN_JWT_SECRET` in `.env`, the relay uses these values and not the file. Then keep a backup of `.env` also.

## Mail and password reset

The relay sends mail for the password reset, for the email verification and for notifications. Mail is optional. To turn it on, set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` and `SMTP_FROM` in `.env`, and set `FRONTEND_URL` to the address of your relay. See [Email](./configuration#email-password-reset--notifications).

Without SMTP, the relay sends no reset link. You have two other methods:

- **A user forgot the password:** set `LOG_PASSWORD_RESET_LINK=true`. The user clicks **Forgot your password?** on the login page, and the relay writes the reset link to its log. Give the link to the user. Each person who can read the log can use the link for one hour, thus set this only when you control who reads the log.
- **You forgot the admin password:** set `ADMIN_PASSWORD_RESET` to a new password and `ADMIN_EMAIL` to the email of the admin account. Create the container again, log in, then remove `ADMIN_PASSWORD_RESET` from `.env`.

## Headless sessions

A headless session lets the API reach a world when no Gamemaster has it open. The relay runs Chrome with no window and logs in to Foundry. [Headless Sessions and Auto-Start](./headless-sessions) is the setup guide. It also tells which Foundry URL a relay in a container can reach.

To turn headless sessions off, set `ALLOW_HEADLESS=false`.

### GPU Acceleration (Optional)

GPU acceleration improves headless Chrome performance for screenshots, sheet rendering, and canvas-heavy operations. The relay auto-detects the best available option after you expose the device.

- **NVIDIA (Linux):** install `nvidia-container-toolkit`, set it as the default Docker runtime, and restart Docker. The image already requests the right capabilities, thus the compose file needs no change. [GPU Acceleration in Docker](./configuration#gpu-acceleration-in-docker) has the full setup.
- **Intel / AMD (Linux):** expose `/dev/dri` in your compose file. `docker-compose.local.yml` holds a commented-out example.
- **Windows (Docker Desktop + WSL2):** NVIDIA passthrough works. Do the Linux steps inside WSL2.
- **Mac:** no GPU passthrough available, so the relay falls back to software rendering automatically and still works.

On Linux, use Docker Engine CE, not Docker Desktop. Docker Desktop on Linux runs in a VM and cannot pass through the GPU.

:::note NVIDIA toolkit version
Requires `nvidia-container-toolkit` >= ~1.14. Some distros (Pop!_OS, Ubuntu) ship older versions. If you see `nvidia-container-runtime did not terminate successfully: exit status 2`, upgrade from the NVIDIA repo:
```bash
sudo apt-get install \
  nvidia-container-toolkit=1.19.0-1 \
  nvidia-container-toolkit-base=1.19.0-1 \
  libnvidia-container-tools=1.19.0-1 \
  libnvidia-container1=1.19.0-1
sudo systemctl restart docker
```
:::

## PostgreSQL

SQLite is sufficient for one relay instance. To use PostgreSQL, or to run more than one instance, see [PostgreSQL Setup](./postgres-setup).

## Stop and update

Stop the relay:

```bash
docker compose -f docker-compose.local.yml down
```

Update to the newest image:

```bash
docker compose -f docker-compose.local.yml pull
docker compose -f docker-compose.local.yml up -d
```

[Update Docker Image](./update-docker-image) gives the update steps one by one, and tells how to remove old images.

:::warning Update from 3.x to 4.0.0
Before the first start of 4.0.0, make a [backup](#data-secrets-and-backups) and do the steps in [Migrating to 4.0.0](./migration-v4#steps-for-self-hosters). The first 4.0 start changes the database, and you cannot undo the change without the backup.
:::

The tag `latest` moves to each new release. To stay on one release until you decide to update, replace `latest` in the `image:` line with a release tag.

## Read and limit the log

The relay writes its log to the standard output of the container. It writes no log file, and Docker keeps the output.

Show the log and stay on it:

```bash
docker compose -f docker-compose.local.yml logs -f relay
```

Show only the last 200 lines, or only the last hour:

```bash
docker compose -f docker-compose.local.yml logs --tail 200 relay
docker compose -f docker-compose.local.yml logs --since 1h relay
```

Save the log to a file on the host:

```bash
docker compose -f docker-compose.local.yml logs --no-color relay > relay.log
```

With the default `json-file` log driver, Docker sets no size limit, thus the log of a container grows until you remove the container. To set a limit, add a `logging` block to the `relay` service in your compose file:

```yaml
services:
  relay:
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"
```

Docker then keeps at most 3 files of 10 MB for the container. Create the container again to apply the change:

```bash
docker compose -f docker-compose.local.yml up -d --force-recreate
```

`LOG_LEVEL` sets how much the relay writes: `debug`, `info` (the default), `warn` or `error`. Set it in `.env`. See [Server Configuration](./configuration).

## Manual Installation (No Docker)

1. **Prerequisites:** Go 1.26+, Node.js v18+ and pnpm (for the frontend build and the tests), Chromium/Chrome (for headless sessions)

2. **Clone and run:**
    ```bash
    git clone https://github.com/ThreeHats/foundryvtt-rest-api-relay.git
    cd foundryvtt-rest-api-relay
    pnpm run frontend:install
    pnpm run frontend:build
    pnpm run local:sqlite
    ```

    The two `frontend` commands build the dashboard. Without them the relay runs, but it has no dashboard and no admin panel.

    Or build the binary directly:
    ```bash
    cd go-relay
    go build -o relay ./cmd/server/
    DB_TYPE=sqlite PORT=3010 FOUNDRY_URL_ALLOWLIST='*' ./relay
    ```

The server runs at `http://localhost:3010`. Without `DATA_DIR`, the data folder is `data` in the root of the repository.

`FOUNDRY_URL_ALLOWLIST=*` lets headless Chrome reach a Foundry on localhost, a LAN, or Tailscale. The compose files set it for you. Set it yourself when you run the binary or `docker run` with no compose file. Link-local addresses and the cloud metadata address stay blocked. See [Outbound Request Security](./configuration#outbound-request-security-ssrf).

## Troubleshooting

Read the relay log first: see [Read and limit the log](#read-and-limit-the-log). For the module, open the browser console of Foundry with F12.

### The relay does not start

| Symptom | Cause and correction |
|---------|----------------------|
| `docker-compose: command not found`, or an error about `env_file` when the compose file loads | The Docker Compose version is too old. The compose files need Compose 2.24 or later. Install the current Docker Engine and Compose plugin from the Docker repository, not the `docker-compose` package of an old Linux release. `docker compose version` shows the version |
| `no configuration file provided` | The command has no `-f docker-compose.local.yml`, or you are not in the folder of the compose file |
| `exec format error`, or a platform warning on a Raspberry Pi or an ARM Mac | The image is for x86-64 only |
| `port is already allocated`, or `address already in use` | A different container or a different program uses port `3010`. Change the left number of the `ports:` line, for example `"3011:3010"` |
| A warning about a variable that is not set, with a name that looks like a part of a password | A value in the compose file contains `$`. Write `$$` for each `$`, or move the value to `.env` |
| The container starts again and again after an update to 4.0 | Read the log. Some settings are necessary in 4.0: see [Migrating to 4.0.0](./migration-v4#steps-for-self-hosters) |

### The module does not connect

| Symptom | Cause and correction |
|---------|----------------------|
| "The relay URL is not valid. It must start with ws:// or wss://." | The URL starts with `http://` or `https://`. Use `ws://` or `wss://` |
| "Use wss:// for a relay on a public host." | The URL is `ws://` with a public name or address. Put the relay behind HTTPS and use `wss://`, or use the LAN address |
| The browser console shows a mixed content error | Foundry is on `https://` and the relay URL is `ws://`. Use a `wss://` relay |
| The connection fails with `ws://localhost:3010` | The relay is not on the machine of your browser. Use the address of the relay host |
| The **Pair** button opens a page that does not load | `FRONTEND_URL` has an address that your browser cannot reach, or the proxy does not pass the `Host` header. Set `FRONTEND_URL` to the address that you type in the browser. As an alternative, click **Enter Code** and use a code from the **Connections** page |
| "Invalid pairing code", "Pairing code expired" or "Pairing code was already used" | The code is for a different relay or a different account, it is older than 10 minutes, or a world used it before. Make a new code on the dashboard of the relay that the module points at |
| "The relay URL does not match the relay this browser paired with" | The relay URL changed after the pairing. Pair the world again |
| The world asks for a new pairing after each pairing | The account is disabled, or its email is not verified. Look at the account in the admin panel |

### The API gives no worlds or an error

| Symptom | Cause and correction |
|---------|----------------------|
| `GET /clients` gives `"total": 0` | The API key and the world must belong to the same account on the same relay. A key from `foundryrestapi.com` does not work on your relay, and a world that is paired with the public relay does not show on your relay. Make sure that the module points at your relay, and make the key on the dashboard of your relay |
| The answer is the Foundry login page, or `404` for each route | The base URL of your app is the Foundry address. Use the relay address, for example `http://localhost:3010` |
| `401` with a key that is correct | The key is from a different relay or account, or the request does not send it in the `x-api-key` header |
| `403` | The key does not have the scope of the route. Edit the key on the **API Keys** page |
| `404` with "Invalid client ID" | No Gamemaster has the world open, or the `clientId` is wrong. A Gamemaster must have the world open in a paired browser, or set up [headless auto-start](./headless-sessions) |
| `429` | A key sent more than `PER_MINUTE_REQUEST_LIMIT` requests in one minute (default: `300`; `docker-compose.local.yml` sets `0`, which is no limit). Set the variable to `0` to remove the limit |
| `413` behind a proxy | The body limit of the proxy is too small. See [Notes for nginx](#notes-for-nginx) |
| Behind nginx, a WebSocket connection gets `400` | The nginx configuration does not have the `Upgrade` and `Connection` lines. See [Notes for nginx](#notes-for-nginx) |
| A headless session fails with `ERR_CONNECTION_REFUSED` for `http://localhost:30000` | In a container, `localhost` is the container. See [The Foundry URL](./headless-sessions#the-foundry-url) |
| Behind a proxy, a login gets "too many requests" after a small number of logins | `TRUST_PROXY` is not set. See [What you must set on the relay](#what-you-must-set-on-the-relay) |
| The password reset link goes to `foundryrestapi.com` | `FRONTEND_URL` is not set |
