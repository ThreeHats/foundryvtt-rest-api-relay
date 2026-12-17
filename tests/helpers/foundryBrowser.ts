/**
 * A second Foundry client, driven by the test process.
 *
 * Four behaviors only exist between two clients, and a suite that talks to one
 * client cannot see any of them:
 *
 *   - A FogExploration write does not broadcast, so the module emits a
 *     `fog-refresh` message and other clients reload.
 *   - `PUT /targets` for another user rides the module socket, and that user's
 *     own client applies it so Foundry broadcasts the change.
 *   - An expired interactive card rewrites its chat message, which every
 *     client re-renders with the buttons switched off.
 *   - `assertDelegatable` refuses a target user who is not connected.
 *
 * So this helper starts a real browser, joins the world as a second user, and
 * evaluates expressions inside that page. It speaks the Chrome DevTools
 * Protocol over the `ws` dependency the suite already carries, so it needs no
 * browser-automation package, only a Chrome or Chromium binary.
 *
 * Reaching Foundry: the relay talks to Foundry over the Docker network, and
 * the test process is outside it. Set `FOUNDRY_PUBLIC_URL` (or
 * `FOUNDRY_HOST_PORT`, which `docker-compose.ui.yml` publishes) to say where
 * Foundry is. A run with more than one Foundry version has one server for
 * each, thus `FOUNDRY_PUBLIC_URL_V<major>` names the server of one version and
 * comes first. Without these, this asks Docker for the container address,
 * which the host can reach directly on Linux. When none of that works,
 * `openSecondClient` returns null and the caller records a skip.
 */

import { execFileSync, spawn, ChildProcess } from 'child_process';
import * as fs from 'fs';
import * as os from 'os';
import * as path from 'path';
import WebSocket from 'ws';
import { createWorldUser, deleteWorldUser, WorldUser } from './worldUsers';
import { recordSkip } from './skips';
import { execJs, js } from './executeJs';

const CHROME_CANDIDATES = [
  process.env.CHROME_PATH,
  '/usr/bin/google-chrome',
  '/usr/bin/google-chrome-stable',
  '/usr/bin/chromium',
  '/usr/bin/chromium-browser',
  '/snap/bin/chromium',
];

/** Path to a Chrome or Chromium binary, or null when none is installed. */
export function findChrome(): string | null {
  for (const candidate of CHROME_CANDIDATES) {
    if (candidate && fs.existsSync(candidate)) return candidate;
  }
  // Puppeteer's download cache, present on many developer machines.
  const cache = path.join(os.homedir(), '.cache', 'puppeteer', 'chrome');
  try {
    for (const build of fs.readdirSync(cache)) {
      const binary = path.join(cache, build, 'chrome-linux64', 'chrome');
      if (fs.existsSync(binary)) return binary;
    }
  } catch {
    // No cache directory: fall through.
  }
  return null;
}

async function statusOf(url: string): Promise<any | null> {
  try {
    const response = await fetch(`${url}/api/status`, { signal: AbortSignal.timeout(4000) });
    if (!response.ok) return null;
    return await response.json();
  } catch {
    return null;
  }
}

/**
 * Find a URL for the Foundry server that the test process can reach.
 * `world` filters the Docker search, so a Foundry container from another
 * project cannot be picked by mistake. `version` is the Foundry major of the
 * caller, for a run that has one server for each version.
 */
