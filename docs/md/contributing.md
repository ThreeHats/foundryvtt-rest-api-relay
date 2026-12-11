---
id: contributing
title: Contributing
sidebar_position: 15
---

# Contributing

Welcome! This guide covers what you need to know to contribute to the Foundry REST API project. It explains the codebase architecture and the development patterns for bug fixes, new features, and documentation.

## Project Architecture

The Foundry REST API consists of two interconnected repositories:

### 1. Relay Server (`foundryvtt-rest-api-relay`)

The relay server is a Go application that:
- Serves HTTP REST endpoints for external clients
- Manages WebSocket connections to Foundry clients
- Handles authentication and session management
- Routes requests between HTTP clients and Foundry instances

### 2. Foundry Module (`foundryvtt-rest-api`)

The Foundry module is a TypeScript module that:
- Runs inside Foundry VTT as a GM-only module
- Connects to the relay server via WebSocket
- Handles incoming requests from the relay
- Executes Foundry API calls and returns results

```
┌─────────────────┐     HTTP      ┌─────────────────┐   WebSocket   ┌─────────────────┐
│  External App   │ ─────────────▶│  Relay Server   │◀─────────────▶│  Foundry VTT    │
│  (Your Code)    │◀───────────── │  (Go/Chi)       │               │  (Module)       │
└─────────────────┘               └─────────────────┘               └─────────────────┘
```

## Development Setup

### Prerequisites

- **Go 1.26+** for the relay server
- **Node.js 18+** and **pnpm** for frontend, docs, and tests
- **Foundry VTT** with a valid license
- **Git** for version control

### Setting Up the Relay Server

