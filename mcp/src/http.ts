import type { RelayConfig } from "./config.js";
import type { OperationMeta, ParamLocation } from "./types.js";

export interface RelayRequest {
  method: string;
  url: string;
  headers: Record<string, string>;
  body?: string;
}

export interface RelayResponse {
  status: number;
  ok: boolean;
  data: unknown;
}

export const AUTH_PARAMS = new Set(["x-api-key", "authorization"]);

function appendQuery(query: URLSearchParams, key: string, value: unknown): void {
  if (Array.isArray(value)) {
    for (const item of value) query.append(key, String(item));
  } else if (value !== null && typeof value === "object") {
    query.append(key, JSON.stringify(value));
  } else {
    query.append(key, String(value));
  }
}

export function buildRequest(op: OperationMeta, rawParams: Record<string, unknown>, cfg: RelayConfig): RelayRequest {
  const params = rawParams ?? {};
  const namesIn = (loc: ParamLocation) => new Set(op.params.filter((p) => p.in === loc).map((p) => p.name));
  const pathNames = namesIn("path");
  const queryNames = namesIn("query");
  const headerNames = namesIn("header");
  const bodyNames = namesIn("body");
  const hasBody = bodyNames.size > 0;

  let path = op.path;
  for (const param of op.params) {
    if (param.in !== "path") continue;
    const value = params[param.name];
    if (value === undefined || value === null || value === "") {
      throw new Error(`Missing required path parameter "${param.name}" for operation ${op.operationId}`);
    }
    // encodeURIComponent keeps "." and "..", and the URL parser then removes
    // them as path segments. Thus "../roll" could reach another operation.
    const text = String(value);
    if (text === "." || text === "..") {
      throw new Error(`Path parameter "${param.name}" cannot be "${text}" for operation ${op.operationId}`);
    }
    path = path.replace(`{${param.name}}`, encodeURIComponent(text));
  }

  const query = new URLSearchParams();
  const headers: Record<string, string> = {};
  const body: Record<string, unknown> = {};

  for (const [key, value] of Object.entries(params)) {
    if (value === undefined) continue;
    if (pathNames.has(key) || AUTH_PARAMS.has(key.toLowerCase())) continue;
    // A model often sends null for an argument that it does not use. In a
    // query or a header, null would become the text "null". In a JSON body,
    // null can be a real value, thus only clientId is dropped there.
    const inBody = hasBody && !queryNames.has(key) && !headerNames.has(key);
    if (value === null && (!inBody || key === "clientId")) continue;
    if (queryNames.has(key)) {
      appendQuery(query, key, value);
    } else if (headerNames.has(key)) {
      headers[key] = String(value);
    } else if (hasBody) {
      body[key] = value;
    } else {
      appendQuery(query, key, value);
    }
  }

  if (cfg.clientId !== undefined) {
    if (queryNames.has("clientId") && !query.has("clientId")) {
      query.set("clientId", cfg.clientId);
    } else if (bodyNames.has("clientId") && body.clientId === undefined) {
      body.clientId = cfg.clientId;
    }
  }

  if (cfg.apiKey) headers["x-api-key"] = cfg.apiKey;

  const queryString = query.toString();
  const request: RelayRequest = {
    method: op.method,
    url: `${cfg.relayUrl}${path}${queryString ? `?${queryString}` : ""}`,
    headers,
  };
  if (hasBody && Object.keys(body).length > 0) {
    headers["content-type"] = "application/json";
    request.body = JSON.stringify(body);
  }
  return request;
}

export async function callRelay(
  op: OperationMeta,
  params: Record<string, unknown>,
  cfg: RelayConfig,
): Promise<RelayResponse> {
  const request = buildRequest(op, params, cfg);
  const response = await fetch(request.url, {
    method: request.method,
    headers: request.headers,
    body: request.body,
    signal: AbortSignal.timeout(cfg.requestTimeoutMs),
  });
  // Only text can go to the model. A file would be damaged as text and would
  // fill the context. An event stream never ends.
  const contentType = (response.headers.get("content-type") ?? "").toLowerCase();
  const mediaType = contentType.split(";")[0].trim();
  const isStream = mediaType === "text/event-stream";
  const isText = mediaType === "" || mediaType.startsWith("text/") || /(^|[/+])(json|xml)$/.test(mediaType);
  if (isStream || !isText) {
    await response.body?.cancel();
    const length = Number(response.headers.get("content-length"));
    return {
      status: response.status,
      ok: response.ok,
      data: {
        omitted: isStream ? "event stream" : "binary body",
        contentType: mediaType,
        ...(Number.isFinite(length) && length > 0 ? { bytes: length } : {}),
        message: isStream
          ? "This server cannot read an event stream. Use a request that returns one answer."
          : "This server returns text only. Download the file with an HTTP client.",
      },
    };
  }
  const text = await response.text();
  let data: unknown = text;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
  }
  return { status: response.status, ok: response.ok, data };
}
