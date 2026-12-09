/**
 * Stripe helpers for the billing tests (tests/billing).
 *
 * The tests use no Stripe CLI and no Stripe package. This file has:
 *   - `signPayload`, which makes the `Stripe-Signature` header of a webhook.
 *   - `StripeTestClient`, a small client for the Stripe API. It accepts only a
 *     test-mode key.
 *   - `EventPump`, which reads the events of one customer from `GET /v1/events`
 *     and sends them to the relay webhook. The test is the event forwarder,
 *     thus the test controls the order of the deliveries. It can send an old
 *     event again, and it can send the events in reverse order.
 *
 * Each Stripe object that a test makes gets the metadata
 * `relay_billing_test=<runId>`. `StripeTestClient.cleanup` deletes the
 * customers and the test clocks.
 */
import crypto from 'crypto';

export const STRIPE_API_BASE = 'https://api.stripe.com/v1';

/** The metadata key on each Stripe object of a billing test run. */
export const RUN_METADATA_KEY = 'relay_billing_test';

/** The event types that the relay webhook handles. `GET /v1/events` accepts 20 types at most. */
export const RELAY_EVENT_TYPES = [
  'customer.subscription.created',
  'customer.subscription.updated',
  'customer.subscription.deleted',
  'customer.subscription.paused',
  'customer.subscription.resumed',
  'customer.subscription.trial_will_end',
  'invoice.paid',
  'invoice.payment_succeeded',
  'invoice.payment_failed',
];

/** True for a secret key or a restricted key of test mode. */
export function isStripeTestKey(key: string): boolean {
  return /^(sk|rk)_test_[A-Za-z0-9_]+$/.test(key);
}

/**
 * Makes the `Stripe-Signature` header for a webhook body. The signed text is
 * `<timestamp>.<body>`, and the scheme is `v1` (HMAC-SHA256, hex).
 */
export function signPayload(
  secret: string,
  body: string,
  timestamp: number = Math.floor(Date.now() / 1000)
): string {
  const mac = crypto.createHmac('sha256', secret).update(`${timestamp}.${body}`, 'utf8').digest('hex');
  return `t=${timestamp},v1=${mac}`;
}

/** Form encoding of the Stripe API: `a[b]=1`, `a[0]=x`. */
export function encodeForm(params: Record<string, unknown>): string {
  const pairs: string[] = [];
  const add = (key: string, value: unknown): void => {
    if (value === undefined || value === null) return;
    if (Array.isArray(value)) {
      value.forEach((item, index) => add(`${key}[${index}]`, item));
    } else if (typeof value === 'object') {
      for (const [k, v] of Object.entries(value as Record<string, unknown>)) add(`${key}[${k}]`, v);
    } else {
      pairs.push(`${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`);
    }
  };
  for (const [key, value] of Object.entries(params)) add(key, value);
  return pairs.join('&');
}

export class StripeApiError extends Error {
  constructor(
    public readonly status: number,
    public readonly code: string,
    message: string,
    public readonly request: string
  ) {
    super(`Stripe ${request} gave ${status}${code ? ` (${code})` : ''}: ${message}`);
  }
}

export interface StripeEvent {
  id: string;
  type: string;
  created: number;
  livemode: boolean;
  data: { object: Record<string, any> };
  [key: string]: any;
}

const sleep = (ms: number) => new Promise<void>(resolve => setTimeout(resolve, ms));

/** A poll with a time limit. It returns the first value that is not `undefined`. */
export async function pollUntil<T>(
  what: string,
  read: () => Promise<T | undefined>,
  timeoutMs = 60000,
  intervalMs = 1000
): Promise<T> {
  const deadline = Date.now() + timeoutMs;
  for (;;) {
    const value = await read();
    if (value !== undefined) return value;
    if (Date.now() >= deadline) throw new Error(`Timeout after ${timeoutMs} ms: ${what}`);
    await sleep(intervalMs);
  }
}

export class StripeTestClient {
  private readonly customers = new Set<string>();
  private readonly clocks = new Set<string>();