export async function resolveFoundryUrl(world: string, version?: string): Promise<string | null> {
  const explicit = (version && process.env[`FOUNDRY_PUBLIC_URL_V${version}`])
    || process.env.FOUNDRY_PUBLIC_URL
    || (process.env.FOUNDRY_HOST_PORT ? `http://localhost:${process.env.FOUNDRY_HOST_PORT}` : '');
  if (explicit) {
    return (await statusOf(explicit)) ? explicit.replace(/\/+$/, '') : null;
  }

  let names: string[];
  try {
    names = execFileSync('docker', ['ps', '--format', '{{.Names}}'], { encoding: 'utf8', timeout: 10000 })
      .split('\n')
      .map(n => n.trim())
      .filter(n => n.toLowerCase().includes('foundry'));
  } catch {
    return null; // No Docker on this machine.
  }

  const matches: string[] = [];
  for (const name of names) {
    let address = '';
    try {
      address = execFileSync(
        'docker',
        ['inspect', name, '--format', '{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}'],
        { encoding: 'utf8', timeout: 10000 }
      ).trim().split(/\s+/)[0];
    } catch {
      continue;
    }
    if (!address) continue;
    const url = `http://${address}:30000`;
    const status = await statusOf(url);
    if (status?.active && (!world || status.world === world)) matches.push(url);
  }
  // Two stacks can serve the same world name at once, a matrix run beside a
  // single-version one. Guessing between them would point a suite at another
  // run's world, so say nothing and let the caller record a skip.
  return matches.length === 1 ? matches[0] : null;
}

/** One request/response pair over the DevTools Protocol. */
interface Pending {
  resolve: (value: any) => void;
  reject: (error: Error) => void;
}

/**
 * Foundry needs WebGL for its canvas. `TEST_GPU=on` (the default) gives Chrome
 * the GPU flags that the relay uses. `TEST_GPU=off` uses SwiftShader, which
 * works on a host with no GPU.
 */
function gpuFlags(): string[] {
  if ((process.env.TEST_GPU ?? 'on') === 'off') return ['--enable-unsafe-swiftshader'];
  return ['--use-gl=angle', '--use-angle=vulkan'];
}

/** A browser page joined to a Foundry world as one user. */
export class FoundryBrowserClient {
  private nextId = 1;
  private readonly pending = new Map<number, Pending>();

  /** Set once the page target is attached. */
  private sessionId = '';

  private constructor(
    private readonly process: ChildProcess,
    private readonly socket: WebSocket,
    private readonly profileDir: string
  ) {}

  /** Start Chrome, open `url`, and attach to the page. */
  static async launch(url: string): Promise<FoundryBrowserClient> {
    const binary = findChrome();
    if (!binary) throw new Error('No Chrome or Chromium binary was found');

    const profileDir = fs.mkdtempSync(path.join(os.tmpdir(), 'relay-second-client-'));
    const child = spawn(binary, [
      '--headless=new',
      '--remote-debugging-port=0',
      `--user-data-dir=${profileDir}`,
      '--no-first-run',
      '--no-default-browser-check',
      '--disable-dev-shm-usage',
      '--disable-extensions',
      '--mute-audio',
      ...gpuFlags(),
      '--window-size=1280,800',
      'about:blank',
    ], { stdio: ['ignore', 'ignore', 'ignore'] });

    let socket: WebSocket | undefined;
    let launched: FoundryBrowserClient | undefined;
    try {
      const browserSocketUrl = await FoundryBrowserClient.devToolsUrl(profileDir, child);
      const browser = new WebSocket(browserSocketUrl);
      socket = browser;
      await new Promise<void>((resolve, reject) => {
        browser.once('open', () => resolve());
        browser.once('error', reject);
      });

      const client = new FoundryBrowserClient(child, browser, profileDir);
      launched = client;
      browser.on('message', raw => client.onMessage(raw));

      const { targetId } = await client.send('Target.createTarget', { url });
      const attached = await client.send('Target.attachToTarget', { targetId, flatten: true });
      client.sessionId = attached.sessionId;
      return client;
    } catch (error) {
      if (launched) {
        launched.dispose();
      } else {
        try { socket?.terminate(); } catch { /* already closed */ }
        try { child.kill('SIGKILL'); } catch { /* already exited */ }
        try { fs.rmSync(profileDir, { recursive: true, force: true }); } catch { /* best effort */ }
      }
      throw error;
    }
  }

  /** Read the DevTools endpoint Chrome writes into its profile directory. */
  private static async devToolsUrl(profileDir: string, child: ChildProcess): Promise<string> {
    const portFile = path.join(profileDir, 'DevToolsActivePort');
    const deadline = Date.now() + 30000;
    while (Date.now() < deadline) {
      if (child.exitCode !== null) throw new Error(`Chrome exited with code ${child.exitCode}`);
      try {
        const [port, route] = fs.readFileSync(portFile, 'utf8').split('\n');
        if (port && route) return `ws://127.0.0.1:${port.trim()}${route.trim()}`;
      } catch {
        // Not written yet.
      }
      await new Promise(r => setTimeout(r, 100));
    }
    throw new Error('Chrome did not report a DevTools port within 30s');
  }

