import { Server } from "@modelcontextprotocol/sdk/server/index.js";
import { StdioServerTransport } from "@modelcontextprotocol/sdk/server/stdio.js";
import { CallToolRequestSchema, ListToolsRequestSchema, type Tool } from "@modelcontextprotocol/sdk/types.js";

import { loadConfig, type RelayConfig } from "./config.js";
import { callRelay } from "./http.js";
import { DESTRUCTIVE_TOOLS, OPERATIONS, SAFE_TOOLS, TOOL_NAME_BY_OPERATION } from "./generated/index.js";
import type { McpTool } from "./types.js";

export function resolveTools(cfg: RelayConfig): McpTool[] {
  if (!cfg.allowDestructive) return SAFE_TOOLS;
  const fullByName = new Map(DESTRUCTIVE_TOOLS.map((tool) => [tool.name, tool]));
  const seen = new Set<string>();
  const tools: McpTool[] = [];
  for (const tool of SAFE_TOOLS) {
    tools.push(fullByName.get(tool.name) ?? tool);
    seen.add(tool.name);
  }
  for (const tool of DESTRUCTIVE_TOOLS) {
    if (!seen.has(tool.name)) tools.push(tool);
  }
  return tools;
}

function errorResult(message: string) {
  return { content: [{ type: "text" as const, text: message }], isError: true };
}

export function createServer(cfg: RelayConfig = loadConfig()): Server {
  const tools = resolveTools(cfg);
  const server = new Server({ name: "foundryvtt-relay-mcp", version: "0.1.0" }, { capabilities: { tools: {} } });

  server.setRequestHandler(ListToolsRequestSchema, async () => ({ tools: tools as unknown as Tool[] }));

  server.setRequestHandler(CallToolRequestSchema, async (request) => {
    const { name, arguments: rawArgs } = request.params;
    const args = (rawArgs ?? {}) as { operation?: unknown; params?: unknown };
    const operation = typeof args.operation === "string" ? args.operation : undefined;

    if (!operation) return errorResult(`Tool "${name}" requires a string "operation" argument.`);
    const meta = OPERATIONS[operation];
    if (!meta) return errorResult(`Unknown operation "${operation}".`);
    if (TOOL_NAME_BY_OPERATION[operation] !== name) {
      return errorResult(`Operation "${operation}" is not part of tool "${name}".`);
    }
    if (meta.destructive && !cfg.allowDestructive) {
      return errorResult(`Operation "${operation}" can change state and is disabled. Set MCP_ALLOW_DESTRUCTIVE=1 to enable it.`);
    }

    const params =
      typeof args.params === "object" && args.params !== null ? (args.params as Record<string, unknown>) : {};

    try {
      const result = await callRelay(meta, params, cfg);
      const text = typeof result.data === "string" ? result.data : JSON.stringify(result.data, null, 2);
      return { content: [{ type: "text" as const, text: `HTTP ${result.status}\n${text}` }], isError: !result.ok };
    } catch (error) {
      return errorResult(`Request to relay failed: ${redactSecrets((error as Error).message, cfg)}`);
    }
  });

  return server;
}

// Node puts a value that it refuses into the error text. The key is a header
// value. Node refuses each request to a URL that has a user name and a
// password, and that text holds the full URL. The model gets the error text,
// thus these values must not be in it.
export function redactSecrets(message: string, cfg: RelayConfig): string {
  let safe = message;
  const replace = (secret: string | undefined, label: string) => {
    if (secret) safe = safe.split(secret).join(label);
  };
  // The text of the URL as it is in RELAY_URL, then as the URL parser writes it.
  const raw = /^[a-z][a-z0-9+.-]*:\/\/([^/?#]*)@/i.exec(cfg.relayUrl)?.[1];
  replace(raw, "[credentials]");
  try {
    const url = new URL(cfg.relayUrl);
    if (url.username || url.password) {
      replace(url.password ? `${url.username}:${url.password}` : url.username, "[credentials]");
      replace(url.password, "[password]");
      replace(decodeURIComponent(url.password), "[password]");
    }
  } catch {
    // A URL that does not parse, or a password that does not decode: the
    // replace of the raw text is all that is possible.
  }
  if (raw?.includes(":")) replace(raw.slice(raw.indexOf(":") + 1), "[password]");
  replace(cfg.apiKey, "[api key]");
  return safe;
}

// A relay URL can hold a user name and a password. They must not go to stderr.
function urlForLog(relayUrl: string): string {
  try {
    const url = new URL(relayUrl);
    url.username = "";
    url.password = "";
    return url.toString().replace(/\/+$/, "");
  } catch {
    return "(not a valid URL)";
  }
}

export async function runServer(): Promise<void> {
  const cfg = loadConfig();
  const server = createServer(cfg);
  await server.connect(new StdioServerTransport());
  console.error(
    `[foundryvtt-relay-mcp] connected relay=${urlForLog(cfg.relayUrl)} destructive=${cfg.allowDestructive ? "ON" : "off"} tools=${resolveTools(cfg).length}`,
  );
}
