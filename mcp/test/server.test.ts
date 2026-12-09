import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { InMemoryTransport } from "@modelcontextprotocol/sdk/inMemory.js";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { RelayConfig } from "../src/config.js";

// The generated module is a build product. The fixture gives the tests a
// catalog that does not change with the relay API.
vi.mock("../src/generated/index.js", async () => {
  const { readFileSync } = await import("node:fs");
  const { dirname, resolve } = await import("node:path");
  const { fileURLToPath } = await import("node:url");
  const { buildModel } = await import("../scripts/generate-core.js");
  const here = dirname(fileURLToPath(import.meta.url));
  const doc = JSON.parse(readFileSync(resolve(here, "fixtures", "mini-openapi.json"), "utf8"));
  const model = buildModel(doc);
  return {
    OPERATIONS: Object.fromEntries(model.operations.map((op) => [op.operationId, op])),
    TOOL_NAME_BY_OPERATION: model.toolNameByOperation,
    SAFE_TOOLS: model.safeTools,
    DESTRUCTIVE_TOOLS: model.destructiveTools,
  };
});

const { createServer, redactSecrets, resolveTools } = await import("../src/server.js");

const baseCfg: RelayConfig = {
  relayUrl: "http://relay.test:3010",
  apiKey: "KEY123",
  clientId: "world-1",
  allowDestructive: false,
  requestTimeoutMs: 60000,
};

interface ToolResult {
  isError?: boolean;
  content: { type: string; text: string }[];
}

async function connect(cfg: RelayConfig): Promise<Client> {
  const [clientSide, serverSide] = InMemoryTransport.createLinkedPair();
  await createServer(cfg).connect(serverSide);
  const client = new Client({ name: "test", version: "0.0.0" });
  await client.connect(clientSide);
  return client;
}

async function call(client: Client, name: string, args: Record<string, unknown>): Promise<ToolResult> {
  return (await client.callTool({ name, arguments: args })) as unknown as ToolResult;
}