  constructor(private readonly key: string, public readonly runId: string) {
    // A live key must not reach the Stripe API from a test.
    if (!isStripeTestKey(key)) {
      throw new Error('The billing tests accept only a Stripe test key (sk_test_ or rk_test_).');
    }
  }

  get metadata(): Record<string, string> {
    return { [RUN_METADATA_KEY]: this.runId };
  }

  /**
   * One call to the Stripe API. A 429 and a lock timeout get a new try, because
   * Stripe limits the request rate on an object of a test clock.
   */
  async request<T = any>(method: 'GET' | 'POST' | 'DELETE', path: string, params: Record<string, unknown> = {}): Promise<T> {
    const form = encodeForm(params);
    let url = `${STRIPE_API_BASE}${path}`;
    if (method !== 'POST' && form) url += `?${form}`;
    for (let attempt = 0; ; attempt++) {
      const response = await fetch(url, {
        method,
        headers: {
          Authorization: `Bearer ${this.key}`,
          ...(method === 'POST' ? { 'Content-Type': 'application/x-www-form-urlencoded' } : {}),
        },
        body: method === 'POST' ? form : undefined,
        signal: AbortSignal.timeout(60000),
      });
      const body: any = await response.json().catch(() => ({}));
      if (response.ok) return body as T;
      const code = String(body?.error?.code ?? '');
      if ((response.status === 429 || code === 'lock_timeout') && attempt < 5) {
        await sleep(1000 * (attempt + 1));
        continue;
      }
      throw new StripeApiError(response.status, code, String(body?.error?.message ?? 'no message'), `${method} ${path}`);
    }
  }

  // --- Prices ----------------------------------------------------------------

  /**
   * Returns a monthly test price with the lookup key `relay_billing_test_monthly`.
   * It makes the price and its product when Stripe has none. Stripe cannot
   * delete a price, thus one price stays in the test account for all runs.
   */
  async ensurePrice(): Promise<string> {
    const lookupKey = 'relay_billing_test_monthly';
    const found = await this.request('GET', '/prices', { lookup_keys: [lookupKey], active: true, limit: 1 });
    if (found.data?.[0]?.id) return found.data[0].id;
    const price = await this.request('POST', '/prices', {
      currency: 'usd',
      unit_amount: 500,
      recurring: { interval: 'month' },
      lookup_key: lookupKey,
      product_data: { name: 'Relay billing test plan', metadata: { [RUN_METADATA_KEY]: 'shared' } },
      metadata: { [RUN_METADATA_KEY]: 'shared' },
    });
    return price.id;
  }

  // --- Test clocks -----------------------------------------------------------

  /** Makes a test clock that starts at the current time. */
  async createClock(name: string): Promise<{ id: string; frozen_time: number }> {
    const clock = await this.request('POST', '/test_helpers/test_clocks', {
      frozen_time: Math.floor(Date.now() / 1000),
      name: `relay-billing-test ${this.runId} ${name}`.slice(0, 100),
    });
    this.clocks.add(clock.id);
    return clock;
  }

  /** Advances a clock and waits until Stripe reports the status `ready`. */
  async advanceClock(clockId: string, frozenTime: number, timeoutMs = 180000): Promise<void> {
    await this.request('POST', `/test_helpers/test_clocks/${clockId}/advance`, { frozen_time: frozenTime });
    await pollUntil(`test clock ${clockId} is ready`, async () => {
      const clock = await this.request('GET', `/test_helpers/test_clocks/${clockId}`);
      if (clock.status === 'internal_failure') throw new Error(`Test clock ${clockId} has the status internal_failure`);
      return clock.status === 'ready' ? true : undefined;
    }, timeoutMs, 2000);
  }

  // --- Customers and cards ---------------------------------------------------

  /** Makes a customer. With `clockId` the customer is on that test clock. */
  async createCustomer(email: string, clockId?: string): Promise<{ id: string; created: number }> {
    const customer = await this.request('POST', '/customers', {
      email,
      test_clock: clockId,
      metadata: this.metadata,
    });
    // The delete of the clock also deletes a customer on the clock.
    if (!clockId) this.customers.add(customer.id);
    return customer;
  }