  private onMessage(raw: WebSocket.RawData): void {
    let message: any;
    try {
      message = JSON.parse(raw.toString());
    } catch {
      return;
    }
    const waiting = this.pending.get(message.id);
    if (!waiting) return;
    this.pending.delete(message.id);
    if (message.error) waiting.reject(new Error(message.error.message ?? 'DevTools error'));
    else waiting.resolve(message.result);
  }

  private send(method: string, params: Record<string, unknown> = {}, useSession = false): Promise<any> {
    const id = this.nextId++;
    const payload: Record<string, unknown> = { id, method, params };
    if (useSession) payload.sessionId = this.sessionId;
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new Error(`DevTools call ${method} timed out`));
      }, 60000);
      this.pending.set(id, {
        resolve: value => { clearTimeout(timer); resolve(value); },
        reject: error => { clearTimeout(timer); reject(error); },
      });
      try {
        this.socket.send(JSON.stringify(payload));
      } catch (error) {
        this.pending.delete(id);
        clearTimeout(timer);
        reject(error as Error);
      }
    });
  }

  /**
   * Evaluate an expression in the page and return its value. An expression
   * that returns a promise is awaited. Throws with the page's own message when
   * the expression throws.
   */
  async evaluate<T = any>(expression: string): Promise<T> {
    const result = await this.send('Runtime.evaluate', {
      expression: `(async () => { ${expression} })()`,
      awaitPromise: true,
      returnByValue: true,
    }, true);
    if (result.exceptionDetails) {
      const detail = result.exceptionDetails.exception?.description
        ?? result.exceptionDetails.text
        ?? 'page evaluation failed';
      throw new Error(detail);
    }
    return result.result?.value as T;
  }

  /** Go to `url` in the same browser profile. Returns after the new document starts. */
  async navigate(url: string): Promise<void> {
    const result = await this.send('Page.navigate', { url }, true);
    if (result.errorText) throw new Error(`Could not open ${url}: ${result.errorText}`);
  }

  /** Poll `expression` until it returns true, or fail after `timeoutMs`. */
  async waitFor(expression: string, timeoutMs: number, what: string): Promise<void> {
    const deadline = Date.now() + timeoutMs;
    let last: unknown;
    while (Date.now() < deadline) {
      try {
        last = await this.evaluate(expression);
        if (last === true) return;
      } catch (error) {
        last = (error as Error).message;
      }
      await new Promise(r => setTimeout(r, 500));
    }
    throw new Error(`Timed out after ${timeoutMs}ms waiting for ${what} (last value: ${JSON.stringify(last)})`);
  }

  /** Close the page and the browser. */
  async close(): Promise<void> {
    try {
      await this.send('Browser.close');
    } catch {
      // Already gone.
    }
    this.dispose();
  }

  /** Stop the browser, delete its profile and fail every open DevTools call. */
  private dispose(): void {
    for (const [id, waiting] of this.pending) {
      this.pending.delete(id);
      waiting.reject(new Error('Browser closed'));
    }
    try { this.socket.close(); } catch { /* already closed */ }
    try { this.process.kill('SIGKILL'); } catch { /* already exited */ }
    try { fs.rmSync(this.profileDir, { recursive: true, force: true }); } catch { /* best effort */ }
  }
}

/** How a second client reports itself once it is in the world. */
export interface SecondClientIdentity {
  userId: string;
  userName: string;
  sceneId: string | null;
}

/**
 * Join the active world as `username` from the join page that the client is on,
 * and wait until the world is ready. It does not wait for the canvas, which a
 * world with no scene never draws.
 */
