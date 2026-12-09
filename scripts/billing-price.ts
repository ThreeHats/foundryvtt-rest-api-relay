#!/usr/bin/env tsx
/**
 * Prints the ID of the test price for the billing tests.
 *
 * scripts/test-billing.sh calls this when STRIPE_TEST_PRICE_ID is not set. The
 * relay needs a price ID at start, thus the price must exist before the stack
 * starts. The script finds the price with the lookup key
 * `relay_billing_test_monthly`, or makes it. The key comes from
 * BILLING_STRIPE_KEY, and the client refuses a key that is not a test key.
 */
import { StripeTestClient } from '../tests/helpers/stripeTest';

async function main(): Promise<void> {
  const client = new StripeTestClient(process.env.BILLING_STRIPE_KEY ?? '', 'price');
  process.stdout.write(`${await client.ensurePrice()}\n`);
}

main().catch(error => {
  console.error(`billing-price: ${error instanceof Error ? error.message : String(error)}`);
  process.exit(1);
});
