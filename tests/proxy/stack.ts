/**
 * Helpers for the proxy tests. `scripts/test-proxy.sh` starts the stack of
 * `docker-compose.proxy-test.yml` and sets the PROXY_* variables.
 *
 * Each proxy name ends in `.proxytest.test`. No DNS server knows these names,
 * thus each request resolves them to 127.0.0.1 itself and keeps the name for
 * TLS and for the `Host` header. The certificate check stays on: a request
 * trusts only the CA of its proxy.
 */
import fs from 'fs';
import https from 'https';
import tls from 'tls';
import { execFile } from 'child_process';
import type { IncomingHttpHeaders, IncomingMessage } from 'http';
import WebSocket from 'ws';

function env(name: string): string {
  const value = process.env[name];
  if (!value) throw new Error(`${name} is not set. Run the proxy tests with scripts/test-proxy.sh.`);
  return value;
}

export const stack = {
  runId: env('PROXY_RUN_ID'),
  composeProject: env('PROXY_COMPOSE_PROJECT'),
  composeFile: env('PROXY_COMPOSE_FILE'),
  adminEmail: env('ADMIN_EMAIL'),
  adminPassword: env('ADMIN_PASSWORD'),
  /** The value of FRONTEND_URL of the relay that has one. */
  frontendUrl: 'https://public.proxytest.test',
};

/** One proxy, as the tests see it. */
export interface Proxy {
  label: string;
  /** Host port of the proxy on 127.0.0.1. */
  port: number;
  /** The port of the proxy in the Docker network. The client containers use it. */
  internalPort: number;
  /**
   * True when the proxy sends the public port to the relay in the `Host`
   * header. Without `FRONTEND_URL`, the links of the relay then have the port.
   */
  hostHasPort: boolean;
  ca: Buffer;
  /** The site in front of the relay with TRUST_PROXY=true and FRONTEND_URL. */
  site: string;
  /** The site in front of the relay with neither of the two. */
  plainSite: string;
  /** Two client containers that only the tests of this proxy use. */
  clients: [string, string];
}

export const caddy: Proxy = {
  label: 'Caddy',
  port: Number(env('PROXY_CADDY_PORT')),
  ca: fs.readFileSync(env('PROXY_CADDY_CA')),
  internalPort: 443,
  hostHasPort: true,
  site: 'caddy.proxytest.test',
  plainSite: 'caddy-plain.proxytest.test',
  clients: ['client-a', 'client-b'],
};

export const nginx: Proxy = {
  label: 'nginx',
  port: Number(env('PROXY_NGINX_PORT')),
  ca: fs.readFileSync(env('PROXY_NGINX_CA')),
  internalPort: 443,
  hostHasPort: true,
  site: 'nginx.proxytest.test',
  plainSite: 'nginx-plain.proxytest.test',
  clients: ['client-c', 'client-d'],
};

/** The root certificate of Pebble, the ACME test server of the stack. */
export const acmeCa = fs.readFileSync(env('PROXY_ACME_CA'));

/**
 * SWAG with the site files of the contributor guide
 * (docs/md/relay-app-duckdns-example.md). certbot in the SWAG container got the
 * certificate from Pebble. The site file listens on port 3010, and the
 * `proxy.conf` of SWAG sends `Host $host`, which has no port.
 */
export const swag: Proxy = {
  label: 'SWAG',
  port: Number(env('PROXY_SWAG_PORT')),
  ca: acmeCa,
  internalPort: 3010,
  hostHasPort: false,
  site: 'swag.proxytest.test',
  plainSite: 'swag-plain.proxytest.test',
  clients: ['client-e', 'client-f'],
};

/** The Caddy site that has no `tls internal`: Caddy got its certificate from Pebble. */
export const caddyAcme: Proxy = { ...caddy, ca: acmeCa, site: 'caddy-acme.proxytest.test' };

/** Resolves each name to 127.0.0.1. The form depends on the `all` option. */
function lookupLoopback(_host: string, options: any, callback: any): void {
  if (options && options.all) callback(null, [{ address: '127.0.0.1', family: 4 }]);
  else callback(null, '127.0.0.1', 4);
}

export interface Answer {
  status: number;
  headers: IncomingHttpHeaders;
  text: string;
  json: any;
}

