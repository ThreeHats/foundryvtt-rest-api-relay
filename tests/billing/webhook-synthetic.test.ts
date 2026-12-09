/**
 * @description Billing tests, Group A: the Stripe webhook and the status route
 * with events that the test signs. This group needs no Stripe account. It
 * passes when the relay has the key `sk_test_dummy`.
 * @endpoints POST /api/webhooks/stripe, GET /api/subscriptions/status
 */
import http from 'http';
import { test, expect, beforeAll } from '@jest/globals';
import { deliver, signPayload } from '../helpers/stripeTest';
import {
  billing,
  webhookTarget,
  describeBilling,
  registerBillingAccount,
  subscriptionStatus,
  linkStripeCustomer,
  readAccountRow,
  relayLog,
  waitForLogLine,
  recentAlerts,
  syntheticEvent,
  deliverSynthetic,
  BillingAccount,
} from '../helpers/billingRelay';

const isDummy = billing.mode === 'dummy';
const describeA = describeBilling(
  billing.mode !== 'restricted',
  'Group A: signed synthetic events',
  'This start of the stack is for Group C only.'
);

/** A test that is correct only when Stripe refuses the key of the relay. */
const testWithDummyKey = isDummy ? test : test.skip;

/** A customer ID that Stripe does not have. An account of this run can have it. */
const fakeCustomer = `cus_billingtest${billing.runId}${process.pid}`;
const fakeSubscription = `sub_billingtest${billing.runId}${process.pid}`;

