/**
 * The Stripe helpers of the billing tests: the webhook signature and the form
 * encoding. The expected signature comes from openssl, not from this code:
 *
 *   printf '%s' '1700000000.{"id":"evt_test","object":"event"}' \
 *     | openssl dgst -sha256 -hmac 'whsec_test_secret' -hex
 */
import { describe, test, expect } from '@jest/globals';
import { signPayload, encodeForm, isStripeTestKey, StripeTestClient } from '../helpers/stripeTest';

describe('signPayload', () => {
  test('gives the header that openssl gives for the same input', () => {
    const header = signPayload('whsec_test_secret', '{"id":"evt_test","object":"event"}', 1700000000);
    expect(header).toBe('t=1700000000,v1=8042376f6ca064adbe037642a718227dfd59047137eb49497a54c49eb0cfb724');
  });

  test('uses the current time when the caller gives no timestamp', () => {
    const before = Math.floor(Date.now() / 1000);
    const timestamp = Number(/^t=(\d+),v1=[0-9a-f]{64}$/.exec(signPayload('s', 'b'))?.[1]);
    expect(timestamp).toBeGreaterThanOrEqual(before);
    expect(timestamp).toBeLessThanOrEqual(before + 2);
  });
});

describe('encodeForm', () => {
  test('encodes nested objects and arrays as the Stripe API reads them', () => {
    const form = encodeForm({
      customer: 'cus_1',
      items: [{ price: 'price_1' }],
      created: { gte: 5 },
      types: ['a.b', 'c.d'],
      skipped: undefined,
    });
    expect(decodeURIComponent(form)).toBe('customer=cus_1&items[0][price]=price_1&created[gte]=5&types[0]=a.b&types[1]=c.d');
  });
});

describe('the test key guard', () => {
  test.each(['sk_test_abc', 'rk_test_abc', 'sk_test_dummy'])('accepts %s', key => {
    expect(isStripeTestKey(key)).toBe(true);
  });

  test.each(['sk_live_abc', 'rk_live_abc', 'pk_test_abc', '', 'sk_test_', ' sk_test_abc'])('refuses "%s"', key => {
    expect(isStripeTestKey(key)).toBe(false);
    expect(() => new StripeTestClient(key, 'run')).toThrow(/only a Stripe test key/);
  });
});
