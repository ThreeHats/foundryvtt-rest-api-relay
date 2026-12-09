/**
 * @description Proxy tests: the relay behind Caddy, behind nginx and behind
 * SWAG. The tests check what docs/md/installation.md tells about a reverse
 * proxy, and the nginx site files of docs/md/relay-app-duckdns-example.md. They
 * need no Foundry: a WebSocket of the test is the stand-in for a world.
 * @endpoints GET /api/health, POST /auth/login, POST /admin/auth/login,
 * POST /auth/pair-request, POST /auth/key-request, POST /auth/pair, /relay,
 * /ws/api, GET /hooks/subscribe, POST /upload
 */
import fs from 'fs';
import path from 'path';
import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import {
  stack,
  caddy,
  nginx,
  swag,
  caddyAcme,
  acmeCa,
  siteCertificate,
  Proxy,
  Account,
  Pairing,
  SocketLog,
  request,
  holdStream,
  openSocket,
  loginFromClient,
  serviceLog,
  registerAccount,
  bearer,
  createScopedKey,
  pairWorld,
  connectStandInWorld,
  sleep,
} from './stack';

const subnet = process.env.PROXY_TEST_SUBNET ?? '10.213.77';
/** The fixed addresses of the client containers in docker-compose.proxy-test.yml. */
const clientAddress: Record<string, string> = {
  'client-a': `${subnet}.101`,
  'client-b': `${subnet}.102`,
  'client-c': `${subnet}.103`,
  'client-d': `${subnet}.104`,
  'client-e': `${subnet}.105`,
  'client-f': `${subnet}.106`,
};
const proxyAddress: Record<string, string> = { Caddy: `${subnet}.10`, nginx: `${subnet}.11`, SWAG: `${subnet}.12` };

/** An address that no container of the stack has. */
const forgedAddress = '203.0.113.50';

/** AUTH_RATE_LIMIT of the relay: logins from one address in 15 minutes. */
const loginLimit = 5;

/** The time that an idle connection must stay open in the hold tests. */
const holdMs = 50000;