export interface RequestOptions {
  headers?: Record<string, string>;
  /** An object goes as JSON. A Buffer goes as it is. */
  body?: unknown;
  timeoutMs?: number;
}

function openRequest(
  proxy: Proxy, site: string, method: string, route: string, options: RequestOptions,
  onResponse: (res: IncomingMessage) => void, onError: (err: Error) => void,
) {
  const headers: Record<string, string> = { ...(options.headers ?? {}) };
  let payload: Buffer | undefined;
  if (Buffer.isBuffer(options.body)) {
    payload = options.body;
  } else if (options.body !== undefined) {
    payload = Buffer.from(JSON.stringify(options.body));
    headers['Content-Type'] = headers['Content-Type'] ?? 'application/json';
  }
  if (payload) headers['Content-Length'] = String(payload.length);
  const req = https.request({
    host: site,
    port: proxy.port,
    servername: site,
    path: route,
    method,
    headers,
    ca: proxy.ca,
    lookup: lookupLoopback,
    agent: false,
  }, onResponse);
  req.on('error', onError);
  req.setTimeout(options.timeoutMs ?? 60000, () => req.destroy(new Error(`${method} ${route} got no answer in time`)));
  req.end(payload);
  return req;
}

/** Sends one HTTPS request to a site of a proxy and reads the full answer. */
export function request(proxy: Proxy, site: string, method: string, route: string, options: RequestOptions = {}): Promise<Answer> {
  return new Promise((resolve, reject) => {
    openRequest(proxy, site, method, route, options, res => {
      const chunks: Buffer[] = [];
      res.on('data', chunk => chunks.push(chunk));
      res.on('error', reject);
      res.on('end', () => {
        const text = Buffer.concat(chunks).toString('utf8');
        let json: any;
        try { json = JSON.parse(text); } catch { json = undefined; }
        resolve({ status: res.statusCode ?? 0, headers: res.headers, text, json });
      });
    }, reject);
  });
}

export interface SiteCertificate {
  /** The common name of the CA that signed the certificate. */
  issuer: string;
  /** The DNS names of the certificate. */
  names: string[];
}

/** Reads the certificate that a site of a proxy sends. The check against the CA of the proxy stays on. */
export function siteCertificate(proxy: Proxy, site: string): Promise<SiteCertificate> {
  return new Promise((resolve, reject) => {
    const socket = tls.connect({ host: '127.0.0.1', port: proxy.port, servername: site, ca: proxy.ca }, () => {
      const certificate = socket.getPeerCertificate();
      socket.end();
      resolve({
        issuer: String(certificate.issuer?.CN ?? ''),
        names: String(certificate.subjectaltname ?? '').split(', ').map(name => name.replace(/^DNS:/, '')),
      });
    });
    socket.on('error', reject);
    socket.setTimeout(15000, () => socket.destroy(new Error(`No TLS answer from ${site}`)));
  });
}

export interface StreamResult {
  status: number;
  contentType: string;
  /** Milliseconds from the request to each chunk of the body. */
  chunkTimes: number[];
  text: string;
  /** True when the proxy or the relay ended the stream before `holdMs`. */
  endedEarly: boolean;
  /** Milliseconds from the request to the end of the stream. */
  openMs: number;
}

/**
 * Opens an event stream and keeps it for `holdMs`. Then it closes the stream
 * from the client side. A stream that ends before that time has `endedEarly`.
 */
export function holdStream(proxy: Proxy, site: string, route: string, headers: Record<string, string>, holdMs: number): Promise<StreamResult> {
  return new Promise((resolve, reject) => {
    const start = Date.now();
    const result: StreamResult = { status: 0, contentType: '', chunkTimes: [], text: '', endedEarly: false, openMs: 0 };
    let timer: NodeJS.Timeout | undefined;
    let done = false;
    const finish = (early: boolean) => {
      if (done) return;
      done = true;
      if (timer) clearTimeout(timer);
      result.endedEarly = early;
      result.openMs = Date.now() - start;
      req.destroy();
      resolve(result);
    };
    const req = openRequest(proxy, site, 'GET', route, { headers, timeoutMs: holdMs + 30000 }, res => {
      result.status = res.statusCode ?? 0;
      result.contentType = String(res.headers['content-type'] ?? '');
      res.on('data', chunk => {
        result.chunkTimes.push(Date.now() - start);
        result.text += chunk.toString('utf8');
      });
      res.on('end', () => finish(true));
      res.on('close', () => finish(true));
      res.on('error', () => finish(true));
    }, err => (done ? undefined : reject(err)));
    timer = setTimeout(() => finish(false), holdMs);
  });
}