export async function joinWorld(
  client: FoundryBrowserClient,
  username: string,
  options: { secret?: string; beforeJoin?: (client: FoundryBrowserClient) => Promise<void> } = {}
): Promise<void> {
  // The join screen fills its user list from a socket reply, so wait for it.
  await client.waitFor(
    `return !!document.querySelector('select[name="userid"], input[name="userid"], input[name="userId"]')
      || (typeof game !== "undefined" && !!game.users && game.users.size > 0);`,
    60000,
    'the Foundry join screen'
  );

  // Resolve the user name to an id the way the Foundry client does: from the
  // dropdown up to 14.365, from game.users on 14.366 and later.
  const userId = await client.evaluate<string>(`
    const target = ${JSON.stringify(username)};
    const select = document.querySelector('select[name="userid"]');
    let users = select
      ? Array.from(select.options).filter(o => o.value).map(o => ({ name: o.textContent.trim(), id: o.value }))
      : [];
    if (!users.length && typeof game !== "undefined" && game.users) {
      users = Array.from(game.users).map(u => ({ name: u.name || "", id: u.id }));
    }
    const match = users.find(u => u.name === target)
      || users.find(u => u.name.toLowerCase() === target.toLowerCase());
    if (!match) throw new Error("User '" + target + "' is not on this Foundry server");
    return match.id;
  `);

  if (options.beforeJoin) await options.beforeJoin(client);

  // POST /join rather than submitting the form: the form drops an empty
  // password field, which a passwordless user needs to send.
  const joined = await client.evaluate<string>(`
    const response = await fetch('/join', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        action: 'join',
        userid: ${JSON.stringify(userId)},
        userId: ${JSON.stringify(userId)},
        password: ${JSON.stringify(options.secret ?? '')}
      })
    });
    const body = await response.json().catch(() => ({}));
    if (!response.ok || body.status !== 'success') {
      throw new Error('join refused: ' + (body.message || response.status));
    }
    setTimeout(() => { window.location.href = body.redirect || '/game'; }, 0);
    return 'ok';
  `);
  if (joined !== 'ok') throw new Error('The join request did not report success');

  await client.waitFor(`return typeof game !== "undefined" && game.ready === true;`, 120000, 'the world to load');
}

/**
 * Open a browser, join `world` as `username`, and wait until the world and its
 * canvas are ready. Returns null when the environment cannot supply a second
 * client, so the caller can record a skip instead of failing.
 */
export async function openSecondClient(options: {
  world: string;
  username: string;
  secret?: string;
  /** The Foundry major, for a run that has one server for each version. */
  version?: string;
  /**
   * Runs on the join page, before the browser joins the world. The page is
   * already on the Foundry origin, so this is where a caller seeds
   * localStorage: the REST API module reads its client-scope settings from
   * there when /game loads. Used by scripts/stagingClient.ts.
   */
  beforeJoin?: (client: FoundryBrowserClient) => Promise<void>;
}): Promise<{ client: FoundryBrowserClient; identity: SecondClientIdentity } | null> {
  const url = await resolveFoundryUrl(options.world, options.version);
  if (!url || !findChrome()) return null;

  const client = await FoundryBrowserClient.launch(url);
  try {
    await joinWorld(client, options.username, options);
    await client.waitFor(`return !!(canvas && canvas.ready);`, 120000, 'the canvas to draw');

    const identity = await client.evaluate<SecondClientIdentity>(`
      return { userId: game.user.id, userName: game.user.name, sceneId: canvas.scene?.id ?? null };
    `);
    return { client, identity };
  } catch (error) {
    await client.close();
    throw error;
  }
}

/** A second player: the world user, the browser page, and what it reports. */
export interface SecondPlayer {
  user: WorldUser;
  client: FoundryBrowserClient;
  identity: SecondClientIdentity;
}

/** The world that the configuration names for this Foundry version. */
export function configuredWorld(version: string): string {
  return process.env[`FOUNDRY_V${version}_WORLD`] || process.env.TEST_DEFAULT_WORLD || 'test-world';
}

/**
 * The Foundry URL for a second client, or null when the environment cannot
 * supply one (no Chrome, or no route to the server). With
 * TEST_EXPECT_SECOND_CLIENT=true it throws and does not return null.
 */
