export interface RelayConfig {
  relayUrl: string;
  apiKey?: string;
  clientId?: string;
  allowDestructive: boolean;
  requestTimeoutMs: number;
}

const DEFAULT_REQUEST_TIMEOUT_MS = 60000;

const DESTRUCTIVE_ENV_KEYS = ["MCP_ALLOW_DESTRUCTIVE", "RELAY_ALLOW_DESTRUCTIVE"];

function isTruthy(value: string | undefined): boolean {
  if (!value) return false;
  const v = value.toLowerCase();
  return v === "1" || v === "true" || v === "yes" || v === "on";
}

function parseTimeout(value: string | undefined): number {
  const ms = Number(value);
  return Number.isFinite(ms) && ms > 0 ? ms : DEFAULT_REQUEST_TIMEOUT_MS;
}

// Node refuses a header value that has a control character, thus such a key
// fails on each request. The error text must not hold the key.
function checkApiKey(apiKey: string | undefined): void {
  if (apiKey !== undefined && /[\u0000-\u001f\u007f]/.test(apiKey)) {
    throw new Error(
      "RELAY_API_KEY contains a control character (for example a line break). Remove the character and start the server again.",
    );
  }
}

export function loadConfig(env: NodeJS.ProcessEnv = process.env): RelayConfig {
  checkApiKey(env.RELAY_API_KEY);
  return {
    relayUrl: (env.RELAY_URL || "http://localhost:3010").replace(/\/+$/, ""),
    apiKey: env.RELAY_API_KEY,
    clientId: env.RELAY_CLIENT_ID,
    allowDestructive: DESTRUCTIVE_ENV_KEYS.some((key) => isTruthy(env[key])),
    requestTimeoutMs: parseTimeout(env.MCP_REQUEST_TIMEOUT_MS),
  };
}
