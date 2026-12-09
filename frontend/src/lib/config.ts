import { writable } from 'svelte/store';

// Follows STRIPE_SECRET_KEY on the relay. False hides every subscription control.
export const billingEnabled = writable<boolean>(false);

// Follows ALLOW_HEADLESS on the relay. False hides every headless-session control.
export const headlessEnabled = writable<boolean>(true);

export interface SubscriptionPrice {
  amount: number;
  currency: string;
  interval: string;
}

// The Stripe price of the subscription. Null when billing is off or the relay cannot get the price.
export const subscriptionPrice = writable<SubscriptionPrice | null>(null);

// Follows ADMIN_SESSION_MAX_HOURS on the relay. Null until the status arrives.
export const adminSessionMaxHours = writable<number | null>(null);

// The scope catalog of the relay. The default set comes from there, thus
// model.DefaultScopes stays the only source. An empty list grants nothing.
export const relayScopes = writable<{ all: string[]; default: string[] }>({ all: [], default: [] });

let statusRequest: Promise<void> | null = null;

// Fetches /api/status once per page load. After a failure, the next call tries again.
export function loadServerConfig(): Promise<void> {
  if (!statusRequest) {
    statusRequest = fetchServerConfig().then(ok => {
      if (!ok) statusRequest = null;
    });
  }
  return statusRequest;
}

async function fetchServerConfig(): Promise<boolean> {
  try {
    const res = await fetch('/api/status');
    if (!res.ok) return false;
    const data = await res.json();
    billingEnabled.set(data.billingEnabled === true);
    headlessEnabled.set(data.headlessEnabled !== false);
    subscriptionPrice.set(data.price ?? null);
    if (typeof data.adminSessionMaxHours === 'number') adminSessionMaxHours.set(data.adminSessionMaxHours);
    const catalog = data.scopes;
    if (Array.isArray(catalog?.all) && Array.isArray(catalog?.default)) {
      relayScopes.set({ all: catalog.all, default: catalog.default });
    }
    return true;
  } catch {
    // A network error keeps the safe defaults above.
    return false;
  }
}
