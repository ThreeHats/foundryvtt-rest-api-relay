# foundryvtt-relay-mcp

A [Model Context Protocol](https://modelcontextprotocol.io) server that exposes the **FoundryVTT REST API Relay** to MCP clients (Claude Code, Claude Desktop, etc.) over stdio.

The generator builds the tools **from the machine-readable OpenAPI document of the relay** (`public/openapi.json`), so the tools never drift from the API. Each build runs the generator again, and it derives every tool, parameter, and description again.

## What it does

- It reads the OpenAPI spec of the relay. The current spec has 139 paths and 166 operations across 29 tags. The server exposes 159 operations in 28 tags (see "Operations that the server leaves out").
- It emits **one tool per OpenAPI tag**, for a total of 28 tools. That stays under the budget of 40 tools. Each tool takes an `operation` discriminator, which is an enum of the `operationId` values of that tag, plus a free-form `params` object. The tool description documents the parameters of every operation, so the model knows what to send.
- At call time it maps the `params` of the chosen operation onto the correct HTTP method, path, query string, headers, and JSON body, as the OpenAPI operation defines them. It substitutes the path parameters, forwards the request to the configured relay, and returns the JSON response of the relay.

### Why one-tool-per-tag

159 operations as 159 tools are more than a model can reason over. The OpenAPI tags (`Auth`, `Canvas`, `Chat`, … `Webhooks`) are the functional grouping of the relay itself. One dispatch tool per tag keeps the count at 28. The tool description keeps the parameters of each operation legible.

## Tools

28 tools. The ops column counts the operations that the tool exposes by default. The gated column counts the operations that the tool adds when you set `MCP_ALLOW_DESTRUCTIVE` (see "Gated operations"):

| Tool | ops | gated | Tool | ops | gated |
| --- | --- | --- | --- | --- | --- |
| `foundry_auth` | 1 | 4 | `foundry_playlist` | 1 | 6 |
| `foundry_canvas` | 2 | 10 | `foundry_roll` | 3 | 2 |
| `foundry_chat` | 2 | 3 | `foundry_scene` | 3 | 4 |
| `foundry_clients` | 1 | 0 | `foundry_search` | 1 | 0 |
| `foundry_compendium` | 3 | 1 | `foundry_session` | 1 | 3 |
| `foundry_dnd5e` | 2 | 19 | `foundry_sheet` | 1 | 0 |
| `foundry_effects` | 2 | 2 | `foundry_structure` | 3 | 2 |
| `foundry_encounter` | 1 | 10 | `foundry_table` | 3 | 5 |
| `foundry_entity` | 2 | 12 | `foundry_targets` | 1 | 2 |
| `foundry_filesystem` | 2 | 1 | `foundry_time` | 1 | 4 |
| `foundry_filter` | 1 | 0 | `foundry_user` | 2 | 3 |
| `foundry_journal` | 2 | 4 | `foundry_utility` | 4 | 5 |
| `foundry_macro` | 1 | 1 | `foundry_webhooks` | 1 | 3 |
| `foundry_ownership` | 1 | 2 | | | |
| `foundry_players` | 1 | 2 | **Total** | **49** | **110** |

When you enable the gated operations, each tag that owns a gated operation adds it to the `operation` enum. The tool count stays 28.

The build generates the tools from the spec, thus these counts change when the relay API changes. `pnpm run generate` prints the current counts.

## Configuration (env vars)

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `RELAY_URL` | recommended | `http://localhost:3010` | Base URL of the relay. Do not put a user name and a password in it: Node refuses each request to such a URL. |
| `RELAY_API_KEY` | yes (for authenticated endpoints) | – | Sent as the `x-api-key` header on every request. The server drops `x-api-key` and `authorization` from the tool arguments, thus a tool call cannot replace the key. The server does not start when the key has a control character, for example a line break. |
| `RELAY_CLIENT_ID` | recommended | – | Default `clientId`. The server adds it when an operation accepts one and the model did not supply it. |
| `MCP_ALLOW_DESTRUCTIVE` | no | unset | Set it to `1` or `true` to expose the gated operations, which are all the operations that can change state (see below). The server also accepts `RELAY_ALLOW_DESTRUCTIVE`. |
| `MCP_REQUEST_TIMEOUT_MS` | no | `60000` | Time in milliseconds before the server stops a request to the relay. |

The server writes its logs to **stderr**. stdout carries the MCP JSON-RPC stream only.

## Operations that the server leaves out

A tool call returns one full answer, as text. Thus the generator leaves out 7 operations that cannot work through this server:

- The 6 event streams (`get_actor_subscribe`, `get_chat_subscribe`, `get_encounters_subscribe`, `get_hooks_subscribe`, `get_rolls_subscribe` and `get_scene_subscribe`). A stream has no end, thus a call can only stop at the timeout. The `Events` tag has only streams, thus it gets no tool.
- `get_audit_log`, which needs the session of the account in the `Authorization` header. The server sends only the API key.

The server does not list `x-api-key` as a parameter of an operation, because it sets the key from `RELAY_API_KEY`.

When the relay answers with a file (for example `get_download` with an image), the server returns the content type and the size, not the bytes. Use an HTTP client to get the file.

A `null` argument for a query or header parameter is the same as no argument.

## Gated operations (opt-in)

By default the server can only read. The generated tools **omit 110 operations**, and the server refuses each of them in a call. The rule:

- An operation whose HTTP method is not `GET` is gated, unless the allow list in `scripts/generate-core.ts` (`READ_ONLY_OPERATIONS`) names it. That gates 109 of the 110 operations that are not a `GET`. Thus a new route of the relay is gated until a person reads it and adds it to the allow list.
- A `GET` that changes state is gated also (`GATED_GET_OPERATIONS`).

The allow list has 1 operation:

| Operation | Why it is open |
| --- | --- |
| `post_filter` | It reads the documents that match the criteria in the body. It writes nothing. |

1 `GET` operation is gated:

| Operation | Why it is gated |
| --- | --- |
| `get_auth_key_request_code_status` | The first read after an approval returns the new API key one time and marks the request as exchanged. |

Some examples of gated operations:

- The operations that create, change or delete world data: `post_create`, `put_update`, `patch_patch`, `delete_delete`, `post_kill`, `put_ownership`, `post_upload`, and the operations on scenes, journals, tables, effects, encounters and the canvas.
- The operations that run code or dispatch other operations: `post_execute_js`, `post_macro_uuid_execute` and `post_batch`.
- The operations that the players see or hear: `post_chat`, `post_roll` and the D&D 5e rolls, `post_play_sound` and the playlist controls, `post_pause`, `post_players_prompt`, `post_players_show_image` and `post_canvas_ping`.
- The operations that change the world time: `post_time_advance`, `post_time_advance_to`, `put_time` and `put_time_date`.
- The operations that change an API key, a webhook or a Foundry user: `delete_key`, `post_auth_key_request`, `post_auth_key_request_exchange`, `post_webhooks`, `patch_webhooks_webhookId`, `delete_webhooks_webhookId`, `post_user`, `put_user` and `delete_user`.
- The headless session operations: `post_start_session`, `post_session_handshake` and `delete_end_session`.
- `post_select`, `put_targets` and `delete_targets`, which change the selection and the targets of the GM, and `post_compendium_index_rebuild`, which writes a world setting.

The open operations are the 48 other `GET` operations and `post_filter`. Some of them return data that you can want to keep private, for example `get_environment_export` and `get_download`. The scopes of the API key control those.

The tools get the gated operations only when you set `MCP_ALLOW_DESTRUCTIVE=1`. The runtime holds a second guard: it refuses a gated `operation` in a call until the opt-in is present.

## Scripts

```bash
pnpm install
pnpm run generate   # derive src/generated/index.ts from ../public/openapi.json
pnpm run build      # generate, then tsc -> dist/
pnpm test           # vitest: generator + request-mapping unit tests
pnpm start          # run the built stdio server (node dist/index.js)
```

`pnpm run generate` reads `../public/openapi.json`, the API document of the relay. `pnpm run build` runs it first, thus each build uses the current spec. Git does not track `src/generated/`.

### Generated vs. handwritten

- **Generated:** `src/generated/index.ts`: the `OPERATIONS` table, the per-tag `SAFE_TOOLS` and `DESTRUCTIVE_TOOLS`, and the `TOOL_NAME_BY_OPERATION` map. The header comment marks the file as auto-generated and tells you to run `pnpm run generate`. Do not edit it by hand.
- **Handwritten:** `scripts/generate-core.ts` (pure generator logic), `scripts/generate.ts` (spec resolution and file IO), and the runtime in `src/`: `index.ts` (bin entry), `server.ts` (MCP bootstrap and dispatch), `http.ts` (param mapping and relay fetch), `config.ts` (env), and `types.ts`.

## Client configuration

Build first with `pnpm install && pnpm run build`, so that `dist/index.js` exists. Then point your client at it. Use an absolute path.

### Claude Code: CLI

```bash
claude mcp add foundry-relay \
  --env RELAY_URL=https://your-relay.example.com \
  --env RELAY_API_KEY=YOUR_API_KEY \
  --env RELAY_CLIENT_ID=your-world-client-id \
  -- node /absolute/path/to/mcp/dist/index.js
```

### Claude Code: `.mcp.json`

```json
{
  "mcpServers": {
    "foundry-relay": {
      "command": "node",
      "args": ["/absolute/path/to/mcp/dist/index.js"],
      "env": {
        "RELAY_URL": "https://your-relay.example.com",
        "RELAY_API_KEY": "YOUR_API_KEY",
        "RELAY_CLIENT_ID": "your-world-client-id"
      }
    }
  }
}
```

### Claude Desktop: `claude_desktop_config.json`

`~/Library/Application Support/Claude/claude_desktop_config.json` (macOS) or `%APPDATA%\Claude\claude_desktop_config.json` (Windows):

```json
{
  "mcpServers": {
    "foundry-relay": {
      "command": "node",
      "args": ["/absolute/path/to/mcp/dist/index.js"],
      "env": {
        "RELAY_URL": "https://your-relay.example.com",
        "RELAY_API_KEY": "YOUR_API_KEY",
        "RELAY_CLIENT_ID": "your-world-client-id"
      }
    }
  }
}
```

To allow the gated operations, add `"MCP_ALLOW_DESTRUCTIVE": "1"` to the `env` block.
