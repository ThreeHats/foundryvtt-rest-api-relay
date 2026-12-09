/**
 * @description Billing tests, Group B: the life of real test-mode
 * subscriptions. The test makes each subscription with the Stripe API, reads
 * the events from `GET /v1/events`, and delivers them to the relay webhook.
 * This group needs a Stripe test key.
 * @endpoints POST /api/webhooks/stripe, GET /api/subscriptions/status,
 * POST /api/subscriptions/create-checkout-session
 */
import { test, expect, beforeAll, afterAll, describe } from '@jest/globals';
import { StripeTestClient, EventPump, StripeEvent, periodEndOf, sawTypes } from '../helpers/stripeTest';
import {
  billing,
  webhookTarget,
  describeBilling,
  registerBillingAccount,
  subscriptionStatus,
  createCheckoutSession,
  linkStripeCustomer,
  readAccountRow,
  waitForLogLine,
  syntheticEvent,
  deliverSynthetic,
  BillingAccount,
} from '../helpers/billingRelay';

const describeB = describeBilling(
  billing.mode === 'full',
  'Group B: real test-mode subscriptions',
  billing.mode === 'dummy'
    ? 'STRIPE_TEST_SECRET_KEY is not set. The relay has the key sk_test_dummy, which Stripe refuses.'
    : 'This start of the stack is for Group C only.'
);

const HOUR = 3600;
const CLOCK_TEST_TIMEOUT = 420000;

interface Linked {
  account: BillingAccount;
  customerId: string;
  pump: EventPump;
}