export async function secondClientUrl(version: string): Promise<string | null> {
  const world = configuredWorld(version);
  // A harness that supplies the second client says so. A missing part is then
  // a broken harness, and a skip would hide every two-client suite.
  const expected = process.env.TEST_EXPECT_SECOND_CLIENT === 'true';
  if (!findChrome()) {
    if (expected) {
      throw new Error('TEST_EXPECT_SECOND_CLIENT=true, but no Chrome or Chromium binary was found for the second client.');
    }
    return null;
  }
  const url = await resolveFoundryUrl(world, version);
  if (!url) {
    if (expected) {
      throw new Error(
        `TEST_EXPECT_SECOND_CLIENT=true, but no Foundry server for world "${world}" answers the test process. ` +
        `Check FOUNDRY_PUBLIC_URL_V${version}, FOUNDRY_PUBLIC_URL or FOUNDRY_HOST_PORT.`
      );
    }
    return null;
  }
  return url;
}

/**
 * Create a throwaway user and join the world as that user in a browser. The
 * user is a player unless `options.role` says otherwise (4 for a full GM).
 *
 * Returns null when the environment cannot supply a second client (no Chrome,
 * or no route to the Foundry server), so a caller can record a skip. Throws
 * when a second client is possible but does not reach the expected world, which
 * would otherwise let a suite assert against a Foundry container from another
 * project.
 */
export async function openPlayerClient(
  relayClientId: string,
  version: string,
  name: string,
  expectedSceneId: string,
  options: { role?: number } = {}
): Promise<SecondPlayer | null> {
  if (!(await secondClientUrl(version))) return null;

  const user = await createWorldUser(relayClientId, name, { role: options.role });
  let opened: { client: FoundryBrowserClient; identity: SecondClientIdentity } | null = null;
  try {
    opened = await openSecondClient({ world: configuredWorld(version), username: user.name, version });
  } catch (error) {
    await deleteWorldUser(relayClientId, user.id);
    throw error;
  }
  if (!opened) {
    await deleteWorldUser(relayClientId, user.id);
    return null;
  }

  if (opened.identity.sceneId !== expectedSceneId) {
    const seen = opened.identity.sceneId;
    await opened.client.close();
    await deleteWorldUser(relayClientId, user.id);
    throw new Error(
      `The second client landed on scene ${seen}, but the relay client views ${expectedSceneId}. ` +
      `It probably joined a different Foundry server — set FOUNDRY_PUBLIC_URL or FOUNDRY_HOST_PORT ` +
      `to name the one this run uses.`
    );
  }

  return { user, client: opened.client, identity: opened.identity };
}

/** Close a second player's browser and remove the user it created. */
export async function closePlayerClient(relayClientId: string, player: SecondPlayer | null): Promise<void> {
  if (!player) return;
  await player.client.close();
  // Foundry 14.366 and later keep a deleted user in the active list when its
  // socket is still open. The join page then throws for every later client.
  try {
    await until(
      () => execJs<boolean>(relayClientId, `return game.users.get(${js(player.user.id)})?.active === true;`),
      active => !active,
      15000
    );
  } catch {
    // The delete below is still the cleanup.
  }
  await deleteWorldUser(relayClientId, player.user.id);
}

/**
 * True when a second client is open. Otherwise records a skip for `testName`
 * and returns false.
 */
export function secondClientReady(player: SecondPlayer | null, suite: string, testName: string): player is SecondPlayer {
  if (player) return true;
  recordSkip(
    suite,
    testName,
    'no second Foundry client — set FOUNDRY_PUBLIC_URL or FOUNDRY_HOST_PORT, and install Chrome'
  );
  return false;
}

/** Poll `read` until `done` accepts its value, then return it. */
export async function until<T>(read: () => Promise<T>, done: (value: T) => boolean, timeoutMs: number): Promise<T> {
  const deadline = Date.now() + timeoutMs;
  let value = await read();
  while (Date.now() < deadline && !done(value)) {
    await new Promise(resolve => setTimeout(resolve, 500));
    value = await read();
  }
  return value;
}