  /** Takes a customer that the relay made into the cleanup list, and adds the run metadata. */
  async adoptCustomer(customerId: string): Promise<{ id: string; created: number }> {
    this.customers.add(customerId);
    return this.request('POST', `/customers/${customerId}`, { metadata: this.metadata });
  }

  /**
   * Attaches a test card and makes it the default card for invoices.
   * `pm_card_visa` pays. `pm_card_chargeCustomerFail` attaches, and each
   * charge fails.
   */
  async setDefaultCard(customerId: string, testPaymentMethod: string): Promise<string> {
    const attached = await this.request('POST', `/payment_methods/${testPaymentMethod}/attach`, { customer: customerId });
    await this.request('POST', `/customers/${customerId}`, {
      invoice_settings: { default_payment_method: attached.id },
    });
    return attached.id;
  }

  // --- Subscriptions ---------------------------------------------------------

  async createSubscription(customerId: string, priceId: string, extra: Record<string, unknown> = {}): Promise<any> {
    return this.request('POST', '/subscriptions', {
      customer: customerId,
      items: [{ price: priceId }],
      metadata: this.metadata,
      ...extra,
    });
  }

  async getSubscription(id: string): Promise<any> {
    return this.request('GET', `/subscriptions/${id}`);
  }

  async updateSubscription(id: string, params: Record<string, unknown>): Promise<any> {
    return this.request('POST', `/subscriptions/${id}`, params);
  }

  /** Cancels a subscription immediately. */
  async cancelSubscription(id: string): Promise<any> {
    return this.request('DELETE', `/subscriptions/${id}`);
  }

  // --- Events ----------------------------------------------------------------

  /** Lists the events that the relay handles, from `since`. The oldest event comes first. */
  async listEvents(since: number): Promise<StripeEvent[]> {
    const events: StripeEvent[] = [];
    let startingAfter: string | undefined;
    for (let page = 0; page < 20; page++) {
      const list = await this.request('GET', '/events', {
        limit: 100,
        created: { gte: since },
        types: RELAY_EVENT_TYPES,
        starting_after: startingAfter,
      });
      events.push(...(list.data as StripeEvent[]));
      if (!list.has_more || list.data.length === 0) break;
      startingAfter = list.data[list.data.length - 1].id;
    }
    // Stripe gives the newest event first. The sort is stable, thus events of
    // the same second keep the order of their creation.
    return events.reverse().sort((a, b) => a.created - b.created);
  }

  // --- Cleanup ---------------------------------------------------------------

  /**
   * Deletes the test clocks and the customers of this client. The delete of a
   * clock deletes its customers and cancels their subscriptions. The delete
   * of a customer cancels its subscriptions. It returns the failures.
   */
  async cleanup(): Promise<string[]> {
    const failures: string[] = [];
    for (const id of this.clocks) {
      await this.request('DELETE', `/test_helpers/test_clocks/${id}`).catch(e => failures.push(String(e.message)));
    }
    for (const id of this.customers) {
      await this.request('DELETE', `/customers/${id}`).catch(e => failures.push(String(e.message)));
    }
    this.clocks.clear();
    this.customers.clear();
    return failures;
  }
}

/** The end of the current period. API versions from 2025-03-31 have it on the item. */
export function periodEndOf(subscription: any): number {
  return subscription.current_period_end ?? subscription.items?.data?.[0]?.current_period_end;
}

/** The customer ID of a subscription event or an invoice event. */
export function customerOfEvent(event: StripeEvent): string {
  const customer = event.data?.object?.customer;
  if (typeof customer === 'string') return customer;
  return customer?.id ?? '';
}

export interface Delivery {
  event: StripeEvent;
  status: number;
  body: string;
}

export interface WebhookTarget {
  /** The full URL of the relay webhook. */
  url: string;
  /** The value of STRIPE_WEBHOOK_SECRET of the relay. */
  secret: string;
}

/**
 * Sends one event to the relay webhook, with a valid signature. The body is
 * the JSON text of the event. `options` can replace the secret or the
 * timestamp to make a signature that the relay must refuse.
 */
