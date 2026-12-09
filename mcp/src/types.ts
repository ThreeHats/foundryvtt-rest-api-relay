export type ParamLocation = "path" | "query" | "header" | "body";

export interface OperationParam {
  name: string;
  in: ParamLocation;
  required: boolean;
  type: string;
  description?: string;
}

export interface OperationMeta {
  operationId: string;
  tag: string;
  method: string;
  path: string;
  summary?: string;
  /** true for an operation that can change state. The server hides it and refuses it until MCP_ALLOW_DESTRUCTIVE is set. */
  destructive: boolean;
  params: OperationParam[];
}

export interface JsonSchema {
  type: "object";
  properties: Record<string, unknown>;
  required?: string[];
}

export interface McpTool {
  name: string;
  description: string;
  inputSchema: JsonSchema;
}