// --- WebSocket ---------------------------------------------------------------

export interface SocketLog {
  socket: WebSocket;
  /** The JSON messages that came, in sequence. */
  messages: any[];
  /** Set when the socket is closed. */
  closed?: { code: number; reason: string };
  /** Set when the upgrade failed: the HTTP status of the answer, or 0. */
  upgradeStatus?: number;
  /** Resolves when the upgrade is done, and rejects when it fails. */
  opened: Promise<void>;
  /** Waits for a message for which `match` is true. */
  waitFor(match: (message: any) => boolean, timeoutMs?: number): Promise<any>;
  /** Waits for the close of the socket. */
  waitForClose(timeoutMs?: number): Promise<{ code: number; reason: string }>;
}

/** Opens a WebSocket through a proxy. `first` goes out when the socket opens. */
export function openSocket(proxy: Proxy, site: string, route: string, first?: unknown): SocketLog {
  const socket = new WebSocket(`wss://${site}:${proxy.port}${route}`, {
    ca: proxy.ca,
    lookup: lookupLoopback,
    handshakeTimeout: 15000,
  } as any);
  const waiters: Array<() => void> = [];
  const wake = () => waiters.splice(0).forEach(run => run());
  const log: SocketLog = {
    socket,
    messages: [],
    opened: new Promise<void>((resolve, reject) => {
      socket.once('open', () => {
        if (first !== undefined) socket.send(JSON.stringify(first));
        resolve();
      });
      socket.once('unexpected-response', (_req, res) => {
        log.upgradeStatus = res.statusCode ?? 0;
        res.resume();
        reject(new Error(`The upgrade of ${route} got HTTP ${res.statusCode}`));
      });
      socket.once('error', err => {
        log.upgradeStatus = log.upgradeStatus ?? 0;
        reject(err);
      });
    }),
    waitFor(match, timeoutMs = 15000) {
      return poll(`a message on ${route}`, () => log.messages.find(match), timeoutMs);
    },
    waitForClose(timeoutMs = 15000) {
      return poll(`the close of ${route}`, () => log.closed, timeoutMs);
    },
  };
  // A test that expects a failed upgrade reads upgradeStatus and not the promise.
  log.opened.catch(() => undefined);
  socket.on('message', data => {
    try { log.messages.push(JSON.parse(data.toString())); } catch { log.messages.push(data.toString()); }
    wake();
  });
  socket.on('close', (code, reason) => {
    log.closed = { code, reason: reason.toString() };
    wake();
  });
  socket.on('error', () => wake());

  function poll<T>(what: string, read: () => T | undefined, timeoutMs: number): Promise<T> {
    return new Promise((resolve, reject) => {
      const check = () => {
        const value = read();
        if (value !== undefined) {
          clearTimeout(timer);
          resolve(value);
          return true;
        }
        return false;
      };
      const timer = setTimeout(() => reject(new Error(`No ${what} in ${timeoutMs} ms. Messages: ${JSON.stringify(log.messages).slice(0, 300)}`)), timeoutMs);
      if (check()) return;
      const again = () => { if (!check()) waiters.push(again); };
      waiters.push(again);
    });
  }
  return log;
}

// --- Client containers -------------------------------------------------------

function compose(args: string[]): Promise<string> {
  return new Promise((resolve, reject) => {
    execFile('docker', ['compose', '-p', stack.composeProject, '-f', stack.composeFile, ...args],
      { encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 },
      (err, stdout, stderr) => (err ? reject(new Error(`docker compose ${args.join(' ')}: ${stderr || err.message}`)) : resolve(stdout)));
  });
}

/**
 * Sends a login with a wrong password from a client container, and gives the
 * HTTP status. The request goes to the port of the proxy in the Docker
 * network, thus the proxy sees the address of that container. `-k`: the
 * container does not have the CA, and this request does not test TLS.
 */