const stripAnsi = (text: string) => text.replace(/\x1b\[[0-9;]*m/g, '');

/** The lines of the relay log that record a failed login from `address`. */
async function failedLoginsFrom(service: string, address: string): Promise<number> {
  const log = stripAnsi(await serviceLog(service));
  // The address must not be the start of a longer one: .10 and .101.
  const field = new RegExp(`ip=${address.replace(/\./g, '\\.')}(?![0-9])`);
  return log.split('\n').filter(line => line.includes('Login failed') && field.test(line)).length;
}

let account: Account;

beforeAll(async () => {
  // One account for the three proxies: each registration and each login from the
  // test host counts against the login limit of one address.
  account = await registerAccount(caddy, caddy.site, 'user');
});

describe.each<[string, Proxy]>([['Caddy', caddy], ['nginx', nginx], ['SWAG', swag]])('The relay behind %s', (_label, proxy) => {
  let key: string;
  let pairing: Pairing;
  let world: SocketLog | undefined;

  beforeAll(async () => {
    key = await createScopedKey(proxy, proxy.site, account, ['clients:read', 'events:subscribe', 'file:write']);
  });

  afterAll(async () => {
    // The next proxy must find no connected world of this account.
    world?.socket.close();
    await world?.waitForClose().catch(() => undefined);
    await sleep(500);
  });

  // --- HTTPS and plain routes ------------------------------------------------

  test('the health route answers over HTTPS with a certificate of the proxy', async () => {
    const answer = await request(proxy, proxy.site, 'GET', '/api/health');
    expect(answer.status).toBe(200);
    expect(answer.json.status).toBe('ok');
  });

  test('the dashboard page and the admin page load', async () => {
    const dashboard = await request(proxy, proxy.site, 'GET', '/');
    expect(dashboard.status).toBe(200);
    expect(String(dashboard.headers['content-type'])).toContain('text/html');
    const admin = await request(proxy, proxy.site, 'GET', '/admin');
    expect(admin.status).toBe(200);
  });

  test('a login gives a session, and a session route accepts it', async () => {
    const login = await request(proxy, proxy.site, 'POST', '/auth/login', {
      body: { email: account.email, password: account.password },
    });
    expect(login.status).toBe(200);
    expect(typeof login.json.sessionToken).toBe('string');
    const data = await request(proxy, proxy.site, 'GET', '/auth/user-data', {
      headers: { Authorization: `Bearer ${login.json.sessionToken}` },
    });
    expect(data.status).toBe(200);
    expect(data.json.email).toBe(account.email);
  });

  test('an admin login gives a Secure cookie, and an admin route accepts it', async () => {
    const login = await request(proxy, proxy.site, 'POST', '/admin/auth/login', {
      body: { email: stack.adminEmail, password: stack.adminPassword },
    });
    expect(login.status).toBe(200);
    const setCookie = (login.headers['set-cookie'] ?? []).find(cookie => cookie.includes('admin_token='));
    // ADMIN_SECURE_COOKIES=true: the cookie has the __Host- prefix and the Secure flag.
    expect(setCookie).toMatch(/^__Host-admin_token=/);
    expect(setCookie).toContain('Secure');
    const me = await request(proxy, proxy.site, 'GET', '/admin/auth/me', {
      headers: { Cookie: setCookie!.split(';')[0], 'X-CSRF-Token': login.json.csrfToken },
    });
    expect(me.status).toBe(200);
    expect(me.json.email).toBe(stack.adminEmail);
  });

  // --- Links -----------------------------------------------------------------

  test('with FRONTEND_URL, the pairing link and the approval link start with it', async () => {
    const pair = await request(proxy, proxy.site, 'POST', '/auth/pair-request', { body: { worldId: `link-${proxy.label}` } });
    expect(pair.status).toBe(201);
    expect(pair.json.pairUrl).toBe(`${stack.frontendUrl}/pair/${pair.json.code}`);
    const approval = await request(proxy, proxy.site, 'POST', '/auth/key-request', {
      body: { appName: 'Proxy test', scopes: ['clients:read'] },
    });
    expect(approval.status).toBe(201);
    expect(approval.json.approvalUrl).toBe(`${stack.frontendUrl}/approve/${approval.json.code}`);
  });

  test('without FRONTEND_URL, the links use the Host header and X-Forwarded-Proto of the proxy', async () => {
    // The proxy.conf of SWAG sends "Host $host", which has no port. The site
    // file of the guide listens on port 3010, thus a relay behind SWAG must
    // have FRONTEND_URL, as the compose file of the guide has it.
    const origin = proxy.hostHasPort ? `https://${proxy.plainSite}:${proxy.port}` : `https://${proxy.plainSite}`;
    const pair = await request(proxy, proxy.plainSite, 'POST', '/auth/pair-request', { body: { worldId: `link-${proxy.label}` } });
    expect(pair.status).toBe(201);
    expect(pair.json.pairUrl).toBe(`${origin}/pair/${pair.json.code}`);
    const approval = await request(proxy, proxy.plainSite, 'POST', '/auth/key-request', {
      body: { appName: 'Proxy test', scopes: ['clients:read'] },
    });
    expect(approval.status).toBe(201);
    expect(approval.json.approvalUrl).toBe(`${origin}/approve/${approval.json.code}`);
  });

  // --- WebSocket -------------------------------------------------------------

  test('/ws/api closes with 4002 for a key that is not valid', async () => {
    const socket = openSocket(proxy, proxy.site, '/ws/api', { type: 'auth', token: 'not-a-key' });
    await socket.opened;
    expect(await socket.waitForClose()).toEqual({ code: 4002, reason: 'Invalid API key' });
  });

  test('/ws/api closes with 4002 for a valid key when no world is connected', async () => {
    const socket = openSocket(proxy, proxy.site, '/ws/api', { type: 'auth', token: key });
    await socket.opened;
    expect(await socket.waitForClose()).toEqual({ code: 4002, reason: 'No connected Foundry client found' });
  });

  test('/relay refuses a token in the URL with 400', async () => {
    const socket = openSocket(proxy, proxy.site, '/relay?id=fvtt_0123456789abcdef&token=abc');
    await expect(socket.opened).rejects.toThrow();
    expect(socket.upgradeStatus).toBe(400);
  });

  test('/relay closes with 1008 for a connection token that is not valid', async () => {
    const socket = openSocket(proxy, proxy.site, '/relay?id=fvtt_0123456789abcdef&worldId=none', { type: 'auth', token: 'f'.repeat(64) });
    await socket.opened;
    expect(await socket.waitForClose()).toEqual({ code: 1008, reason: 'Authentication failed' });
  });

  test('/relay accepts the connection token of a pairing in the first message', async () => {
    pairing = await pairWorld(proxy, proxy.site, account, `world-${proxy.label}-${stack.runId}`);
    expect(pairing.clientId).toMatch(/^fvtt_/);
    // The relay sees X-Forwarded-Proto: https, thus the URL is wss.
    expect(pairing.relayUrl).toMatch(/^wss:\/\//);
    world = await connectStandInWorld(proxy, proxy.site, pairing);

    const clients = await request(proxy, proxy.site, 'GET', '/clients', { headers: { 'x-api-key': key } });
    expect(clients.status).toBe(200);
    const row = clients.json.clients.find((client: any) => client.clientId === pairing.clientId);
    expect(row?.isOnline).toBe(true);
    // The relay records the address of the browser, and not the address of
    // the proxy container (.10 for Caddy, .11 for nginx, .12 for SWAG).
    expect(typeof row?.ipAddress).toBe('string');
    expect(row.ipAddress).not.toMatch(/\.(10|11|12)(:\d+)?$/);
  });

  test('/ws/api sends "connected" for a scoped key, and answers a ping', async () => {
    const socket = openSocket(proxy, proxy.site, `/ws/api?clientId=${pairing.clientId}`, { type: 'auth', token: key });
    await socket.opened;
    const connected = await socket.waitFor(message => message?.type === 'connected');
    expect(connected.clientId).toBe(pairing.clientId);
    expect(connected.eventChannels).toContain('hooks');
    socket.socket.send(JSON.stringify({ type: 'ping', requestId: 'ping-1' }));
    const pong = await socket.waitFor(message => message?.type === 'pong');
    expect(pong.requestId).toBe('ping-1');
    socket.socket.close();
  });

  test('/ws/api closes with 4002 for a connection token', async () => {
    const socket = openSocket(proxy, proxy.site, `/ws/api?clientId=${pairing.clientId}`, { type: 'auth', token: pairing.token });
    await socket.opened;
    expect(await socket.waitForClose()).toEqual({
      code: 4002,
      reason: 'Connection tokens are not accepted on /ws/api: use a scoped API key',
    });
  });

  // --- Event stream and upload -----------------------------------------------

  test('an event stream sends its first event immediately', async () => {
    const stream = await holdStream(proxy, proxy.site, `/hooks/subscribe?clientId=${pairing.clientId}`, { 'x-api-key': key }, 3000);
    expect(stream.status).toBe(200);
    expect(stream.contentType).toContain('text/event-stream');
    expect(stream.text).toContain('event: connected');
    expect(stream.chunkTimes[0]).toBeLessThan(2000);
    expect(stream.endedEarly).toBe(false);
  });

  test('a 20 MB upload goes through the proxy to the world', async () => {
    const file = Buffer.alloc(20 * 1024 * 1024, 7);
    const headers = { 'x-api-key': key, 'Content-Type': 'application/octet-stream' };

    // With no path, the relay reads the full body and then refuses the request.
    // The answer is the JSON error of the relay, not a 413 of the proxy.
    const refused = await request(proxy, proxy.site, 'POST', `/upload?clientId=${pairing.clientId}`, { headers, body: file });
    expect(refused.status).toBe(400);
    expect(refused.json.error).toBe("'path' and 'filename' are required");

    // With a path, the relay sends the file to the world. The stand-in world
    // counts the bytes and answers as the module does.
    world!.messages.length = 0;
    const upload = request(proxy, proxy.site, 'POST',
      `/upload?clientId=${pairing.clientId}&path=proxy-test&filename=file.bin`, { headers, body: file, timeoutMs: 90000 });
    const message = await world!.waitFor(candidate => candidate?.type === 'upload-file', 60000);
    const prefix = 'data:application/octet-stream;base64,';
    expect(message.fileData.startsWith(prefix)).toBe(true);
    expect(Buffer.from(message.fileData.slice(prefix.length), 'base64').equals(file)).toBe(true);
    world!.socket.send(JSON.stringify({
      type: 'upload-file-result', requestId: message.requestId, success: true, data: { path: 'proxy-test/file.bin' },
    }));
    const answer = await upload;
    expect(answer.status).toBe(200);
    expect(answer.json.data.path).toBe('proxy-test/file.bin');
  });

  // --- Idle connections ------------------------------------------------------

  test(`an idle event stream and an idle WebSocket stay open for ${holdMs / 1000} seconds`, async () => {
    const socket = openSocket(proxy, proxy.site, `/ws/api?clientId=${pairing.clientId}`, { type: 'auth', token: key });
    await socket.opened;
    await socket.waitFor(message => message?.type === 'connected');
    let pings = 0;
    socket.socket.on('ping', () => { pings += 1; });

    const stream = await holdStream(proxy, proxy.site, `/hooks/subscribe?clientId=${pairing.clientId}`, { 'x-api-key': key }, holdMs);

    expect(stream.endedEarly).toBe(false);
    // The relay sends a keepalive comment each 15 seconds.
    expect((stream.text.match(/: keepalive/g) ?? []).length).toBeGreaterThanOrEqual(3);
    // The relay sends a WebSocket ping each 20 seconds.
    expect(pings).toBeGreaterThanOrEqual(2);
    expect(socket.closed).toBeUndefined();
    expect(world!.closed).toBeUndefined();
    socket.socket.close();
  });

  // --- Client address --------------------------------------------------------

  test('with TRUST_PROXY, the login limit counts each client address by itself', async () => {
    const [first, second] = proxy.clients;

    const statuses: number[] = [];
    for (let i = 0; i < loginLimit + 1; i++) statuses.push(await loginFromClient(proxy, first, proxy.site));
    expect(statuses).toEqual([...Array(loginLimit).fill(401), 429]);

    // A different client is not limited.
    expect(await loginFromClient(proxy, second, proxy.site)).toBe(401);

    // The relay recorded the address of the client, not the address of the proxy.
    expect(await failedLoginsFrom('relay', clientAddress[first])).toBe(loginLimit);
    expect(await failedLoginsFrom('relay', clientAddress[second])).toBe(1);
    expect(await failedLoginsFrom('relay', proxyAddress[proxy.label])).toBe(0);
  });

  test('a client cannot leave the login limit with its own X-Forwarded-For', async () => {
    const [first, second] = proxy.clients;

    // The first client is at its limit from the test before this one.
    expect(await loginFromClient(proxy, first, proxy.site, [`X-Forwarded-For: ${forgedAddress}`])).toBe(429);
    expect(await loginFromClient(proxy, first, proxy.site, [`X-Forwarded-For: ${forgedAddress}, ${clientAddress[second]}`])).toBe(429);
    expect(await loginFromClient(proxy, first, proxy.site, [`X-Forwarded-For: ${forgedAddress}`, 'X-Real-IP: 203.0.113.51'])).toBe(429);

    // A client cannot use the limit of a different client: the second client
    // sends the address of the first, and its request still counts as its own.
    expect(await loginFromClient(proxy, second, proxy.site, [`X-Forwarded-For: ${clientAddress[first]}`])).toBe(401);
    expect(await failedLoginsFrom('relay', clientAddress[second])).toBe(2);
    expect(await failedLoginsFrom('relay', forgedAddress)).toBe(0);
  });

  test('without TRUST_PROXY, all clients behind the proxy share one login limit', async () => {
    const [first, second] = proxy.clients;

    const statuses: number[] = [];
    for (let i = 0; i < loginLimit; i++) statuses.push(await loginFromClient(proxy, first, proxy.plainSite));
    expect(statuses).toEqual(Array(loginLimit).fill(401));

    // The second client sent no login to this relay, and it is refused.
    expect(await loginFromClient(proxy, second, proxy.plainSite)).toBe(429);
    expect(await failedLoginsFrom('relay-plain', proxyAddress[proxy.label])).toBe(loginLimit);
    expect(await failedLoginsFrom('relay-plain', clientAddress[first])).toBe(0);
  });
});

// --- Certificates from an ACME server ---------------------------------------------

describe('A certificate from an ACME server', () => {
  // Pebble is the ACME test server of Let's Encrypt. It makes a new CA at each
  // start, and each request below trusts only the root certificate of that CA.

  test('Caddy with the Caddyfile of the docs gets a certificate and serves the relay with it', async () => {
    const certificate = await siteCertificate(caddyAcme, caddyAcme.site);
    expect(certificate.issuer).toMatch(/^Pebble Intermediate CA/);
    expect(certificate.names).toEqual([caddyAcme.site]);

    const answer = await request(caddyAcme, caddyAcme.site, 'GET', '/api/health');
    expect(answer.status).toBe(200);
    expect(answer.json.status).toBe('ok');

    // The certificate is not from the CA of "tls internal".
    await expect(request(caddy, caddyAcme.site, 'GET', '/api/health')).rejects.toThrow();
    // A site with "tls internal" has no certificate from the ACME server.
    await expect(request({ ...caddy, ca: acmeCa }, caddy.site, 'GET', '/api/health')).rejects.toThrow();
  });

  test('certbot in SWAG gets one certificate for the two names of the site files', async () => {
    const certificate = await siteCertificate(swag, swag.site);
    expect(certificate.issuer).toMatch(/^Pebble Intermediate CA/);
    expect([...certificate.names].sort()).toEqual([swag.plainSite, swag.site].sort());
  });
});

// --- The contributor guide --------------------------------------------------------

describe('The files of the contributor guide', () => {
  const repo = path.resolve(__dirname, '../..');
  const page = fs.readFileSync(path.join(repo, 'docs/md/relay-app-duckdns-example.md'), 'utf8');
  const confDir = path.join(repo, 'documentation/full_docker_example/foundryvtt-docker/data/swag/config/nginx/site-confs');
  /** A site file with no empty line, no comment and no space at the start or the end of a line. */
  const lines = (text: string) => text.split('\n').map(line => line.trim()).filter(line => line && !line.startsWith('#'));
  /** The code block of the page that has the given line. */
  const block = (line: string) => {
    const found = page.split('```').find(part => part.includes(line));
    if (!found) throw new Error(`The page has no code block with "${line}"`);
    return found.replace(/^sh\n/, '');
  };

  // The SWAG tests use the files. A reader copies the page. The two must agree.
  test.each([
    ['foundryrelay.conf', 'set $upstream_app foundryrelay;'],
    ['foundryapp.conf', 'set $upstream_app foundryapp;'],
  ])('%s is the same in the page and in the example folder', (file, line) => {
    expect(lines(block(line))).toEqual(lines(fs.readFileSync(path.join(confDir, file), 'utf8')));
  });
});

// --- nginx with other settings ---------------------------------------------------

describe('nginx without the lines of the docs', () => {
  const defaults = 'nginx-defaults.proxytest.test';
  let key: string;
  let pairing: Pairing;
  let world: SocketLog;

  beforeAll(async () => {
    key = await createScopedKey(nginx, nginx.site, account, ['clients:read', 'events:subscribe', 'file:write']);
    pairing = await pairWorld(nginx, nginx.site, account, `world-defaults-${stack.runId}`);
    world = await connectStandInWorld(nginx, nginx.site, pairing);
  });

  afterAll(() => {
    world?.socket.close();
  });

  test('the default body limit of nginx refuses a 2 MB upload with its own 413', async () => {
    const answer = await request(nginx, defaults, 'POST', `/upload?clientId=${pairing.clientId}`, {
      headers: { 'x-api-key': key, 'Content-Type': 'application/octet-stream' },
      body: Buffer.alloc(2 * 1024 * 1024, 7),
    });
    expect(answer.status).toBe(413);
    expect(answer.json).toBeUndefined();
    expect(answer.text).toContain('nginx');
  });

  test('without the Upgrade and Connection lines, a WebSocket does not open', async () => {
    const socket = openSocket(nginx, defaults, `/ws/api?clientId=${pairing.clientId}`, { type: 'auth', token: key });
    await expect(socket.opened).rejects.toThrow();
    expect(socket.upgradeStatus).toBe(400);
  });

  test('with the default buffer of nginx, the events of a stream arrive', async () => {
    // The relay sends "X-Accel-Buffering: no" with a stream, thus nginx does
    // not hold the events in its buffer. Without that header, no byte arrives.
    const stream = await holdStream(nginx, defaults, `/hooks/subscribe?clientId=${pairing.clientId}`, { 'x-api-key': key }, 17000);
    // The relay sent the first event and one keepalive in this time.
    expect(stream.chunkTimes.length).toBeGreaterThanOrEqual(1);
    expect(stream.chunkTimes[0]).toBeLessThan(5000);
  });

  test('without the Host and X-Forwarded-Proto lines, the relay gets the internal name and http', async () => {
    // The relay builds this URL from the Host header and X-Forwarded-Proto.
    const pairing = await pairWorld(nginx, defaults, account, `world-host-${stack.runId}`);
    expect(pairing.relayUrl).toBe('ws://relay:3010/relay');
  });

  test('with "Host $host" and a public port that is not 443, the link has no port', async () => {
    const site = 'nginx-plain-host.proxytest.test';
    const pair = await request(nginx, site, 'POST', '/auth/pair-request', { body: { worldId: 'link-host' } });
    expect(pair.status).toBe(201);
    expect(pair.json.pairUrl).toBe(`https://${site}/pair/${pair.json.code}`);
  });
});

describe('The idle timeout of nginx', () => {
  let key: string;
  let pairing: Pairing;

  beforeAll(async () => {
    key = await createScopedKey(nginx, nginx.site, account, ['clients:read', 'events:subscribe']);
    pairing = await pairWorld(nginx, nginx.site, account, `world-timeout-${stack.runId}`);
  });

  test(`with a timeout of 25 seconds, the connections stay open for ${holdMs / 1000} seconds, and 5 seconds cut a stream`, async () => {
    // The stand-in world connects through the server with the 25 second timeout.
    const site = 'nginx-25s.proxytest.test';
    const world = await connectStandInWorld(nginx, site, pairing);
    const route = `/hooks/subscribe?clientId=${pairing.clientId}`;
    const headers = { 'x-api-key': key };
    const socket = openSocket(nginx, site, `/ws/api?clientId=${pairing.clientId}`, { type: 'auth', token: key });
    await socket.opened;
    await socket.waitFor(message => message?.type === 'connected');

    const [kept, cut] = await Promise.all([
      holdStream(nginx, site, route, headers, holdMs),
      holdStream(nginx, 'nginx-5s.proxytest.test', route, headers, holdMs),
    ]);

    // 25 seconds are more than the keepalive (15 seconds) and the ping (20 seconds).
    expect(kept.endedEarly).toBe(false);
    expect((kept.text.match(/: keepalive/g) ?? []).length).toBeGreaterThanOrEqual(3);
    expect(socket.closed).toBeUndefined();
    expect(world.closed).toBeUndefined();

    // 5 seconds are less than the keepalive: nginx ends the stream.
    expect(cut.status).toBe(200);
    expect(cut.endedEarly).toBe(true);
    expect(cut.openMs).toBeGreaterThan(4000);
    expect(cut.openMs).toBeLessThan(12000);
    expect(cut.text).not.toContain(': keepalive');

    socket.socket.close();
    world.socket.close();
  });
});
