/**
 * Stops, makes and starts worlds on a Foundry server through its admin routes.
 *
 * A server runs one world at a time, thus `launch` takes the server away from
 * every client of the world before it. Only a suite that runs after all others
 * can use this, and only on a server that a harness owns: see
 * `world-switch.test.ts`.
 */

import { until } from './foundryBrowser';

/** Foundry gives no signal for the end of a world shutdown. */
const CLOSE_MS = 5000;

interface FoundryStatus {
  active: boolean;
  version: string;
  world?: string;
  system?: string;
}

export class FoundryAdmin {
  private readonly cookies = new Map<string, string>();

  constructor(private readonly url: string, private readonly adminKey: string) {}

  async status(): Promise<FoundryStatus | null> {
    try {
      const response = await fetch(`${this.url}/api/status`, { signal: AbortSignal.timeout(5000) });
      return response.ok ? (await response.json()) as FoundryStatus : null;
    } catch {
      return null;
    }
  }

  /** The status, after more than one attempt. No answer is an error and never means "no active world". */
  async requireStatus(): Promise<FoundryStatus> {
    const status = await until(() => this.status(), s => s !== null, 30000);
    if (!status) throw new Error(`Foundry at ${this.url} does not answer /api/status`);
    return status;
  }

  private async major(): Promise<number> {
    return Number((await this.requireStatus()).version.split('.')[0]);
  }

  private async post(route: string, body: Record<string, unknown>): Promise<any> {
    const response = await fetch(`${this.url}${route}`, {
      method: 'POST',
      redirect: 'manual',
      // Foundry 14.371 refuses a POST from a different origin.
      headers: { 'Content-Type': 'application/json', Origin: this.url, Cookie: [...this.cookies].map(c => c.join('=')).join('; ') },
      body: JSON.stringify({ ...body, adminPassword: this.adminKey }),
      signal: AbortSignal.timeout(60000),
    });
    // One reply can set the session cookie two times. The last one is valid.
    for (const cookie of response.headers.getSetCookie()) {
      const [name, value] = cookie.split(';')[0].split(/=(.*)/);
      this.cookies.set(name, value);
    }
    const text = await response.text();
    let data: any = null;
    try { data = JSON.parse(text); } catch { /* A redirect has no JSON. */ }
    if (response.status >= 400 || data?.error) {
      throw new Error(`Foundry refused ${route} ${body.action}: ${response.status} ${data?.error ?? text.slice(0, 200)}`);
    }
    return data;
  }

  private async waitForStatus(done: (s: FoundryStatus | null) => boolean, what: string): Promise<void> {
    const last = await until(() => this.status(), done, 120000);
    if (!done(last)) throw new Error(`Foundry did not reach "${what}" (last status: ${JSON.stringify(last)})`);
  }

  /** Stop the active world, when there is one. */
  async shutdown(): Promise<void> {
    if (!(await this.requireStatus()).active) return;
    const older = () => this.post('/join', { action: 'shutdown' });
    if (await this.major() >= 14) {
      // A late v14 build moved this action to /setup. An earlier one refuses it there.
      await this.post('/setup', { action: 'worldShutdown' }).catch(older);
    } else {
      await older();
    }
    await this.waitForStatus(s => s?.active === false, 'no active world');
    // Foundry reports no active world while it still closes the databases. A
    // world that starts in that time gets "Database is not open" and stops.
    await new Promise(resolve => setTimeout(resolve, CLOSE_MS));
  }

  /** Make a world. No world can be active. Foundry gives it a GM with no password. */
  async create(id: string, system: string): Promise<void> {
    // Foundry v14 moved this action out of /setup.
    await this.post(await this.major() >= 14 ? '/create' : '/setup', { action: 'createWorld', id, title: id, system });
  }

  /** Stop the active world and start this one. */
  async launch(id: string): Promise<void> {
    await this.shutdown();
    await this.post('/setup', { action: 'launchWorld', world: id });
    await this.waitForStatus(s => s?.active === true && s.world === id, `world ${id} active`);
  }

  /** Delete a world. No world can be active. */
  async remove(id: string): Promise<void> {
    await this.post('/setup', { action: 'uninstallPackage', type: 'world', id });
  }
}
