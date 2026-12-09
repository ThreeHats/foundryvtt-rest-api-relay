# Foundry REST API

**A REST API bridge for Foundry Virtual Tabletop.** External tools, automations, and integrations use it to work with your Foundry VTT worlds.

[![Discord](https://img.shields.io/badge/Discord-Join-5865F2?logo=discord&logoColor=white)](https://discord.gg/U634xNGRAC)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

---

## What Is This?

Foundry VTT is a self-hosted virtual tabletop platform. It has no native API for external integrations. This project gives a **WebSocket relay server** that shows the data of your Foundry world through a clean REST API.

**Use cases:**
- Build custom dashboards or companion apps for your game
- Automate game master tasks (e.g., trigger macros, roll dice remotely)
- Integrate with MIDI controllers, stream decks, or voice assistants
- Create Discord bots that interact with your world data
- Run automated integration tests
- Develop tools that read/write actors, items, scenes, and more

## How It Works

```
┌─────────────────┐      WebSocket       ┌─────────────────┐      REST API      ┌─────────────────┐
│   Foundry VTT   │ ◄──────────────────► │  Relay Server   │ ◄────────────────► │  Your App/Tool  │
│   + Module      │                      │  (this repo)    │                    │                 │
└─────────────────┘                      └─────────────────┘                    └─────────────────┘
```

1. **Foundry Module** connects to the relay server via WebSocket
2. **Relay Server** exposes REST endpoints and routes requests to your Foundry world
3. **Your application** calls the REST API to search, read, create, and modify entities

## Project Components

| Component | Description |
|-----------|-------------|
| [**Relay Server**](https://github.com/ThreeHats/foundryvtt-rest-api-relay) (this repo) | Go (Chi) server with WebSocket relay and REST API |
| [**Foundry Module**](https://github.com/ThreeHats/foundryvtt-rest-api) | Foundry VTT module that connects your world to the relay |

---

## Quick Start

### 1. Get a Relay

**Option A: the public relay.** No setup: sign up at **[https://foundryrestapi.com](https://foundryrestapi.com)**. Your relay URL is `wss://foundryrestapi.com`. The [hosted relay guide](https://foundryrestapi.com/docs/hosted-relay) has each step.

> The public relay limits free accounts to 5,000 requests per month, plus a per-minute burst limit. For unlimited usage, self-host or [subscribe](https://foundryrestapi.com).

**Option B: self-host with Docker.** The [self-hosting guide](https://foundryrestapi.com/docs/installation) has the full steps: accounts, HTTPS, backups and troubleshooting.

```bash
curl -O https://raw.githubusercontent.com/ThreeHats/foundryvtt-rest-api-relay/main/docker-compose.local.yml
docker compose -f docker-compose.local.yml up -d
```

The server runs at `http://localhost:3010`.

### 2. Get Your API Key

1. Open your relay in a browser (`http://localhost:3010`, or the [public URL](https://foundryrestapi.com)) and sign in. Self-hosted: use the Sign Up form first.
2. Go to **API Keys** → **+ Create Scoped Key**, pick the scopes your integration needs, and copy the key. The dashboard shows it one time.

### 3. Install the Foundry Module

Install via manifest URL in Foundry VTT:
```
https://github.com/ThreeHats/foundryvtt-rest-api/releases/latest/download/module.json
```

Enable the module in your world. Then open **Game Settings** → **Configure Settings** → **REST API Connection** → **Manage Connection** and pair the browser with your relay:
- **Public relay:** `wss://foundryrestapi.com`
- **Self-hosted:** click **Edit URL** and enter `ws://localhost:3010` (or `wss://` if using HTTPS)

Then click **Pair** and approve the request on the dashboard.

Pairing is per browser. The connection token lives in the localStorage of that browser.

### 4. Make Your First API Call

```bash
curl -X GET "http://localhost:3010/clients" \
  -H "x-api-key: YOUR_API_KEY"
```

The response lists your connected Foundry worlds.

---

## API Overview

The REST API has endpoints in these resource groups:

| Endpoint Group | Description |
|---------------|-------------|
| `/clients` | List connected Foundry worlds |
| `/get`, `/create`, `/update`, `/delete` | CRUD operations for entities (actors, items, scenes, etc.) |
| `/search` | Search your Foundry database |
| `/roll` | Roll dice |
| `/macros` | List and execute macros remotely |
| `/encounter` | Combat encounter management |
| `/dnd5e` | D&D 5th Edition specific operations |
| `/structure` | World structure information |
| `/session` | Headless Foundry sessions (ChromeDP) |
| `and more` | Read the [api reference](https://foundryrestapi.com/docs/api) for more details |

**Authentication:** Include your API key in the `x-api-key` header for all requests.

📖 **[Full API Documentation](https://foundryrestapi.com/docs)**

---

## Installation Options

### Docker Compose (Recommended)

This is the service of [`docker-compose.local.yml`](docker-compose.local.yml), without its GPU comments:

```yaml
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

> Do not add a `command:` line. The image starts the relay binary (`/app/relay`) itself. The relay also generates `CREDENTIALS_ENCRYPTION_KEY` and `ADMIN_JWT_SECRET` at first start and saves them in `./data/.secrets.env`.

```bash
docker compose -f docker-compose.local.yml up -d
```

> A compose file from 3.x has no `FOUNDRY_URL_ALLOWLIST` line. Read the [4.0.0 migration guide](https://foundryrestapi.com/docs/migration-v4) before you update.

### Manual Installation

**Prerequisites:** Go 1.26+, Node.js and pnpm. Run `pnpm run frontend:install` and `pnpm run frontend:build` one time before the first start. They build the dashboard.

```bash
git clone https://github.com/ThreeHats/foundryvtt-rest-api-relay.git
cd foundryvtt-rest-api-relay

# Run with SQLite (recommended for local development)
cd go-relay && DB_TYPE=sqlite PORT=3010 go run ./cmd/server/

# Or use the wrapper script from the repository root
pnpm run local:sqlite
```

The SQLite driver is pure Go, so there is no native build step. The relay creates the database and runs its migrations at startup. See the [self-hosting guide](https://foundryrestapi.com/docs/installation) for the full steps.

---

## Configuration

Key environment variables (see [full configuration guide](https://foundryrestapi.com/docs/configuration) for details):

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `3010` | Server port |
| `DB_TYPE` | `sqlite` | Database type (`sqlite`, `postgres`) |
| `DATABASE_URL` | none | PostgreSQL connection string (required for `postgres` DB_TYPE) |
| `WEBSOCKET_PING_INTERVAL_MS` | `20000` | WebSocket ping interval for keep-alive |
| `CLIENT_CLEANUP_INTERVAL_MS` | `15000` | Interval for removing inactive clients |
| `REDIS_URL` | none | Redis URL for session storage in multi-instance deployments |
| `MONTHLY_REQUEST_LIMIT` | `0` (unlimited) | Monthly API request limit per free-tier user. `0` = unlimited. Paid subscribers are always unlimited |
| `PER_MINUTE_REQUEST_LIMIT` | `300` | Per-API-key request limit per minute (0 to disable) |
| `SMTP_HOST` | none | SMTP server hostname (enables email delivery) |
| `SMTP_PORT` | `587` | SMTP server port |
| `SMTP_USER` | none | SMTP auth username |
| `SMTP_PASS` | none | SMTP auth password |
| `SMTP_FROM` | `noreply@foundryvtt-relay.com` | From address for outgoing emails |
| `SMTP_SECURE` | `false` | Has no effect. The relay uses STARTTLS when the mail server offers it. Use port `587`. Port `465` (implicit TLS) does not work |
| `FRONTEND_URL` | `https://foundryrestapi.com` | Base URL for links in emails and Stripe redirects |

> **Self-hosting tip:** The Docker image has no monthly limit. `docker-compose.local.yml` also sets no per-minute limit. `docker-compose.postgres.yml` keeps the per-minute limit of 300 for each key. Set `PER_MINUTE_REQUEST_LIMIT=0` to remove it. When `STRIPE_SECRET_KEY` is not set, the relay hides the subscription UI (plan badge, upgrade button).

### Password Recovery

Users can reset their password via the "Forgot your password?" link on the login page. The flow:

1. User submits their email address
2. If SMTP is configured, the relay sends a reset link by email. **Without SMTP, the relay sends no reset link.** It writes the link to the log only when `LOG_PASSWORD_RESET_LINK=true`. For a lost admin password, set `ADMIN_PASSWORD_RESET`. See [Mail and password reset](https://foundryrestapi.com/docs/installation#mail-and-password-reset).
3. The reset link is valid for 1 hour. You can use it one time only.

**Password requirements** (enforced on both registration and reset):
- Minimum 8 characters
- At least one uppercase letter
- At least one lowercase letter
- At least one number

---

## Tech Stack

**Relay Server:**
- **Runtime:** Go
- **Framework:** Chi router
- **Real-time:** WebSocket (gorilla/websocket)
- **Database:** SQLite (default, modernc.org/sqlite), PostgreSQL + Redis (production)
- **Headless Browser:** ChromeDP (for unattended Foundry sessions)
- **Docs:** Docusaurus (API reference generated from Go doc comments)
- **Testing:** Go tests plus Jest integration tests

**Foundry Module:**
- TypeScript module for Foundry VTT
- Native search index, no other module required

---

## Documentation and Testing Development

Do not run `pnpm docs:generate` alone: it removes the examples from the API pages.

```bash
pnpm docs:install      # Install doc dependencies
pnpm test              # Run full integration tests while capturing examples
pnpm run docs:update   # Generate the API docs from the Go doc comments, then add the test examples
pnpm docs:dev          # Start docs server at localhost:3000
```

---

## Links

- 📖 [Documentation](https://foundryrestapi.com/docs)
- 🔀 [Migrating to 4.0.0](https://foundryrestapi.com/docs/migration-v4)
- 🤝 [Contributing Guide](https://foundryrestapi.com/docs/contributing)
- 💬 [Discord Community](https://discord.gg/U634xNGRAC)

---

## License

MIT © [ThreeHats](https://github.com/ThreeHats)