export async function deliver(
  target: WebhookTarget,
  event: Record<string, any> | string,
  options: { secret?: string; timestamp?: number; signature?: string | null } = {}
): Promise<{ status: number; body: string }> {
  const body = typeof event === 'string' ? event : JSON.stringify(event);
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  if (options.signature !== null) {
    headers['Stripe-Signature'] = options.signature ?? signPayload(options.secret ?? target.secret, body, options.timestamp);
  }
  const response = await fetch(target.url, { method: 'POST', headers, body, signal: AbortSignal.timeout(60000) });
  return { status: response.status, body: await response.text() };
}

/**
 * The event forwarder of one customer.
 *
 * `collect` reads the new events from Stripe and keeps them. `pumpEvents`
 * also delivers each new event, in the order of creation. `events` keeps each
 * event, thus a test can call `deliver` with an old event again, or deliver
 * the events in a different order.
 */
export class EventPump {
  /** Each event of the customer that Stripe gave, the oldest first. */
  readonly events: StripeEvent[] = [];
  /** Each delivery, in the order of the deliveries. */
  readonly deliveries: Delivery[] = [];
  private readonly known = new Set<string>();
  private readonly since: number;

  constructor(
    private readonly stripe: StripeTestClient,
    private readonly target: WebhookTarget,
    private readonly customerId: string,
    since: number
  ) {
    // The clocks of Stripe and of this machine can differ.
    this.since = Math.min(since, Math.floor(Date.now() / 1000)) - 300;
  }

  /** Reads the events from Stripe one time. It returns those that are new. */
  async fetchNew(): Promise<StripeEvent[]> {
    const fresh = (await this.stripe.listEvents(this.since))
      .filter(event => customerOfEvent(event) === this.customerId && !this.known.has(event.id));
    for (const event of fresh) {
      this.known.add(event.id);
      this.events.push(event);
    }
    return fresh;
  }

  /** Delivers one event and records the result. */
  async deliver(event: StripeEvent): Promise<Delivery> {
    const result = await deliver(this.target, event);
    const delivery = { event, ...result };
    this.deliveries.push(delivery);
    return delivery;
  }

  /**
   * Polls Stripe until `until` is true for the kept events, and then until two
   * polls in sequence give no new event. With `forward`, it delivers each new
   * event and fails when the relay does not answer 200.
   */
  private async run(forward: boolean, until: ((events: StripeEvent[]) => boolean) | undefined, timeoutMs: number): Promise<StripeEvent[]> {
    const deadline = Date.now() + timeoutMs;
    const added: StripeEvent[] = [];
    let quietPolls = 0;
    for (;;) {
      const fresh = await this.fetchNew();
      for (const event of fresh) {
        added.push(event);
        if (!forward) continue;
        const delivery = await this.deliver(event);
        if (delivery.status !== 200) {
          throw new Error(`The relay answered ${delivery.status} for ${event.type} (${event.id}): ${delivery.body.slice(0, 300)}`);
        }
      }
      const satisfied = !until || until(this.events);
      quietPolls = fresh.length === 0 && satisfied ? quietPolls + 1 : 0;
      if (quietPolls >= 2) return added;
      if (Date.now() >= deadline) {
        throw new Error(
          `Timeout after ${timeoutMs} ms: the events of ${this.customerId} did not reach the expected state. ` +
          `Seen: ${this.events.map(e => e.type).join(', ') || 'none'}`
        );
      }
      await sleep(1500);
    }
  }

  /** Delivers each new event of the customer, in the order of creation, until no new one arrives. */
  pumpEvents(until?: (events: StripeEvent[]) => boolean, timeoutMs = 90000): Promise<StripeEvent[]> {
    return this.run(true, until, timeoutMs);
  }

  /** Reads and keeps the new events, and delivers none. */
  collect(until?: (events: StripeEvent[]) => boolean, timeoutMs = 90000): Promise<StripeEvent[]> {
    return this.run(false, until, timeoutMs);
  }
}

/** A condition for `pumpEvents`: the kept events include each of `types`. */
export function sawTypes(...types: string[]): (events: StripeEvent[]) => boolean {
  return events => types.every(type => events.some(event => event.type === type));
}
