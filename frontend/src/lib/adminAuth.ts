/**
 * Admin auth shares nothing with the account auth in ./auth.ts. It rides on an
 * HttpOnly cookie, and its CSRF token stays in memory only, so a cross-site
 * script cannot read either one. The relay sets the name of the cookie.
 */

import { writable, derived } from 'svelte/store';
import type { AdminSession } from './types';

const adminSessionStore = writable<AdminSession | null>(null);

export const adminSession = adminSessionStore;
export const isAdmin = derived(adminSessionStore, ($s) => $s !== null);

// The CSRF token stays in memory only. Never persist it to localStorage.
let csrfToken = '';

function setSession(session: AdminSession | null) {
  adminSessionStore.set(session);
  csrfToken = session?.csrfToken ?? '';
}

export async function loadAdminSession(): Promise<void> {
  try {
    const response = await fetch('/admin/auth/me', {
      method: 'GET',
      credentials: 'include',
    });
    if (!response.ok) {
      setSession(null);
      return;
    }
    const data = await response.json();
    if (data?.role === 'admin') {
      // /me re-issues the CSRF token in the X-CSRF-Token header so mutations
      // continue to work after a page reload (the token is memory-only).
      const token = response.headers.get('X-CSRF-Token') ?? csrfToken;
      setSession({ email: data.email, role: 'admin', csrfToken: token });
    }
  } catch {
    setSession(null);
  }
}

// status is 0 when the relay gave no answer.
export async function adminLogin(email: string, password: string): Promise<{ ok: true } | { ok: false; status: number; error: string }> {
  try {
    const response = await fetch('/admin/auth/login', {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password }),
    });
    if (!response.ok) {
      const data = await response.json().catch(() => ({}));
      return { ok: false, status: response.status, error: data?.error ?? `HTTP ${response.status}` };
    }
    const data = await response.json();
    const token = response.headers.get('X-CSRF-Token') ?? data?.csrfToken ?? '';
    setSession({ email: data.email, role: data.role, csrfToken: token });
    return { ok: true };
  } catch (err: any) {
    return { ok: false, status: 0, error: err?.message ?? 'Network error' };
  }
}

export async function adminLogout(): Promise<void> {
  try {
    await fetch('/admin/auth/logout', {
      method: 'POST',
      credentials: 'include',
      headers: csrfToken ? { 'X-CSRF-Token': csrfToken } : undefined,
    });
  } finally {
    setSession(null);
  }
}

export async function adminFetch(path: string, options: RequestInit = {}): Promise<Response> {
  const headers = new Headers(options.headers ?? {});
  const method = (options.method ?? 'GET').toUpperCase();
  const isMutation = method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS';
  if (isMutation && csrfToken) {
    headers.set('X-CSRF-Token', csrfToken);
  }
  if (options.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }
  const response = await fetch(path, {
    ...options,
    headers,
    credentials: 'include',
  });
  // 401 means that the admin session ended. Without the session the shell
  // shows the sign-in form, not "HTTP 401" on each page.
  if (response.status === 401) setSession(null);
  return response;
}

export async function adminGet<T>(path: string): Promise<T> {
  const r = await adminFetch(path);
  if (!r.ok) throw new Error(`HTTP ${r.status}`);
  return (await r.json()) as T;
}

export async function adminMutate<T>(method: string, path: string, body?: any): Promise<T> {
  const r = await adminFetch(path, {
    method,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  if (!r.ok) {
    const errData = await r.json().catch(() => ({}));
    throw new Error(errData?.error ?? `HTTP ${r.status}`);
  }
  return (await r.json()) as T;
}

