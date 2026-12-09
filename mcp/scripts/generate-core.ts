import { AUTH_PARAMS } from "../src/http.js";
import type { JsonSchema, McpTool, OperationMeta, OperationParam, ParamLocation } from "../src/types.js";

interface RawParam {
  name: string;
  in: string;
  required?: boolean;
  description?: string;
  schema?: RawSchema;
}

interface RawSchema {
  type?: string;
  properties?: Record<string, RawSchema>;
  required?: string[];
  items?: RawSchema;
  description?: string;
}

export interface RawOperation {
  operationId: string;
  summary?: string;
  tags?: string[];
  parameters?: RawParam[];
  requestBody?: { content?: Record<string, { schema?: RawSchema }> };
  responses?: Record<string, { content?: Record<string, unknown> }>;
}

export interface OpenApiDoc {
  info?: { version?: string };
  tags?: { name: string }[];
  paths: Record<string, Record<string, RawOperation>>;
}

export interface GenerationModel {
  specVersion: string;
  operations: OperationMeta[];
  safeTools: McpTool[];
  destructiveTools: McpTool[];
  toolNameByOperation: Record<string, string>;
}

const HTTP_METHODS = ["get", "post", "put", "patch", "delete"];

export function toolNameForTag(tag: string): string {
  return `foundry_${tag.toLowerCase().replace(/[^a-z0-9]+/g, "_").replace(/^_+|_+$/g, "")}`;
}

// An operation that is not a GET is gated unless this list names it. Thus a new
// route of the relay stays closed until a person reads its handler and adds it
// here. Each entry gives the reason: the operation only reads, or it has no
// effect that stays in the world, on the relay or with the players.
export const READ_ONLY_OPERATIONS: ReadonlyMap<string, string> = new Map([
  ["post_filter", "It reads the documents that match the criteria in the body. It writes nothing."],
]);

// A GET that changes state is gated also. Each entry gives the reason.
export const GATED_GET_OPERATIONS: ReadonlyMap<string, string> = new Map([
  [
    "get_auth_key_request_code_status",
    "The first read after an approval returns the new API key one time and marks the request as exchanged.",
  ],
]);

export function isDestructive(method: string, operationId: string): boolean {
  if (method.toUpperCase() === "GET") return GATED_GET_OPERATIONS.has(operationId);
  return !READ_ONLY_OPERATIONS.has(operationId);
}

// A tool call returns one full answer. An event stream has no end, thus the
// call can only stop at the timeout. The MCP drops the Authorization header,
// thus an operation that requires it always gets 401.
export function isUnusable(op: RawOperation): boolean {
  if (op.responses?.["200"]?.content?.["text/event-stream"]) return true;
  return (op.parameters ?? []).some(
    (param) => param.in === "header" && param.required === true && param.name.toLowerCase() === "authorization",
  );
}

function schemaType(schema: RawSchema | undefined): string {
  if (!schema) return "any";
  if (schema.type === "array") return `${schema.items?.type ?? "any"}[]`;
  if (schema.type) return schema.type;
  return schema.properties ? "object" : "any";
}

function collectParams(op: RawOperation): OperationParam[] {
  const params: OperationParam[] = [];
  const seen = new Set<string>();
  for (const param of op.parameters ?? []) {
    if (param.in !== "path" && param.in !== "query" && param.in !== "header") continue;
    // The MCP sets the key from its config and drops a key argument, thus the
    // description must not ask the model for one.
    if (AUTH_PARAMS.has(param.name.toLowerCase())) continue;
    params.push({
      name: param.name,
      in: param.in as ParamLocation,
      required: Boolean(param.required),
      type: schemaType(param.schema),
      description: param.description,
    });
    seen.add(param.name);
  }
  const bodySchema = op.requestBody?.content?.["application/json"]?.schema;
  if (bodySchema?.type === "object" && bodySchema.properties) {
    const required = new Set(bodySchema.required ?? []);
    for (const [name, propSchema] of Object.entries(bodySchema.properties)) {
      if (seen.has(name)) continue;
      params.push({
        name,
        in: "body",
        required: required.has(name),
        type: schemaType(propSchema),
        description: propSchema.description,
      });
      seen.add(name);
    }
  }
  return params;
}

function clean(text: string | undefined): string {
  return (text ?? "").replace(/\s+/g, " ").trim();
}

function describeOperation(op: OperationMeta): string {
  const paramText = op.params.length
    ? op.params
        .map((p) => {
          const desc = p.description ? ` — ${clean(p.description)}` : "";
          return `${p.name} (${p.in}, ${p.type}, ${p.required ? "required" : "optional"})${desc}`;
        })
        .join("; ")
    : "no parameters";
  const flag = op.destructive ? " [GATED]" : "";
  const summary = op.summary ? ` — ${clean(op.summary)}` : "";
  return `- ${op.operationId} (${op.method} ${op.path})${flag}${summary}\n    params: ${paramText}`;
}