1. **Fork the repository** on GitHub: [ThreeHats/foundryvtt-rest-api-relay](https://github.com/ThreeHats/foundryvtt-rest-api-relay)
2. Clone your fork:

```bash
git clone https://github.com/YOUR_USERNAME/foundryvtt-rest-api-relay.git
cd foundryvtt-rest-api-relay

# Start development server (SQLite)
pnpm run local:sqlite
```

### Setting Up the Module

1. **Fork the repository** on GitHub: [ThreeHats/foundryvtt-rest-api](https://github.com/ThreeHats/foundryvtt-rest-api)
2. Clone your fork:

```bash
git clone https://github.com/YOUR_USERNAME/foundryvtt-rest-api.git
cd foundryvtt-rest-api

pnpm install
```

3. Create a `.env` file to specify your Foundry modules directory:

```bash
# .env
FOUNDRY_VTT_DATA_MODULES_PATH="/path/to/your/FoundryVTT/Data/modules"
```

4. Build the module (the build puts it in the modules directory that you set):

```bash
pnpm build
```

:::note
The build process automatically copies the module to your Foundry modules directory based on the `FOUNDRY_VTT_DATA_MODULES_PATH` environment variable. If not set, it defaults to the Windows AppData location.
:::

## Repository Structure

### Relay Server Structure

```
foundryvtt-rest-api-relay/
├── go-relay/
│   ├── cmd/
│   │   ├── server/main.go       # Application entry point
│   │   └── docgen/main.go       # API documentation generator
│   └── internal/
│       ├── config/              # Environment variable loading
│       ├── database/            # DB initialization, migrations (SQLite + Postgres)
│       ├── server/              # Chi router setup, middleware wiring
│       ├── handler/             # HTTP route handlers
│       │   ├── helpers/         # Response helpers, parameter extraction
│       │   ├── entity.go        # Entity CRUD, search, rolls, encounters, etc.
│       │   ├── dnd5e.go         # D&D 5e system-specific endpoints
│       │   ├── auth.go          # Auth routes + scoped API key management
│       │   ├── stripe.go        # Stripe billing
│       │   └── ...
│       ├── middleware/          # Auth, rate limiting, request forwarding
│       ├── ws/                  # WebSocket client management, message routing
│       ├── model/               # Database models (User, ApiKey, etc.)
│       ├── service/             # Email, encryption, API key validation
│       ├── worker/              # Headless browser session management
│       ├── cron/                # Scheduled jobs (daily/monthly resets)
│       ├── alerts/              # Alert rules and dispatch
│       ├── condition/           # Condition grammar for conditional batch operations
│       ├── counter/             # Batched per-user request counters
│       ├── metrics/             # Prometheus metrics
│       └── urlguard/            # SSRF allowlist for outbound Foundry URLs
├── frontend/                    # Astro/Svelte dashboard frontend
├── docs/                        # Docusaurus documentation site
├── tests/                       # Jest integration tests
└── scripts/                     # Build and utility scripts
```

### Module Structure

```
foundryvtt-rest-api/
├── src/
│   ├── ts/
│   │   ├── module.ts         # Module entry point, Foundry hooks, public API
│   │   ├── constants.ts      # Module ID, settings keys, setting registration
│   │   ├── types.ts          # TypeScript types, WSCloseCodes
│   │   ├── network/
│   │   │   ├── webSocketManager.ts    # WebSocket connection
│   │   │   ├── webSocketEndpoints.ts  # Router registration
│   │   │   ├── eventChannels.ts       # Event channel subscriptions
│   │   │   ├── remoteRequest.ts       # Cross-world remote-request tunnel
│   │   │   ├── streaming/             # Interactive session streaming
│   │   │   └── routers/
│   │   │       ├── baseRouter.ts      # Router base class
│   │   │       ├── all.ts             # Router exports
│   │   │       ├── entity.ts          # Entity handlers
│   │   │       └── ...                # One router per domain
│   │   ├── systems/          # Game system integrations
│   │   │   ├── IRestApiSystem.ts
│   │   │   ├── adapter.ts
│   │   │   ├── dnd5e.ts
│   │   │   └── a5e.ts
│   │   └── utils/
│   │       ├── logger.ts
│   │       ├── serialization.ts
│   │       ├── search.ts
│   │       └── ...           # Dialogs, permissions, patching, versions
│   ├── module.json           # Foundry module manifest
│   ├── languages/            # Localization files
│   └── styles/
└── tests/                    # Unit tests
```

:::note
There is no `settings.ts`. The module registers its settings from `constants.ts`.
:::

## Adding a New Endpoint

Adding a new API endpoint requires changes to both repositories. Here is the complete process:

### Step 1: Add the Route Handler (Relay Server)

Create or update a handler in `go-relay/internal/handler/`:

A route config is a function that returns a `helpers.APIRouteConfig`. The doc comment above it feeds the documentation generator. The generator reads the first line as the endpoint title, the paragraph below it as the description, and the `@tag` and `@returns` annotations. It reads each parameter from the `ParamDef` entries, so a `Description` on every `ParamDef` is what documents that parameter. After you change a doc comment, run `pnpm run docs:update` from the repository root. Do not run `go run ./cmd/docgen` alone, because it removes the injected examples.

```go
// go-relay/internal/handler/entity.go (or a new file)

// My feature endpoint title
//
// Detailed description of what this endpoint does.
// @tag MyFeature
// @returns Result of the operation
func myFeatureAction() helpers.APIRouteConfig {
    return helpers.APIRouteConfig{
        // Type is the WebSocket action type sent to the Foundry module.
        Type: "my-action",
        RequiredParams: []helpers.ParamDef{
            {Name: "targetUuid", From: []helpers.ParamSource{helpers.FromBody},
                Type: helpers.TypeString, Required: true,
                Description: "UUID of the target entity"},
        },
        OptionalParams: []helpers.ParamDef{
            clientIDParam(),
            {Name: "amount", From: []helpers.ParamSource{helpers.FromBody},
                Type: helpers.TypeNumber,
                Description: "Amount to modify (default: 1)"},
        },
    }
}
```

`APIRouteConfig` also holds optional hooks: `Timeout`, `ValidateParams` for custom checks, `BuildPayload` to shape the WebSocket payload, `BuildPendingRequest` for extra pending-request fields, and `AfterForward` for side effects such as notifications. Shared parameters have helper constructors, for example `clientIDParam()` and `userIDParam()` in `entity.go`.

Routes that do not forward to the module (SSE streams, relay-local handlers) are plain `http.HandlerFunc` values. Those use `@param` annotations in the doc comment, because they have no `ParamDef` list. See `sseRollSubscribe` in `routes.go`.

### Step 2: Register the Route (Relay Server)

Add the route in `go-relay/internal/handler/routes.go`:

```go
// In RegisterAPIRoutes function, inside the group that carries the scope
r.Post("/my-feature/do-something", h(mgr, pending, myFeatureAction))
```

`h(mgr, pending, builder)` calls `helpers.CreateAPIRoute` with the config the builder returns. `CreateAPIRoute` extracts and validates the parameters, resolves the target client, stores a `PendingRequest`, and forwards the message to the Foundry module. Put the route in the `r.Group` that applies the scope your endpoint needs, for example `r.Use(scope(model.ScopeEntityWrite))`.

:::caution Important
You **must** register new routes in `routes.go`, or they are not accessible.
:::

### Step 3: Add the Handler (Module)

Create or update a router file in `src/ts/network/routers/`:

```typescript
// src/ts/network/routers/myFeature.ts
import { Router } from "./baseRouter";
import { ModuleLogger } from "../../utils/logger";
import { deepSerializeEntity } from "../../utils/serialization";

export const router = new Router("myFeatureRouter");

router.addRoute({
  actionType: "my-action",  // Must match Type in the relay APIRouteConfig
  handler: async (data, context) => {
    const socketManager = context?.socketManager;
    ModuleLogger.info(`Received my-action request:`, data);

    try {
      // Your Foundry API logic here
      const entity = await fromUuid(data.targetUuid);
      
      if (!entity) {
        socketManager?.send({
          type: "my-action-result",
          requestId: data.requestId,
          error: "Entity not found",
        });
        return;
      }

      // Do something with the entity
      const result = await entity.someMethod(data.amount);

      // Send success response
      socketManager?.send({
        type: "my-action-result",
        requestId: data.requestId,
        data: deepSerializeEntity(result),
      });
    } catch (error) {
      ModuleLogger.error(`Error in my-action:`, error);
      socketManager?.send({
        type: "my-action-result",
        requestId: data.requestId,
        error: (error as Error).message,
      });
    }
  },
});
```

### Understanding `addRoute`

The router system of the module is simpler:

```typescript
interface RouteI {
  // Message type to listen for (from relay)
  actionType: string;
  
  // Handler function
  handler: (data: any, context: HandlerContext | undefined) => void;
}

interface HandlerContext {
  socketManager: WebSocketManager;
}
```

**Important patterns:**
- Always include `requestId` in responses for request correlation
- Response type should be `{actionType}-result`
- Use `deepSerializeEntity()` for entity data to handle circular references
- Log errors with `ModuleLogger.error()`

### Step 4: Register the Router in the Module

Add your router to `src/ts/network/routers/all.ts`:

```typescript
import { router as MyFeatureRouter } from "./myFeature";

export const routers: Router[] = [
    // ... existing routers
    MyFeatureRouter,
];
```

:::caution Important
You **must** add new module routers to the `routers` array in `all.ts`, or they do not receive WebSocket messages.
:::

### Step 5: Write Tests

Add integration tests for your new endpoint:

```typescript
// tests/integration/myFeature-endpoints.test.ts
import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig } from '../helpers/apiRequest';
import { testVariables, setVariable } from '../helpers/testVariables';
import { captureExample, saveExamples } from '../helpers/captureExample';
import { forEachVersion } from '../helpers/multiVersion';
import { getEntityUuid } from '../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];

describe('My Feature', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../docs/examples/myFeature-examples.json');
    saveExamples(capturedExamples, outputPath);
  });

  forEachVersion((version, getClientId) => {
    describe(`/my-feature (v${version})`, () => {
      test('POST /my-feature/do-something', async () => {
        setVariable('clientId', getClientId());
        
        const targetUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(targetUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/my-feature/do-something',
            host: ['{{baseUrl}}'],
            path: ['my-feature', 'do-something'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              targetUuid: targetUuid,
              amount: 10
            })
          }
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/my-feature/do-something'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
      });
    });
  });
});
```

Add your test to the test sequencer in `tests/helpers/testSequencer.ts` at an appropriate position (before cleanup tests).


:::caution Important
You **must** add new test files to `TEST_ORDER` in `testSequencer.ts`, or they do not run as part of the test suite.
:::

## Game System Integration

The module supports system-specific functionality in two ways:

### 1. System Configuration (`src/ts/systems/`)

The systems architecture holds configuration values (like attribute paths) that differ between game systems. Currently, this is minimal:

```typescript
// src/ts/systems/IRestApiSystem.ts
export interface IRestApiSystem {
    ACTOR_CURRENCY_ATTRIBUTE: string;
}
```

:::note Work in Progress
The system configuration architecture exists but is largely unused. The router files handle most system-specific functionality directly. This area needs further development.
:::

### 2. System-Specific Routers (Recommended Approach)

The primary way to add system-specific functionality is through dedicated router files:

**Relay:** `go-relay/internal/handler/dnd5e.go` - HTTP endpoints for D&D 5e
**Module:** `src/ts/network/routers/dnd5e.ts` - WebSocket handlers for D&D 5e

System-specific routers typically:
1. Check `game.system.id` before registering routes
2. Use `Hooks.once('init', ...)` to defer registration until Foundry loads the system
3. Access system-specific data structures directly

```typescript
// Example from dnd5e.ts in the module
Hooks.once('init', () => {
    const isDnd5e = game.system.id === "dnd5e";
    if (isDnd5e) {
        router.addRoute({
            actionType: "get-actor-details",
            handler: async (data, context) => {
                // D&D 5e specific logic
            }
        });
    }
});
```

To add support for a new game system, create new router files that follow the D&D 5e pattern. Do not modify the systems configuration.

## Utility Functions

### Serialization (`utils/serialization.ts` - Module)

```typescript
import { deepSerializeEntity } from "../../utils/serialization";

// Safely serialize Foundry entities with circular reference handling
const serialized = deepSerializeEntity(actor);
```

### Search Utilities (`utils/search.ts` - Module)

```typescript
import { parseFilterString, matchesAllFilters } from "../../utils/search";

// Parse a filter string like "documentType:Actor,folder:zmAZJmay9AxvRNqh"
const filters = parseFilterString("documentType:Actor,folder:zmAZJmay9AxvRNqh");

// Check if a search result matches all filters
const matches = matchesAllFilters(searchResult, filters);
```

### Logging

Both projects have their own logging implementations:

**Module** (`src/ts/utils/logger.ts`):
```typescript
import { ModuleLogger } from "../../utils/logger";

ModuleLogger.info("Processing request:", data);
ModuleLogger.warn("Potential issue detected");
ModuleLogger.error("Error occurred:", error);
```

**Relay** (Go - zerolog):
```go
import "github.com/rs/zerolog/log"

log.Info().Str("key", "value").Msg("Processing request")
log.Warn().Msg("Potential issue detected")
log.Error().Err(err).Msg("Error occurred")
```

Use the appropriate logger for each project. Never use `console.log` (module) or `fmt.Println` (relay) directly.

## Pull Request Guidelines

### Before Submitting

1. **Fork the repository** and create a feature branch
2. **Write tests** for new functionality (see [Testing Documentation](./testing.md))
3. **Run the full test suite** - see [Testing Documentation](./testing.md) for setup and execution
4. **Update documentation** for API changes (auto-generated via `pnpm docs:full`)
5. **Follow code style** (consistent with existing code)

:::tip Documentation Changes
Test runs regenerate the documentation examples. This modifies files for endpoints that you did not change.

**Discard the changes to documentation files for endpoints outside your work** before you commit.
:::

### PR Checklist

- [ ] Tests pass locally
- [ ] New endpoints have corresponding tests
- [ ] Test file added to `TEST_ORDER` in `testSequencer.ts`
- [ ] Doc comments on all new endpoints, with `@tag` and `@returns`
- [ ] Route registered in `routes.go` (relay) and router added to `all.ts` (module)
- [ ] No `fmt.Println` statements in Go (use zerolog)
- [ ] No `console.log` statements in TypeScript (use ModuleLogger)
- [ ] Both relay and module changes coordinated
- [ ] Unrelated documentation changes discarded

### Commit Message Format

This part is a guideline, not necessarily strict rules.

```
type(scope): description

[optional body]

[optional footer]
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`

Examples:
```
feat(entity): add bulk update endpoint
fix(session): handle disconnect during handshake
docs(api): update authentication examples
```

## Code Style Guidelines

### TypeScript

- Use explicit types (avoid `any` where possible)
- Use `async/await` over raw promises
- Document public functions with JSDoc
- Handle errors appropriately

### Relay Routes

- Declare each module-forwarding endpoint as a function that returns `helpers.APIRouteConfig`, then register it with `h(mgr, pending, yourConfig)` in `routes.go`. `h()` wraps `helpers.CreateAPIRoute`.
- Give every `ParamDef` a `Description`. The documentation generator reads it.
- Write the doc comment above the config function with `@tag` and `@returns`. `@scope` names the scope the route needs.
- Register the route inside the group that carries the scope the endpoint needs.
- Validate all user input. Use `ValidateParams` for checks that the `ParamDef` types cannot express.
- Return errors with `helpers.WriteError` so the format stays consistent.

### Module Handlers

- Always include `requestId` in responses
- Use `ModuleLogger` for logging
- Serialize entities with `deepSerializeEntity`
- Handle both success and error cases

## Releases

The release tag sets the version. The repository holds no version number: `package.json` and `frontend/package.json` hold `0.0.0-dev`, and a local build reports `dev`.

1. Add the release notes to `CHANGELOG.md`.
2. Make a tag on the release commit, for example `git tag 4.0.0`.
3. Push the tag: `git push origin 4.0.0`.

A release tag has the form `X.Y.Z` with digits only, and no `v`. Only such a tag starts the workflow `.github/workflows/fly-deploy.yml`. A pre-release tag, for example `4.0.0-rc.1` or `4.0.0-beta`, starts no deploy and makes no release. To put a commit on the staging app, start the workflow `Deploy to Staging` by hand.

The workflow first runs the CI checks (`.github/workflows/ci.yml`) on the tagged commit. If a check fails, nothing deploys. Then it does these steps:

- It runs `go run ./cmd/docgen` with `API_VERSION` set to the tag. This sets `info.version` in `openapi.json` and `asyncapi.json`.
- It builds the Docker image with `--build-arg VERSION=<tag>`. The Go build stage sets `main.version` from this value.
- It stops if one of the generated spec files does not hold the tag as its version.
- It deploys to Fly.io with the same build argument, and it makes the GitHub release.
- It adds `openapi.json`, `asyncapi.json` and `api-docs.json` to the GitHub release as files.

The spec files in the git tree always hold the version `dev`, also at a release tag. To get the spec of a release with its version, download the file of the release, for example `https://github.com/ThreeHats/foundryvtt-rest-api-relay/releases/download/4.0.1/openapi.json`, or read `/openapi.json` of a relay that runs the release.

The workflow makes no commit back to `main`.

### Before the 4.0.0 deploy

Stop all Fly machines of the production app before you push the tag `4.0.0`. A 3.4.1 machine and a 4.0 machine must not use the database at the same time: the first 4.0 start changes the stored keys and scopes, and 3.4.1 does not read them correctly. A normal Fly deploy replaces the machines one after the other, thus the two versions can run together for a short time. Stop each machine (`fly machine stop`), make a backup of the database, then push the tag. See [Migrating to 4.0.0](./migration-v4).

### Actions in the workflows

Each third-party action in `.github/workflows/` has a pin to a full commit SHA, with the version in a comment. To update an action, change the SHA and the comment together. Do not use a tag or a branch name.

To build an image with a version on your computer, use `docker build -f go-relay/Dockerfile --build-arg VERSION=4.0.0 .`. The relay writes the version in its start log line.

## Questions and Support

- **Issues**: Use GitHub Issues for bugs and feature requests
- **Discord**: [Join our Discord](https://discord.gg/U634xNGRAC) for community support and discussions

## Useful Resources

- **Foundry VTT API Documentation**: [https://foundryvtt.com/api/](https://foundryvtt.com/api/)
- **Foundry VTT Wiki**: [https://foundryvtt.wiki/](https://foundryvtt.wiki/)

Thank you for contributing to the Foundry REST API project!