describeA('Group A: signed synthetic events', () => {
  let fresh: BillingAccount;
  let linked: BillingAccount;

  beforeAll(async () => {
    fresh = await registerBillingAccount();
    linked = await registerBillingAccount();
    linkStripeCustomer(linked, fakeCustomer);
  });

  /** The row of the linked account must stay as a new account has it. */
  function expectLinkedAccountUnchanged(): void {
    expect(readAccountRow(linked)).toEqual({
      stripeCustomerId: fakeCustomer,
      subscriptionStatus: 'free',
      subscriptionId: null,
      subscriptionEndsAt: null,
    });
  }

  // These two tests are first: no test before them sends a subscription event,
  // thus the log line and the alert come from the check at the start.
  testWithDummyKey('the start check logs the key fault when Stripe refuses the key', async () => {
    const line = await waitForLogLine(['Stripe refused STRIPE_SECRET_KEY', 'fault=key', 'httpStatus=401']);
    expect(line).toContain('No subscription change reaches the accounts');
  });

  testWithDummyKey('the start check fires the alert stripe_config_fault', async () => {
    const alerts = await recentAlerts();
    const fault = alerts.find(alert => alert.type === 'stripe_config_fault');
    expect(fault).toBeDefined();
    expect(fault?.severity).toBe('critical');
  });

  test('a new account has the status free', async () => {
    expect(await subscriptionStatus(fresh)).toBe('free');
  });

  test('the status route refuses a request with no session', async () => {
    const response = await fetch(`${billing.baseUrl}/api/subscriptions/status`);
    expect(response.status).toBe(401);
  });

  test('an event with no signature header gets 400', async () => {
    const event = syntheticEvent('customer.subscription.updated', { id: fakeSubscription, customer: fakeCustomer });
    const result = await deliver(webhookTarget, event, { signature: null });
    expect(result.status).toBe(400);
    expectLinkedAccountUnchanged();
  });

  test('an event with a signature from a different secret gets 400', async () => {
    const event = syntheticEvent('customer.subscription.updated', { id: fakeSubscription, customer: fakeCustomer });
    const result = await deliver(webhookTarget, event, { secret: 'whsec_not_the_secret_of_the_relay' });
    expect(result.status).toBe(400);
    expect(result.body).toContain('Webhook Error');
    expectLinkedAccountUnchanged();
  });

  test('a body that changed after the signature gets 400', async () => {
    const event = syntheticEvent('customer.subscription.updated', { id: fakeSubscription, customer: fakeCustomer });
    const signature = signPayload(billing.webhookSecret, JSON.stringify(event));
    const result = await deliver(webhookTarget, { ...event, livemode: true }, { signature });
    expect(result.status).toBe(400);
  });

  test('a signature older than 300 seconds gets 400', async () => {
    const event = syntheticEvent('customer.subscription.updated', { id: fakeSubscription, customer: fakeCustomer });
    const old = Math.floor(Date.now() / 1000) - 600;
    const result = await deliver(webhookTarget, event, { timestamp: old });
    expect(result.status).toBe(400);
    expectLinkedAccountUnchanged();
  });

  test('a signature of 200 seconds ago is in the tolerance', async () => {
    // The event type is one that the relay does not handle, thus the answer
    // shows only the result of the signature check.
    const event = syntheticEvent('charge.succeeded', { id: 'ch_billingtest', customer: fakeCustomer });
    const recent = Math.floor(Date.now() / 1000) - 200;
    const result = await deliver(webhookTarget, event, { timestamp: recent });
    expect(result.status).toBe(200);
  });

  test('a signed event of a type that the relay does not handle gets 200', async () => {
    const result = await deliverSynthetic(
      syntheticEvent('checkout.session.completed', { id: 'cs_test_billingtest', customer: fakeCustomer })
    );
    expect(result.status).toBe(200);
    expectLinkedAccountUnchanged();
  });

  test('a signed invoice event with no subscription gets 200 and changes nothing', async () => {
    // The relay reads the Stripe API only for an invoice of a subscription.
    const result = await deliverSynthetic(
      syntheticEvent('invoice.paid', { id: 'in_billingtest', customer: 'cus_billingtestUnknown' })
    );
    expect(result.status).toBe(200);
    expect(await subscriptionStatus(fresh)).toBe('free');
    expectLinkedAccountUnchanged();
  });

  test('a signed subscription event with no subscription ID gets 200 and changes nothing', async () => {
    // A retry sends the same bytes, thus the relay answers 200.
    const result = await deliverSynthetic(syntheticEvent('customer.subscription.updated', { customer: fakeCustomer }));
    expect(result.status).toBe(200);
    expectLinkedAccountUnchanged();
  });

  test.each(['customer.subscription.updated', 'customer.subscription.deleted'])(
    'a signed %s event with livemode true gets 500 and changes nothing',
    async type => {
      const event = syntheticEvent(type, { id: fakeSubscription, customer: fakeCustomer, status: 'active' }, { livemode: true });
      const result = await deliverSynthetic(event);
      expect(result.status).toBe(500);
      expectLinkedAccountUnchanged();
      const line = await waitForLogLine(['fault=livemode', event.id]);
      expect(line).toContain('different modes');
    }
  );

  test('a signed invoice event with livemode true gets 500 and changes nothing', async () => {
    const event = syntheticEvent('invoice.paid', { id: 'in_billingtest', customer: fakeCustomer, subscription: fakeSubscription }, { livemode: true });
    const result = await deliverSynthetic(event);
    expect(result.status).toBe(500);
    expectLinkedAccountUnchanged();
  });

  test('an event of a type that the relay does not handle gets 200 with livemode true', async () => {
    // The mode check is only for the events that read the Stripe API.
    const result = await deliverSynthetic(syntheticEvent('charge.succeeded', { id: 'ch_billingtest' }, { livemode: true }));
    expect(result.status).toBe(200);
  });

  testWithDummyKey('a signed subscription event gets 500 while Stripe refuses the key', async () => {
    const event = syntheticEvent('customer.subscription.updated', { id: fakeSubscription, customer: fakeCustomer, status: 'active' });
    const result = await deliverSynthetic(event);
    expect(result.status).toBe(500);
    expectLinkedAccountUnchanged();
    const line = await waitForLogLine(['Failed to process the Stripe event', event.id]);
    expect(line).toContain(fakeSubscription);
  });

  testWithDummyKey('a signed deleted event does not cancel while Stripe refuses the key', async () => {
    // Only a 404 from Stripe makes the deleted event a cancel. A 401 does not.
    const event = syntheticEvent('customer.subscription.deleted', { id: fakeSubscription, customer: fakeCustomer, status: 'canceled' });
    const result = await deliverSynthetic(event);
    expect(result.status).toBe(500);
    expectLinkedAccountUnchanged();
  });

  test('a request that declares a body over the JSON limit gets 413', async () => {
    // The relay refuses on the Content-Length header. The test sends the
    // header and no body, thus it does not send megabytes.
    // docker-compose.billing.yml sets MAX_JSON_BODY_SIZE_MB=1.
    const limitBytes = 1024 * 1024;
    const url = new URL(webhookTarget.url);
    const response = await new Promise<{ status: number; body: string }>((resolve, reject) => {
      const request = http.request({
        host: url.hostname,
        port: url.port,
        path: url.pathname,
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Content-Length': String(limitBytes + 1),
          'Stripe-Signature': signPayload(billing.webhookSecret, '{}'),
        },
      }, res => {
        let body = '';
        res.on('data', chunk => { body += chunk; });
        res.on('end', () => { resolve({ status: res.statusCode ?? 0, body }); request.destroy(); });
      });
      request.on('error', reject);
      request.setTimeout(30000, () => request.destroy(new Error('No answer in 30 s')));
      request.flushHeaders();
    });
    expect(response.status).toBe(413);
    expect(response.body).toContain('Request body too large');
  });

  test('a small body passes the limit and reaches the signature check', async () => {
    // This shows that 413 above comes from the limit, not from the route.
    const result = await deliver(webhookTarget, '{}', { secret: 'whsec_not_the_secret_of_the_relay' });
    expect(result.status).toBe(400);
  });

  test('the relay log has no webhook secret and no Stripe key', () => {
    const log = relayLog();
    expect(log).not.toContain(billing.webhookSecret);
    if (!isDummy) expect(log).not.toContain(billing.stripeKey);
  });
});
