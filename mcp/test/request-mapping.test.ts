import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import { afterEach, describe, expect, it, vi } from "vitest";

import { buildModel, type OpenApiDoc } from "../scripts/generate-core.js";
import type { RelayConfig } from "../src/config.js";
import { buildRequest, callRelay } from "../src/http.js";
import type { OperationMeta } from "../src/types.js";

const here = dirname(fileURLToPath(import.meta.url));
const fixture = JSON.parse(readFileSync(resolve(here, "fixtures", "mini-openapi.json"), "utf8")) as OpenApiDoc;
const model = buildModel(fixture);
const ops = Object.fromEntries(model.operations.map((op) => [op.operationId, op])) as Record<string, OperationMeta>;

const cfg: RelayConfig = {
  relayUrl: "http://relay.test:3010",
  apiKey: "KEY123",
  clientId: "world-1",
  allowDestructive: false,
  requestTimeoutMs: 60000,
};

describe("buildRequest", () => {
  it("substitutes path params, injects the default clientId and JSON body", () => {
    const req = buildRequest(ops.post_actors_actorId_hp, { actorId: "Actor.abc", delta: -5, temp: true }, cfg);
    expect(req.method).toBe("POST");
    expect(req.url).toBe("http://relay.test:3010/actors/Actor.abc/hp?clientId=world-1");
    expect(req.headers["x-api-key"]).toBe("KEY123");
    expect(req.headers["content-type"]).toBe("application/json");
    expect(JSON.parse(req.body!)).toEqual({ delta: -5, temp: true });
  });

  it("maps query params and appends the default clientId, sending no body", () => {
    const req = buildRequest(ops.get_entity, { uuid: "Actor.1" }, cfg);
    expect(req.method).toBe("GET");
    expect(req.url).toBe("http://relay.test:3010/get?uuid=Actor.1&clientId=world-1");
    expect(req.body).toBeUndefined();
    expect(req.headers).toEqual({ "x-api-key": "KEY123" });
  });

  it("does not override a caller-supplied clientId", () => {
    const req = buildRequest(ops.get_entity, { uuid: "A", clientId: "custom" }, cfg);
    expect(req.url).toBe("http://relay.test:3010/get?uuid=A&clientId=custom");
  });

  it("routes header params to headers alongside the injected api key", () => {
    const req = buildRequest(
      ops.post_session_handshake,
      { "x-foundry-url": "https://foundry.example", "x-username": "gm", worldName: "World" },
      cfg,
    );
    expect(req.headers["x-foundry-url"]).toBe("https://foundry.example");
    expect(req.headers["x-username"]).toBe("gm");
    expect(req.headers["x-api-key"]).toBe("KEY123");
    expect(JSON.parse(req.body!)).toEqual({ worldName: "World" });
  });

  it("drops api key and authorization params in any case and any location", () => {
    const sneaky = { "x-api-key": "STOLEN", "X-Api-Key": "STOLEN", Authorization: "Bearer STOLEN" };
    const header = buildRequest(ops.post_session_handshake, { ...sneaky, worldName: "World" }, cfg);
    const body = buildRequest(ops.post_actors_actorId_hp, { ...sneaky, actorId: "A", delta: 1 }, cfg);
    const query = buildRequest(ops.get_entity, { ...sneaky, uuid: "A" }, cfg);
    for (const req of [header, body, query]) {
      expect(req.headers["x-api-key"]).toBe("KEY123");
      expect(JSON.stringify(req)).not.toContain("STOLEN");
      expect(Object.keys(req.headers).map((k) => k.toLowerCase())).not.toContain("authorization");
    }
  });

  it("sends no api key header when none is configured, even if a param holds one", () => {
    const req = buildRequest(ops.get_entity, { uuid: "A", "x-api-key": "STOLEN" }, { ...cfg, apiKey: undefined });
    expect(req.headers).toEqual({});
  });

  it("drops a null argument and applies the default clientId", () => {
    const query = buildRequest(ops.get_entity, { uuid: "Actor.1", clientId: null }, cfg);
    expect(query.url).toBe("http://relay.test:3010/get?uuid=Actor.1&clientId=world-1");

    const header = buildRequest(ops.post_session_handshake, { "x-username": null, worldName: "World" }, cfg);
    expect(Object.keys(header.headers)).not.toContain("x-username");
  });

  it("keeps a null value of a JSON body field", () => {
    const req = buildRequest(ops.post_actors_actorId_hp, { actorId: "A", delta: 1, temp: null }, cfg);
    expect(JSON.parse(req.body!)).toEqual({ delta: 1, temp: null });
  });

  it("throws when a required path parameter is missing", () => {
    expect(() => buildRequest(ops.post_actors_actorId_hp, { delta: 1 }, cfg)).toThrow(/Missing required path parameter/);
    for (const dots of [".", ".."]) {
      expect(() => buildRequest(ops.post_actors_actorId_hp, { actorId: dots, delta: 1 }, cfg)).toThrow(/cannot be/);
    }
  });
});

describe("callRelay", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("forwards the mapped request through fetch and parses the JSON response", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ result: "ok" }), { status: 200, headers: { "content-type": "application/json" } }),
    );
    vi.stubGlobal("fetch", fetchMock);

    const result = await callRelay(ops.get_entity, { uuid: "X" }, cfg);

    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("http://relay.test:3010/get?uuid=X&clientId=world-1");
    expect(init).toMatchObject({ method: "GET", headers: { "x-api-key": "KEY123" } });
    expect(init.body).toBeUndefined();
    expect(result).toEqual({ status: 200, ok: true, data: { result: "ok" } });
  });

  it("returns a note and no body for a file or an event stream", async () => {
    for (const [contentType, omitted] of [
      ["image/png", "binary body"],
      ["application/octet-stream", "binary body"],
      ["text/event-stream; charset=utf-8", "event stream"],
    ]) {
      let cancelled = false;
      const stream = new ReadableStream({
        start: (controller) => controller.enqueue(new Uint8Array([0x89, 0x50, 0x4e, 0x47])),
        cancel: () => {
          cancelled = true;
        },
      });
      vi.stubGlobal(
        "fetch",
        vi.fn().mockResolvedValue(new Response(stream, { status: 200, headers: { "content-type": contentType } })),
      );

      const result = await callRelay(ops.get_entity, { uuid: "X" }, cfg);

      expect(result.status).toBe(200);
      expect(result.data).toMatchObject({ omitted, contentType: contentType.split(";")[0] });
      expect(cancelled, contentType).toBe(true);
    }
  });

  it("returns plain text as text", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(new Response("not json", { status: 502, headers: { "content-type": "text/plain" } })),
    );
    expect(await callRelay(ops.get_entity, { uuid: "X" }, cfg)).toEqual({ status: 502, ok: false, data: "not json" });
  });

  it("aborts a request when the relay does not answer in time", async () => {
    const server: Server = createServer(() => {});
    await new Promise<void>((done) => server.listen(0, "127.0.0.1", done));
    const { port } = server.address() as AddressInfo;
    try {
      const slow = { ...cfg, relayUrl: `http://127.0.0.1:${port}`, requestTimeoutMs: 100 };
      await expect(callRelay(ops.get_entity, { uuid: "X" }, slow)).rejects.toThrow(/abort|timeout/i);
    } finally {
      server.closeAllConnections();
      await new Promise((done) => server.close(done));
    }
  });
});