describeB('Group B: real test-mode subscriptions', () => {
  let stripe: StripeTestClient;

  beforeAll(() => {
    stripe = new StripeTestClient(billing.stripeKey, billing.runId);
    expect(billing.priceId).toMatch(/^price_/);
  });

  afterAll(async () => {
    // This runs also when a test fails. It deletes each customer and each
    // test clock of this run.
    const failures = stripe ? await stripe.cleanup() : [];
    expect(failures).toEqual([]);
  }, 120000);

  /**
   * The normal path: the checkout route of the relay makes the Stripe
   * customer. The test does not open the checkout page, because that needs a
   * browser.
   */
  async function linkByCheckout(): Promise<Linked> {
    const account = await registerBillingAccount();
    const checkout = await createCheckoutSession(account);
    expect(checkout.status).toBe(200);
    expect(checkout.data.url).toMatch(/^https:\/\/checkout\.stripe\.com\//);
    const customerId = readAccountRow(account).stripeCustomerId;
    expect(customerId).toMatch(/^cus_/);
    const customer = await stripe.adoptCustomer(customerId as string);
    return { account, customerId: customer.id, pump: new EventPump(stripe, webhookTarget, customer.id, customer.created) };
  }

  /** A customer on a test clock. The link uses the database seam (see linkStripeCustomer). */
  async function linkOnClock(clockId: string): Promise<Linked> {
    const account = await registerBillingAccount();
    const customer = await stripe.createCustomer(account.email, clockId);
    linkStripeCustomer(account, customer.id);
    return { account, customerId: customer.id, pump: new EventPump(stripe, webhookTarget, customer.id, customer.created) };
  }

  const eventOf = (type: string, subscriptionId: string) => (events: StripeEvent[]) =>
    events.some(event => event.type === type && event.data.object.id === subscriptionId);

  /** Advances the clock by one more hour, three times at most, while the subscription has `status`. */
  async function advanceWhileStatus(clockId: string, from: number, subscriptionId: string, status: string): Promise<any> {
    let time = from;
    let subscription = await stripe.getSubscription(subscriptionId);
    for (let extra = 0; extra < 3 && subscription.status === status; extra++) {
      time += HOUR;
      await stripe.advanceClock(clockId, time);
      subscription = await stripe.getSubscription(subscriptionId);
    }
    return subscription;
  }

  // ---------------------------------------------------------------------------
  describe('one subscription: active, paused collection, cancel, old events', () => {
    let linked: Linked;
    let subscription: any;

    test('a new subscription makes the account active', async () => {
      linked = await linkByCheckout();
      expect(await subscriptionStatus(linked.account)).toBe('free');

      await stripe.setDefaultCard(linked.customerId, 'pm_card_visa');
      subscription = await stripe.createSubscription(linked.customerId, billing.priceId);
      expect(subscription.status).toBe('active');

      await linked.pump.pumpEvents(sawTypes('customer.subscription.created', 'invoice.paid'));
      expect(await subscriptionStatus(linked.account)).toBe('active');
      const row = readAccountRow(linked.account);
      expect(row.subscriptionId).toBe(subscription.id);
      expect(row.subscriptionEndsAt).toBe(periodEndOf(subscription));
    });

    test('a checkout request for an active account gets 409', async () => {
      const checkout = await createCheckoutSession(linked.account);
      expect(checkout.status).toBe(409);
      expect(checkout.data.error).toContain('active subscription');
    });

    test('pause_collection does not change the status: the account stays active', async () => {
      // pause_collection stops the payment of invoices. It is not the Stripe
      // status `paused`.
      const paused = await stripe.updateSubscription(subscription.id, { pause_collection: { behavior: 'void' } });
      expect(paused.status).toBe('active');
      await linked.pump.pumpEvents(events => events.some(event =>
        event.type === 'customer.subscription.updated' && event.data.object.pause_collection));
      expect(await subscriptionStatus(linked.account)).toBe('active');
      await stripe.updateSubscription(subscription.id, { pause_collection: '' });
      await linked.pump.pumpEvents();
      expect(await subscriptionStatus(linked.account)).toBe('active');
    });

    test('an immediate cancel makes the account cancelled', async () => {
      const cancelled = await stripe.cancelSubscription(subscription.id);
      expect(cancelled.status).toBe('canceled');
      await linked.pump.pumpEvents(sawTypes('customer.subscription.deleted'));
      expect(await subscriptionStatus(linked.account)).toBe('canceled');
      const row = readAccountRow(linked.account);
      expect(row.subscriptionId).toBe(subscription.id);
      expect(row.subscriptionEndsAt).toBe(cancelled.ended_at);
    });

    test('an old event that comes again after the cancel does not put the status back', async () => {
      const before = readAccountRow(linked.account);
      const old = linked.pump.events.filter(event =>
        event.type === 'customer.subscription.created' || event.type === 'invoice.paid');
      expect(old.length).toBeGreaterThanOrEqual(2);
      for (const event of old) {
        const delivery = await linked.pump.deliver(event);
        expect(delivery.status).toBe(200);
      }
      expect(await subscriptionStatus(linked.account)).toBe('canceled');
      expect(readAccountRow(linked.account)).toEqual(before);
    });

    test('a checkout request for a cancelled account gets a new session', async () => {
      const checkout = await createCheckoutSession(linked.account);
      expect(checkout.status).toBe(200);
      // The relay must keep the customer that the account has.
      expect(readAccountRow(linked.account).stripeCustomerId).toBe(linked.customerId);
    });
  });

  // ---------------------------------------------------------------------------
  describe('the order of the deliveries', () => {
    async function subscribedAndCancelled(): Promise<{ linked: Linked; subscriptionId: string }> {
      const linked = await linkByCheckout();
      await stripe.setDefaultCard(linked.customerId, 'pm_card_visa');
      const subscription = await stripe.createSubscription(linked.customerId, billing.priceId);
      await stripe.cancelSubscription(subscription.id);
      // The pump keeps the events and delivers none.
      await linked.pump.collect(sawTypes('customer.subscription.created', 'invoice.paid', 'customer.subscription.deleted'));
      return { linked, subscriptionId: subscription.id };
    }

    test('events in reverse order give the correct last state', async () => {
      const { linked, subscriptionId } = await subscribedAndCancelled();
      const reversed = [...linked.pump.events].reverse();
      expect(reversed[reversed.length - 1].created).toBeLessThanOrEqual(reversed[0].created);
      for (const event of reversed) {
        const delivery = await linked.pump.deliver(event);
        expect(delivery.status).toBe(200);
      }
      expect(await subscriptionStatus(linked.account)).toBe('canceled');
      expect(readAccountRow(linked.account).subscriptionId).toBe(subscriptionId);
    });

    test('the deleted event alone makes the account cancelled', async () => {
      const { linked, subscriptionId } = await subscribedAndCancelled();
      const deleted = linked.pump.events.find(event => event.type === 'customer.subscription.deleted') as StripeEvent;
      const delivery = await linked.pump.deliver(deleted);
      expect(delivery.status).toBe(200);
      expect(await subscriptionStatus(linked.account)).toBe('canceled');
      expect(readAccountRow(linked.account).subscriptionId).toBe(subscriptionId);
    });
  });

  // ---------------------------------------------------------------------------
  describe('events that name no usable subscription or account', () => {
    test('an event for a customer that no account has gets 200', async () => {
      const customer = await stripe.createCustomer(`billing-${billing.runId}-noaccount@example.com`);
      await stripe.setDefaultCard(customer.id, 'pm_card_visa');
      await stripe.createSubscription(customer.id, billing.priceId);
      const pump = new EventPump(stripe, webhookTarget, customer.id, customer.created);
      // pumpEvents fails when the relay does not answer 200.
      const delivered = await pump.pumpEvents(sawTypes('customer.subscription.created', 'invoice.paid'));
      expect(delivered.length).toBeGreaterThanOrEqual(2);
      const line = await waitForLogLine(['no account has this customer', customer.id]);
      expect(line).toContain('Ignoring Stripe event');
    });

    test('an updated event for a subscription that Stripe does not have gets 500 and changes nothing', async () => {
      const linked = await linkByCheckout();
      const missing = `sub_billingtestmissing${billing.runId}a`;
      const event = syntheticEvent('customer.subscription.updated', { id: missing, customer: linked.customerId, status: 'canceled' });
      const result = await deliverSynthetic(event);
      expect(result.status).toBe(500);
      expect(await subscriptionStatus(linked.account)).toBe('free');
      expect(readAccountRow(linked.account).subscriptionId).toBeNull();
      await waitForLogLine(['fault=subscription_missing', event.id]);
    });

    // The account tracks no subscription, thus the event is not about it.
    test('a deleted event for a subscription that Stripe does not have and the account does not track changes nothing', async () => {
      const linked = await linkByCheckout();
      const missing = `sub_billingtestmissing${billing.runId}b`;
      const result = await deliverSynthetic(
        syntheticEvent('customer.subscription.deleted', { id: missing, customer: linked.customerId, status: 'canceled' })
      );
      expect(result.status).toBe(200);
      expect(await subscriptionStatus(linked.account)).toBe('free');
      expect(readAccountRow(linked.account).subscriptionId).toBeNull();
    });
  });

  // ---------------------------------------------------------------------------
  describe('two subscriptions of one customer', () => {
    let linked: Linked;
    let first: any;
    let second: any;

    test('a second subscription does not replace the active one that the account tracks', async () => {
      linked = await linkByCheckout();
      await stripe.setDefaultCard(linked.customerId, 'pm_card_visa');
      first = await stripe.createSubscription(linked.customerId, billing.priceId);
      await linked.pump.pumpEvents(eventOf('customer.subscription.created', first.id));
      expect(readAccountRow(linked.account).subscriptionId).toBe(first.id);

      second = await stripe.createSubscription(linked.customerId, billing.priceId);
      expect(second.status).toBe('active');
      await linked.pump.pumpEvents(eventOf('customer.subscription.created', second.id));
      expect(await subscriptionStatus(linked.account)).toBe('active');
      expect(readAccountRow(linked.account).subscriptionId).toBe(first.id);
    });

    test('when the tracked subscription ends, the account takes the other one', async () => {
      await stripe.cancelSubscription(first.id);
      await linked.pump.pumpEvents(eventOf('customer.subscription.deleted', first.id));
      expect(await subscriptionStatus(linked.account)).toBe('active');
      const row = readAccountRow(linked.account);
      expect(row.subscriptionId).toBe(second.id);
      expect(row.subscriptionEndsAt).toBe(periodEndOf(second));
    });

    test('the deleted event of the old subscription cannot take the paid one away', async () => {
      const deleted = linked.pump.events.find(event =>
        event.type === 'customer.subscription.deleted' && event.data.object.id === first.id) as StripeEvent;
      const delivery = await linked.pump.deliver(deleted);
      expect(delivery.status).toBe(200);
      expect(await subscriptionStatus(linked.account)).toBe('active');
      expect(readAccountRow(linked.account).subscriptionId).toBe(second.id);
    });

    test('when the last subscription ends, the account is cancelled', async () => {
      await stripe.cancelSubscription(second.id);
      await linked.pump.pumpEvents(eventOf('customer.subscription.deleted', second.id));
      expect(await subscriptionStatus(linked.account)).toBe('canceled');
    });
  });

  // ---------------------------------------------------------------------------
  describe('test clock: a failed payment at the renewal', () => {
    test('the account loses paid access when the renewal payment fails', async () => {
      const clock = await stripe.createClock('renewal failure');
      const linked = await linkOnClock(clock.id);
      await stripe.setDefaultCard(linked.customerId, 'pm_card_visa');
      const subscription = await stripe.createSubscription(linked.customerId, billing.priceId);
      expect(subscription.status).toBe('active');
      await linked.pump.pumpEvents(sawTypes('customer.subscription.created', 'invoice.paid'));
      expect(await subscriptionStatus(linked.account)).toBe('active');

      // This card attaches, and each charge fails.
      await stripe.setDefaultCard(linked.customerId, 'pm_card_chargeCustomerFail');

      // Stripe makes the renewal invoice at the end of the period, and tries
      // the payment approximately one hour later.
      const target = periodEndOf(subscription) + 2 * HOUR;
      await stripe.advanceClock(clock.id, target);
      const after = await advanceWhileStatus(clock.id, target, subscription.id, 'active');
      expect(['past_due', 'unpaid', 'canceled']).toContain(after.status);

      await linked.pump.pumpEvents(sawTypes('invoice.payment_failed'));
      const status = await subscriptionStatus(linked.account);
      expect(status).not.toBe('active');
      expect(status).toBe((await stripe.getSubscription(subscription.id)).status);
    }, CLOCK_TEST_TIMEOUT);
  });

  // ---------------------------------------------------------------------------
  describe('test clock: cancel at the end of the period', () => {
    test('the account stays active until the period ends, and is cancelled then', async () => {
      const clock = await stripe.createClock('cancel at period end');
      const linked = await linkOnClock(clock.id);
      await stripe.setDefaultCard(linked.customerId, 'pm_card_visa');
      const subscription = await stripe.createSubscription(linked.customerId, billing.priceId);
      const periodEnd = periodEndOf(subscription);
      await linked.pump.pumpEvents(sawTypes('customer.subscription.created', 'invoice.paid'));

      await stripe.updateSubscription(subscription.id, { cancel_at_period_end: true });
      await linked.pump.pumpEvents(events => events.some(event =>
        event.type === 'customer.subscription.updated' &&
        (event.data.object.cancel_at_period_end === true || event.data.object.cancel_at)));
      expect(await subscriptionStatus(linked.account)).toBe('active');
      expect(readAccountRow(linked.account).subscriptionEndsAt).toBe(periodEnd);

      // One hour before the end, Stripe has no new event and the account is active.
      await stripe.advanceClock(clock.id, periodEnd - HOUR);
      await linked.pump.pumpEvents();
      expect((await stripe.getSubscription(subscription.id)).status).toBe('active');
      expect(await subscriptionStatus(linked.account)).toBe('active');

      await stripe.advanceClock(clock.id, periodEnd + HOUR);
      await linked.pump.pumpEvents(sawTypes('customer.subscription.deleted'));
      const ended = await stripe.getSubscription(subscription.id);
      expect(ended.status).toBe('canceled');
      expect(ended.ended_at).toBeGreaterThanOrEqual(periodEnd);
      expect(ended.ended_at).toBeLessThanOrEqual(periodEnd + HOUR);
      expect(await subscriptionStatus(linked.account)).toBe('canceled');
      expect(readAccountRow(linked.account).subscriptionEndsAt).toBe(ended.ended_at);
    }, CLOCK_TEST_TIMEOUT);
  });

  // ---------------------------------------------------------------------------
  describe('test clock: trials', () => {
    // One clock has three customers at most. All three trials are on one
    // clock, thus one advance ends all three.
    let clockId: string;
    let withCard: Linked;
    let cancels: Linked;
    let pauses: Linked;
    let subscriptions: { withCard: any; cancels: any; pauses: any };

    test('a trial counts as paid: each trialing account is active', async () => {
      clockId = (await stripe.createClock('trials')).id;
      withCard = await linkOnClock(clockId);
      cancels = await linkOnClock(clockId);
      pauses = await linkOnClock(clockId);
      await stripe.setDefaultCard(withCard.customerId, 'pm_card_visa');

      const noCard = (behavior: string) => ({
        trial_period_days: 7,
        payment_settings: { save_default_payment_method: 'on_subscription' },
        trial_settings: { end_behavior: { missing_payment_method: behavior } },
      });
      subscriptions = {
        withCard: await stripe.createSubscription(withCard.customerId, billing.priceId, { trial_period_days: 7 }),
        cancels: await stripe.createSubscription(cancels.customerId, billing.priceId, noCard('cancel')),
        pauses: await stripe.createSubscription(pauses.customerId, billing.priceId, noCard('pause')),
      };

      for (const [name, linked] of [['withCard', withCard], ['cancels', cancels], ['pauses', pauses]] as const) {
        expect(subscriptions[name].status).toBe('trialing');
        await linked.pump.pumpEvents(sawTypes('customer.subscription.created'));
        // The relay stores `trialing` as `active`.
        expect(await subscriptionStatus(linked.account)).toBe('active');
        expect(readAccountRow(linked.account).subscriptionId).toBe(subscriptions[name].id);
      }
    }, CLOCK_TEST_TIMEOUT);

    test('a checkout request for a trialing account gets 409', async () => {
      const checkout = await createCheckoutSession(withCard.account);
      expect(checkout.status).toBe(409);
    });

    test('at the end of the trial, the account with a card stays active', async () => {
      const target = subscriptions.withCard.trial_end + 2 * HOUR;
      await stripe.advanceClock(clockId, target);
      const after = await advanceWhileStatus(clockId, target, subscriptions.withCard.id, 'trialing');
      expect(after.status).toBe('active');
      await withCard.pump.pumpEvents(sawTypes('invoice.paid', 'customer.subscription.updated'));
      expect(await subscriptionStatus(withCard.account)).toBe('active');
      expect(readAccountRow(withCard.account).subscriptionEndsAt).toBe(periodEndOf(after));
    }, CLOCK_TEST_TIMEOUT);

    test('at the end of the trial, the account with no card and the cancel behavior is cancelled', async () => {
      expect((await stripe.getSubscription(subscriptions.cancels.id)).status).toBe('canceled');
      await cancels.pump.pumpEvents(sawTypes('customer.subscription.deleted'));
      expect(await subscriptionStatus(cancels.account)).toBe('canceled');
    }, CLOCK_TEST_TIMEOUT);

    test('at the end of the trial, the account with no card and the pause behavior is paused and has no paid access', async () => {
      // This is the only way to the Stripe status `paused`.
      expect((await stripe.getSubscription(subscriptions.pauses.id)).status).toBe('paused');
      await pauses.pump.pumpEvents(sawTypes('customer.subscription.paused'));
      expect(await subscriptionStatus(pauses.account)).toBe('paused');
      // A paused account is not active, thus the checkout route does not refuse it with 409.
      expect((await createCheckoutSession(pauses.account)).status).not.toBe(409);
    }, CLOCK_TEST_TIMEOUT);
  });
});
