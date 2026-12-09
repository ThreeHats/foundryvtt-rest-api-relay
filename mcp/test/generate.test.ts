import { existsSync, readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

import {
  buildModel,
  GATED_GET_OPERATIONS,
  isDestructive,
  READ_ONLY_OPERATIONS,
  renderModule,
  toolNameForTag,
  type OpenApiDoc,
} from "../scripts/generate-core.js";
import { loadConfig } from "../src/config.js";

const here = dirname(fileURLToPath(import.meta.url));

function loadJson(path: string): OpenApiDoc {
  return JSON.parse(readFileSync(path, "utf8")) as OpenApiDoc;
}

const fixture = loadJson(resolve(here, "fixtures", "mini-openapi.json"));

function enumOf(tools: { name: string; inputSchema: { properties: Record<string, unknown> } }[], name: string) {
  const tool = tools.find((t) => t.name === name);
  const op = tool?.inputSchema.properties.operation as { enum?: string[] } | undefined;
  return op?.enum ?? [];
}

describe("buildModel (mini fixture)", () => {
  const model = buildModel(fixture);
  const safeNames = model.safeTools.map((t) => t.name);

  it("groups operations into one tool per tag, keeping the count small", () => {
    expect(model.safeTools.length).toBeLessThan(40);
    expect(safeNames).toEqual(["foundry_entity", "foundry_session"]);
    expect(model.destructiveTools.map((t) => t.name)).toEqual(
      expect.arrayContaining(["foundry_entity", "foundry_chat", "foundry_session", "foundry_misc"]),
    );
  });

  it("names the untagged operation's tool foundry_misc", () => {
    expect(toolNameForTag("Misc")).toBe("foundry_misc");
    const misc = model.operations.find((op) => op.operationId === "post_play_sound");
    expect(misc?.tag).toBe("Misc");
    expect(model.toolNameByOperation.post_play_sound).toBe("foundry_misc");
  });

  it("leaves each gated operation out of the default tools", () => {
    for (const tool of model.safeTools) {
      const ops = enumOf(model.safeTools, tool.name);
      expect(ops).not.toContain("delete_delete");
      expect(ops).not.toContain("post_execute_js");
      expect(ops).not.toContain("post_batch");
      expect(ops).not.toContain("post_actors_actorId_hp");
    }
    // A tag that has only gated operations gets no default tool.
    expect(safeNames).not.toContain("foundry_utility");
    expect(safeNames).not.toContain("foundry_chat");
    expect(safeNames).not.toContain("foundry_misc");
    expect(enumOf(model.safeTools, "foundry_entity")).toEqual(["get_entity", "post_filter"]);
    expect(enumOf(model.safeTools, "foundry_session")).toEqual(["get_session"]);
  });

  it("gates each operation that is not a GET, unless the allow list names it", () => {
    const flag = (id: string) => model.operations.find((op) => op.operationId === id)?.destructive;
    expect(flag("delete_delete")).toBe(true);
    expect(flag("post_execute_js")).toBe(true);
    expect(flag("post_batch")).toBe(true);
    expect(flag("post_actors_actorId_hp")).toBe(true);
    expect(flag("post_chat")).toBe(true);
    expect(flag("post_play_sound")).toBe(true);
    expect(flag("post_session_handshake")).toBe(true);
    expect(flag("get_entity")).toBe(false);
    expect(flag("get_session")).toBe(false);
    expect(flag("post_filter")).toBe(false);
  });

  it("gates an operation by its method, not by its name", () => {
    for (const method of ["POST", "PUT", "PATCH", "DELETE", "post"]) {
      expect(isDestructive(method, "a_new_operation"), method).toBe(true);
    }
    expect(isDestructive("GET", "a_new_operation")).toBe(false);
    expect(isDestructive("GET", "get_delete_remove_execute")).toBe(false);
  });

  it("gates a GET that changes state", () => {
    expect(isDestructive("GET", "get_auth_key_request_code_status")).toBe(true);
    const status = model.operations.find((op) => op.operationId === "get_auth_key_request_code_status");
    expect(status?.destructive).toBe(true);
    expect(enumOf(model.safeTools, "foundry_session")).not.toContain("get_auth_key_request_code_status");
    expect(enumOf(model.destructiveTools, "foundry_session")).toContain("get_auth_key_request_code_status");
  });

  it("offers the gated operations only through the full tool set", () => {
    expect(enumOf(model.destructiveTools, "foundry_entity")).toEqual([
      "get_entity",
      "post_actors_actorId_hp",
      "delete_delete",
      "post_filter",
    ]);
    expect(enumOf(model.destructiveTools, "foundry_utility")).toEqual(["post_execute_js", "post_batch"]);
    expect(enumOf(model.destructiveTools, "foundry_chat")).toEqual(["post_chat"]);
  });

  it("captures parameter locations including body and header params", () => {
    const hp = model.operations.find((op) => op.operationId === "post_actors_actorId_hp")!;
    expect(hp.params.find((p) => p.name === "actorId")?.in).toBe("path");
    expect(hp.params.find((p) => p.name === "delta")).toMatchObject({ in: "body", required: true, type: "number" });
    const handshake = model.operations.find((op) => op.operationId === "post_session_handshake")!;
    expect(handshake.params.find((p) => p.name === "x-foundry-url")?.in).toBe("header");
  });

  it("leaves out an event stream and an operation that needs the Authorization header", () => {
    const ids = model.operations.map((op) => op.operationId);
    expect(ids).not.toContain("get_chat_subscribe");
    expect(ids).not.toContain("get_audit_log");
    expect(model.toolNameByOperation.get_chat_subscribe).toBeUndefined();
    expect(enumOf(model.destructiveTools, "foundry_chat")).toEqual(["post_chat"]);
  });

  it("does not list the key header as a parameter", () => {
    const session = model.operations.find((op) => op.operationId === "get_session")!;
    expect(session.params.map((p) => p.name.toLowerCase())).not.toContain("x-api-key");
    const tool = model.safeTools.find((t) => t.name === "foundry_session")!;
    expect(tool.description).not.toMatch(/x-api-key/i);
  });

  it("renders a deterministic, self-identifying generated module", () => {
    const source = renderModule(model);
    expect(source).toContain("AUTO-GENERATED FILE — DO NOT EDIT BY HAND");
    expect(source).toContain("pnpm run generate");
    expect(source).toContain("export const SAFE_TOOLS: McpTool[]");
    expect(source).toContain("export const DESTRUCTIVE_TOOLS: McpTool[]");
    expect(renderModule(model)).toBe(source);
  });
});

describe("buildModel (real relay spec)", () => {
  const specPath = resolve(here, "..", "..", "public", "openapi.json");
  const runIf = existsSync(specPath) ? it : it.skip;

  // The non-GET operations that the default tools can run. A new entry in
  // READ_ONLY_OPERATIONS must also go here, thus two edits open an operation.
  const OPEN_NON_GET = ["post_filter"];

  runIf("keeps the real relay under 40 tools", () => {
    const model = buildModel(loadJson(specPath));
    expect(model.safeTools.length).toBeLessThan(40);
    expect(model.safeTools.map((t) => t.name)).toEqual(expect.arrayContaining(["foundry_entity", "foundry_dnd5e", "foundry_chat"]));
    expect(model.operations.filter((op) => op.destructive).length).toBeGreaterThan(0);
  });

  runIf("opens no operation that is not a GET, unless the allow list names it with a reason", () => {
    const model = buildModel(loadJson(specPath));
    const safeOps = new Set(model.safeTools.flatMap((tool) => enumOf(model.safeTools, tool.name)));
    const openNonGet: string[] = [];
    for (const op of model.operations) {
      // The default tool list and the dispatch flag must agree.
      expect(safeOps.has(op.operationId), op.operationId).toBe(!op.destructive);
      if (op.method !== "GET" && !op.destructive) openNonGet.push(op.operationId);
    }
    expect(openNonGet.sort()).toEqual([...OPEN_NON_GET].sort());
    expect([...READ_ONLY_OPERATIONS.keys()].sort()).toEqual([...OPEN_NON_GET].sort());
    for (const [id, reason] of READ_ONLY_OPERATIONS) {
      expect(reason.trim().length, id).toBeGreaterThan(20);
    }
  });

  runIf("has each operation of the two lists in the spec, with the method that the list expects", () => {
    const model = buildModel(loadJson(specPath));
    const methodOf = new Map(model.operations.map((op) => [op.operationId, op.method]));
    for (const id of READ_ONLY_OPERATIONS.keys()) {
      expect(methodOf.has(id), id).toBe(true);
      expect(methodOf.get(id), id).not.toBe("GET");
    }
    for (const [id, reason] of GATED_GET_OPERATIONS) {
      expect(methodOf.get(id), id).toBe("GET");
      expect(reason.trim().length, id).toBeGreaterThan(20);
    }
  });

  runIf("gates the operations that change a key, a webhook, a user, a session or the world", () => {
    const model = buildModel(loadJson(specPath));
    const safeOps = model.safeTools.flatMap((tool) => enumOf(model.safeTools, tool.name));
    const allOps = model.destructiveTools.flatMap((tool) => enumOf(model.destructiveTools, tool.name));
    for (const id of [
      "patch_patch",
      "post_create",
      "put_update",
      "delete_delete",
      "post_execute_js",
      "post_macro_uuid_execute",
      "post_batch",
      "post_upload",
      "post_webhooks",
      "patch_webhooks_webhookId",
      "post_user",
      "put_user",
      "delete_key",
      "post_auth_key_request",
      "post_auth_key_request_exchange",
      "get_auth_key_request_code_status",
      "post_start_session",
      "post_session_handshake",
      "post_roll",
      "post_chat",
      "post_play_sound",
      "post_pause",
      "post_time_advance",
      "post_players_show_image",
      "post_compendium_index_rebuild",
      "post_select",
    ]) {
      expect(safeOps, id).not.toContain(id);
      expect(allOps, id).toContain(id);
    }
  });
});

describe("loadConfig", () => {
  it("uses the default relay URL when RELAY_URL is empty", () => {
    expect(loadConfig({ RELAY_URL: "" }).relayUrl).toBe("http://localhost:3010");
    expect(loadConfig({ RELAY_URL: "http://relay.test/" }).relayUrl).toBe("http://relay.test");
  });

  it("refuses an API key that has a control character, and keeps the key out of the error", () => {
    for (const key of ["abc\ndef", "abc\r", "\u0000abc", "abc\tdef", "abc\u007f"]) {
      let message = "";
      try {
        loadConfig({ RELAY_API_KEY: key });
      } catch (error) {
        message = (error as Error).message;
      }
      expect(message, JSON.stringify(key)).toMatch(/RELAY_API_KEY contains a control character/);
      expect(message).not.toContain("abc");
    }
    expect(loadConfig({ RELAY_API_KEY: "a1b2 c3" }).apiKey).toBe("a1b2 c3");
    expect(loadConfig({}).apiKey).toBeUndefined();
  });

  it("reads MCP_REQUEST_TIMEOUT_MS and falls back to 60000", () => {
    expect(loadConfig({}).requestTimeoutMs).toBe(60000);
    expect(loadConfig({ MCP_REQUEST_TIMEOUT_MS: "1500" }).requestTimeoutMs).toBe(1500);
    expect(loadConfig({ MCP_REQUEST_TIMEOUT_MS: "nope" }).requestTimeoutMs).toBe(60000);
    expect(loadConfig({ MCP_REQUEST_TIMEOUT_MS: "0" }).requestTimeoutMs).toBe(60000);
  });
});
