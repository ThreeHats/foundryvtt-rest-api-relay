---
id: intro
title: Getting Started
sidebar_position: 1
---

# Getting Started with FoundryVTT REST API Relay

The FoundryVTT REST API Relay lets you drive your Foundry Virtual Tabletop world through a REST API, so you can build integrations, automations, and external tools against it.

## How It Works

The project consists of two main parts:

1. **The Relay Server:** A Go application that you can host yourself (or use the public one). It acts as a bridge. It manages WebSocket connections from your Foundry VTT instances and exposes a secure HTTP/WebSocket API for external apps.
2. **The Foundry VTT Module:** A module you install in your Foundry VTT setup. It connects to the relay server via WebSocket and authenticates with a per-browser connection token. It then listens for API commands to execute in your world.

## Choose your setup

You need a relay server and the Foundry module. For the relay, you have two options:

| | [Use the hosted relay](./hosted-relay) | [Host your own relay](./installation) |
|---|---|---|
| What you install | The Foundry module only | The relay with Docker, and the Foundry module |
| Cost | Free plan, or a paid plan with no monthly limit | Free |
| Monthly request limit | 20,000 on the free plan | None |
| Headless sessions (the API works with no Gamemaster in the world) | No | Yes |
| Who keeps the accounts and the keys | The public relay at `foundryrestapi.com` | Your machine |

If you are not sure, start with the hosted relay. You can move to your own relay later. Then you pair each world again and make new API keys.

Each of the two pages goes from the start to the first API call:

- **[Use the Hosted Relay](./hosted-relay):** make an account, install the module, pair the world, make a key, send a call.
- **[Host Your Own Relay](./installation):** start the relay with Docker Compose, make the accounts, connect Foundry, and the optional parts: HTTPS, mail, backups and updates.

## Navigation

- **[Foundry Module Setup](./foundry-module):** How to install, pair, and configure the module in Foundry VTT.
- **[Your First API Call](./first-api-call):** A simple tutorial to verify that your setup works.
- **[Authentication & Security Model](./authentication):** Credential types, threat model, and defense in depth.
- **[Scoped API Keys](./scoped-keys):** Production-grade integration credentials with narrow scopes and rate limits.
- **[Headless Sessions and Auto-Start](./headless-sessions):** How a relay that you host opens a world with no person in it.
- **[Server Configuration](./configuration):** Each environment variable of the relay.
- **[Building Cross-World Foundry Modules](./cross-world-modules):** How to build a Foundry module that reaches OTHER Foundry worlds via the WebSocket tunnel.
- **[Migrating to 4.0.0](./migration-v4):** What changed from 3.x, and the steps for an update.
- **[API Reference](/api):** Detailed documentation for all available API endpoints.