function makeTool(tag: string, ops: OperationMeta[], includesDestructive: boolean): McpTool {
  const note = includesDestructive
    ? " Includes the gated operations, which can change state (MCP_ALLOW_DESTRUCTIVE is set)."
    : "";
  const description =
    `FoundryVTT relay "${tag}" API.${note} Set "operation" to one of the operationIds below and pass that ` +
    `operation's arguments in "params" (path, query, header and JSON-body fields are all keyed by name; ` +
    `"clientId" defaults to RELAY_CLIENT_ID when omitted).\n\nOperations:\n` +
    ops.map(describeOperation).join("\n");
  const inputSchema: JsonSchema = {
    type: "object",
    properties: {
      operation: {
        type: "string",
        enum: ops.map((op) => op.operationId),
        description: `The ${tag} operation to run.`,
      },
      params: {
        type: "object",
        description: "Arguments for the chosen operation (see the operation list in this description). Omit when the operation takes none.",
        additionalProperties: true,
      },
    },
    required: ["operation"],
  };
  return { name: toolNameForTag(tag), description, inputSchema };
}

export function buildModel(doc: OpenApiDoc): GenerationModel {
  const operations: OperationMeta[] = [];
  for (const [path, item] of Object.entries(doc.paths)) {
    for (const [rawMethod, op] of Object.entries(item)) {
      if (!HTTP_METHODS.includes(rawMethod) || isUnusable(op)) continue;
      const method = rawMethod.toUpperCase();
      const tag = op.tags?.[0] ?? "Misc";
      operations.push({
        operationId: op.operationId,
        tag,
        method,
        path,
        summary: op.summary,
        destructive: isDestructive(method, op.operationId),
        params: collectParams(op),
      });
    }
  }

  const byTag = new Map<string, OperationMeta[]>();
  for (const op of operations) {
    const list = byTag.get(op.tag) ?? [];
    list.push(op);
    byTag.set(op.tag, list);
  }

  const declaredOrder = (doc.tags ?? []).map((t) => t.name);
  const tagOrder = [...declaredOrder.filter((t) => byTag.has(t))];
  for (const tag of byTag.keys()) if (!tagOrder.includes(tag)) tagOrder.push(tag);

  const safeTools: McpTool[] = [];
  const destructiveTools: McpTool[] = [];
  const toolNameByOperation: Record<string, string> = {};

  for (const tag of tagOrder) {
    const ops = byTag.get(tag)!;
    const toolName = toolNameForTag(tag);
    for (const op of ops) toolNameByOperation[op.operationId] = toolName;
    const safeOps = ops.filter((op) => !op.destructive);
    if (safeOps.length) safeTools.push(makeTool(tag, safeOps, false));
    if (ops.some((op) => op.destructive)) destructiveTools.push(makeTool(tag, ops, true));
  }

  return {
    specVersion: doc.info?.version ?? "unknown",
    operations,
    safeTools,
    destructiveTools,
    toolNameByOperation,
  };
}

export function renderModule(model: GenerationModel): string {
  const operationsRecord: Record<string, OperationMeta> = {};
  for (const op of model.operations) operationsRecord[op.operationId] = op;

  const gatedCount = model.operations.filter((op) => op.destructive).length;
  const header = [
    "// AUTO-GENERATED FILE — DO NOT EDIT BY HAND.",
    "// Regenerate with:  pnpm run generate",
    "// Source of truth: the relay's public/openapi.json.",
    `// Relay API version: ${model.specVersion}`,
    `// ${model.operations.length} operations across ${model.safeTools.length} safe tool(s); ${gatedCount} gated op(s) behind MCP_ALLOW_DESTRUCTIVE.`,
    "",
    'import type { McpTool, OperationMeta } from "../types.js";',
    "",
  ].join("\n");

  const stringify = (value: unknown) => JSON.stringify(value, null, 2);

  return (
    `${header}` +
    `export const OPERATIONS: Record<string, OperationMeta> = ${stringify(operationsRecord)};\n\n` +
    `export const TOOL_NAME_BY_OPERATION: Record<string, string> = ${stringify(model.toolNameByOperation)};\n\n` +
    `export const SAFE_TOOLS: McpTool[] = ${stringify(model.safeTools)};\n\n` +
    `export const DESTRUCTIVE_TOOLS: McpTool[] = ${stringify(model.destructiveTools)};\n`
  );
}