function stubFetch() {
  const fetchMock = vi.fn(
    async () =>
      new Response(JSON.stringify({ result: "ok" }), { status: 200, headers: { "content-type": "application/json" } }),
  );
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

function enumOf(tools: { name: string; inputSchema: { properties: Record<string, unknown> } }[], name: string) {
  const tool = tools.find((t) => t.name === name);
  return (tool?.inputSchema.properties.operation as { enum?: string[] } | undefined)?.enum ?? [];
}

describe("createServer dispatch", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("refuses a gated operation without a call to the relay when the opt-in is off", async () => {
    const fetchMock = stubFetch();
    const client = await connect(baseCfg);

    // A client can send an operation that is not in the tool enum, thus the
    // dispatch check is the control and the tool list is only a hint.
    for (const [tool, operation, params] of [
      ["foundry_utility", "post_execute_js", { script: "return 1" }],
      ["foundry_utility", "post_batch", { requests: [] }],
      ["foundry_entity", "delete_delete", { uuid: "Actor.1" }],
      ["foundry_session", "post_session_handshake", { worldName: "World" }],
      ["foundry_entity", "post_actors_actorId_hp", { actorId: "Actor.1", delta: -5 }],
      ["foundry_chat", "post_chat", { content: "hello" }],
      ["foundry_session", "get_auth_key_request_code_status", { code: "abc" }],
    ] as const) {
      const result = await call(client, tool, { operation, params });
      expect(result.isError, operation).toBe(true);
      expect(result.content[0].text, operation).toMatch(/can change state and is disabled/);
    }
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("runs a gated operation when the opt-in is on", async () => {
    const fetchMock = stubFetch();
    const client = await connect({ ...baseCfg, allowDestructive: true });

    const result = await call(client, "foundry_entity", { operation: "delete_delete", params: { uuid: "Actor.1" } });

    expect(result.isError).toBe(false);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[0][1]).toMatchObject({ method: "DELETE" });
  });

  it("runs an open operation when the opt-in is off", async () => {
    const fetchMock = stubFetch();
    const client = await connect(baseCfg);

    const result = await call(client, "foundry_entity", { operation: "get_entity", params: { uuid: "Actor.1" } });

    expect(result.isError).toBe(false);
    expect(result.content[0].text).toContain("HTTP 200");
    expect(fetchMock.mock.calls[0][0]).toBe("http://relay.test:3010/get?uuid=Actor.1&clientId=world-1");
  });

  it("refuses an operation of a different tool, an unknown operation and a missing operation", async () => {
    const fetchMock = stubFetch();
    const client = await connect({ ...baseCfg, allowDestructive: true });

    const wrongTool = await call(client, "foundry_chat", { operation: "get_entity", params: { uuid: "A" } });
    expect(wrongTool.isError).toBe(true);
    expect(wrongTool.content[0].text).toMatch(/not part of tool/);

    for (const operation of ["nope", "get_chat_subscribe", "get_audit_log"]) {
      const unknown = await call(client, "foundry_entity", { operation });
      expect(unknown.isError, operation).toBe(true);
      expect(unknown.content[0].text, operation).toMatch(/Unknown operation/);
    }

    // These names exist on each object. The tool name check must stop them.
    for (const operation of ["constructor", "__proto__", "toString"]) {
      const inherited = await call(client, "foundry_entity", { operation });
      expect(inherited.isError, operation).toBe(true);
    }

    const missing = await call(client, "foundry_entity", { params: { uuid: "A" } });
    expect(missing.isError).toBe(true);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("keeps the configured key out of the text of a fetch error", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockRejectedValue(new TypeError('Headers.append: "KEY123" is an invalid header value.')),
    );
    const client = await connect(baseCfg);

    const result = await call(client, "foundry_entity", { operation: "get_entity", params: { uuid: "A" } });

    expect(result.isError).toBe(true);
    expect(result.content[0].text).toMatch(/Request to relay failed/);
    expect(result.content[0].text).not.toContain("KEY123");
  });
});

describe("secrets in the text of a tool error", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("keeps the user name and the password of RELAY_URL out of the text", async () => {
    // No stub: Node refuses a request to a URL that has credentials, and its
    // error text holds the full URL.
    const client = await connect({ ...baseCfg, relayUrl: "http://relayuser:s3cr%40t-pw@127.0.0.1:9" });

    const result = await call(client, "foundry_entity", { operation: "get_entity", params: { uuid: "A" } });

    expect(result.isError).toBe(true);
    const text = result.content[0].text;
    expect(text).toMatch(/Request to relay failed/);
    expect(text).toContain("[credentials]@127.0.0.1:9/get");
    expect(text).not.toContain("relayuser");
    expect(text).not.toContain("s3cr");
  });

  it("replaces each form of the password", async () => {
    const cfg = { ...baseCfg, relayUrl: "https://u:p%40ss%20word@relay.example" };
    for (const message of [
      "bad URL https://u:p%40ss%20word@relay.example/get",
      "password p%40ss%20word refused",
      "password p@ss word refused",
    ]) {
      const safe = redactSecrets(message, cfg);
      expect(safe, message).not.toContain("p%40ss");
      expect(safe, message).not.toContain("p@ss");
    }
    expect(redactSecrets("no secret here KEY123", cfg)).toBe("no secret here [api key]");
    expect(redactSecrets("plain text", { ...baseCfg, apiKey: undefined })).toBe("plain text");
  });
});

describe("resolveTools", () => {
  it("lists only the open operations when the opt-in is off", async () => {
    const tools = resolveTools(baseCfg);
    expect(tools.map((t) => t.name)).not.toContain("foundry_utility");
    expect(tools.map((t) => t.name)).not.toContain("foundry_chat");
    expect(enumOf(tools, "foundry_entity")).toEqual(["get_entity", "post_filter"]);

    const client = await connect(baseCfg);
    const listed = (await client.listTools()).tools;
    expect(listed.map((t) => t.name)).toEqual(tools.map((t) => t.name));
  });

  it("lists the full enums, one tool for each tag, when the opt-in is on", () => {
    const tools = resolveTools({ ...baseCfg, allowDestructive: true });
    const names = tools.map((t) => t.name);
    expect(new Set(names).size).toBe(names.length);
    expect(enumOf(tools, "foundry_entity")).toEqual(["get_entity", "post_actors_actorId_hp", "delete_delete", "post_filter"]);
    expect(enumOf(tools, "foundry_utility")).toEqual(["post_execute_js", "post_batch"]);
    expect(enumOf(tools, "foundry_chat")).toEqual(["post_chat"]);
  });
});
