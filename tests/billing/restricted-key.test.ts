/**
 * @description Billing tests, Group C: the relay has a restricted Stripe test
 * key that cannot read subscriptions. scripts/test-billing.sh starts the stack
 * a second time with that key for this group.
 * @endpoints POST /api/webhooks/stripe
 */
import { test, expect, beforeAll } from '@jest/globals';
import {
  billing,
  describeBilling,
  registerBillingAccount,
  linkStripeCustomer,
  readAccountRow,
  waitForLogLine,
  recentAlerts,
  syntheticEvent,
  deliverSynthetic,
  BillingAccount,
} from '../helpers/billingRelay';

const describeC = describeBilling(
  billing.mode === 'restricted',
  'Group C: a key that cannot read subscriptions',
  process.env.BILLING_HAS_RESTRICTED_KEY === '1'
    ? 'Group C runs in the second start of the stack, with the restricted key.'
    : 'STRIPE_TEST_KEY_NO_SUBSCRIPTION_READ is not set.'
);

const fakeCustomer = `cus_billingtestrk${billing.runId}${process.pid}`;
const fakeSubscription = `sub_billingtestrk${billing.runId}${process.pid}`;

describeC('Group C: a key that cannot read subscriptions', () => {
  let linked: BillingAccount;

  beforeAll(async () => {
    linked = await registerBillingAccount();
    linkStripeCustomer(linked, fakeCustomer);
  });

  // This test is first: no test before it sends a subscription event, thus
  // the log line and the alert come from the check at the start.
  test('the start check logs the key fault and fires the alert stripe_config_fault', async () => {
    const line = await waitForLogLine(['Stripe refused the read of subscriptions', 'fault=key', 'httpStatus=403']);
    expect(line).toContain('The Stripe key needs the permission Subscriptions: Read');
    const alerts = await recentAlerts();
    expect(alerts.some(alert => alert.type === 'stripe_config_fault')).toBe(true);
  });

  test('a signed subscription event gets 500 and changes nothing', async () => {
    const event = syntheticEvent('customer.subscription.updated', { id: fakeSubscription, customer: fakeCustomer, status: 'active' });
    const result = await deliverSynthetic(event);
    expect(result.status).toBe(500);
    expect(readAccountRow(linked)).toEqual({
      stripeCustomerId: fakeCustomer,
      subscriptionStatus: 'free',
      subscriptionId: null,
      subscriptionEndsAt: null,
    });
    const line = await waitForLogLine(['Failed to process the Stripe event', event.id]);
    expect(line).toContain(fakeSubscription);
  });

  test('a signed deleted event does not cancel while the key cannot read subscriptions', async () => {
    // Only a 404 from Stripe makes the deleted event a cancel. A 403 does not.
    const result = await deliverSynthetic(
      syntheticEvent('customer.subscription.deleted', { id: fakeSubscription, customer: fakeCustomer, status: 'canceled' })
    );
    expect(result.status).toBe(500);
    expect(readAccountRow(linked).subscriptionStatus).toBe('free');
  });
});