export async function loginFromClient(proxy: Proxy, client: string, site: string, extraHeaders: string[] = []): Promise<number> {
  const args = ['exec', '-T', client, 'curl', '-sk', '-o', '/dev/null', '-w', '%{http_code}',
    '-X', 'POST', `https://${site}:${proxy.internalPort}/auth/login`,
    '-H', 'Content-Type: application/json'];
  for (const header of extraHeaders) args.push('-H', header);
  args.push('-d', JSON.stringify({ email: `nobody-${stack.runId}@example.com`, password: 'Wrong-Password-1' }));
  return Number(await compose(args));
}

/** The log of one service of the stack. */
export function serviceLog(service: string): Promise<string> {
  return compose(['logs', '--no-color', '--no-log-prefix', service]);
}

// --- Accounts ----------------------------------------------------------------

export interface Account {
  email: string;
  password: string;
  sessionToken: string;
}

/** Registers an account at example.com on the relay behind `site`. */
export async function registerAccount(proxy: Proxy, site: string, tag: string): Promise<Account> {
  const email = `proxy-${tag}-${stack.runId}@example.com`;
  const password = `Proxy-Test-${stack.runId}-Aa1`;
  const answer = await request(proxy, site, 'POST', '/auth/register', { body: { email, password } });
  if (answer.status !== 201 || !answer.json?.sessionToken) {
    throw new Error(`Registration of ${email} gave ${answer.status}: ${answer.text.slice(0, 200)}`);
  }
  return { email, password, sessionToken: answer.json.sessionToken };
}

export function bearer(account: Account): Record<string, string> {
  return { Authorization: `Bearer ${account.sessionToken}` };
}

/** Makes a scoped API key with the session of the account. */
export async function createScopedKey(proxy: Proxy, site: string, account: Account, scopes: string[]): Promise<string> {
  const answer = await request(proxy, site, 'POST', '/auth/api-keys', {
    headers: bearer(account),
    body: { name: `proxy-test-${proxy.label}`, scopes },
  });
  const key = answer.json?.key ?? answer.json?.apiKey?.key;
  if (answer.status !== 201 || typeof key !== 'string') {
    throw new Error(`The key request gave ${answer.status}: ${answer.text.slice(0, 200)}`);
  }
  return key;
}

export interface Pairing {
  clientId: string;
  token: string;
  /** The `relayUrl` field of the answer of `POST /auth/pair`. */
  relayUrl: string;
  worldId: string;
}

/** Makes a pairing code and exchanges it, as the Foundry module does. */
export async function pairWorld(proxy: Proxy, site: string, account: Account, worldId: string): Promise<Pairing> {
  const code = await request(proxy, site, 'POST', '/auth/connection-tokens', { headers: bearer(account), body: {} });
  if (code.status !== 201 || !code.json?.code) throw new Error(`The pairing code request gave ${code.status}: ${code.text.slice(0, 200)}`);
  const pair = await request(proxy, site, 'POST', '/auth/pair', {
    body: { code: code.json.code, worldId, worldTitle: `Proxy test world ${proxy.label}` },
  });
  if (pair.status !== 200 || !pair.json?.token) throw new Error(`The pair exchange gave ${pair.status}: ${pair.text.slice(0, 200)}`);
  return { clientId: pair.json.clientId, token: pair.json.token, relayUrl: pair.json.relayUrl, worldId };
}

/** The URL path that the Foundry module uses for its connection. */
export function relayRoute(pairing: Pairing): string {
  const query = new URLSearchParams({
    id: pairing.clientId,
    worldId: pairing.worldId,
    worldTitle: 'Proxy test world',
    foundryVersion: '13.345',
    systemId: 'proxytest',
    systemTitle: 'Proxy Test',
    systemVersion: '1.0.0',
  });
  return `/relay?${query.toString()}`;
}

/**
 * Connects to `/relay` as the Foundry module does: the connection token goes
 * in the first message. The socket is a stand-in for a world. It answers no
 * request, but the relay then has a connected client for the routes that need
 * one.
 */
export async function connectStandInWorld(proxy: Proxy, site: string, pairing: Pairing): Promise<SocketLog> {
  const world = openSocket(proxy, site, relayRoute(pairing), { type: 'auth', token: pairing.token });
  await world.opened;
  await world.waitFor(message => message?.type === 'auth-success');
  return world;
}

export const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));
