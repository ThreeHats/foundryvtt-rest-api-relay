/** Formats a timestamp as the time since then, for example "5m ago". */
export function relativeTime(ts: string): string {
  const diff = Date.now() - new Date(ts).getTime();
  const s = Math.floor(diff / 1000);
  if (s < 60) return `${s}s ago`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m ago`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h}h ago`;
  return `${Math.floor(h / 24)}d ago`;
}

/**
 * Reads a time stamp as the relay does. The relay reads text with no zone as
 * UTC, but the browser reads a date and time with no zone as local time.
 */
export function parseStamp(ts: string | null | undefined): Date | null {
  if (!ts) return null;
  const text = ts.trim();
  const noZone = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2}(\.\d+)?)?$/.test(text);
  const d = new Date(noZone ? `${text}Z` : text);
  return Number.isNaN(d.getTime()) ? null : d;
}

/**
 * Converts a stored time stamp to the value of a datetime-local input. The
 * input shows local time and its value has no zone, thus the UTC text of the
 * relay would show the wrong hour.
 */
export function toLocalInputValue(ts: string | null | undefined): string {
  const d = parseStamp(ts);
  if (!d) return '';
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/**
 * Converts the value of a datetime-local input to an ISO time stamp. The
 * browser reads the value as local time, and the result is the same instant
 * in UTC. The relay reads a value with no zone as UTC.
 */
export function localInputToISO(value: string | null | undefined): string | null {
  if (!value) return null;
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? null : d.toISOString();
}

/**
 * Tells if a datetime-local input still shows the stored time stamp. The
 * input holds no seconds, thus a conversion of an unchanged value would move
 * the instant to the start of its minute.
 */
export function isSameInputValue(value: string | null | undefined, original: string | null | undefined): boolean {
  return (value ?? '') === toLocalInputValue(original);
}

/**
 * The instant to send for a datetime-local input that started from a time
 * stamp. An unchanged input gives back the instant of the time stamp.
 */
export function inputToISO(value: string | null | undefined, original: string | null | undefined): string | null {
  if (value && isSameInputValue(value, original)) {
    return parseStamp(original)?.toISOString() ?? null;
  }
  return localInputToISO(value);
}

export const LIMIT_HINT = 'A whole number. Leave it empty, or enter 0, for no limit.';

export type LimitResult = { ok: true; value: number | null } | { ok: false; error: string };

/**
 * Reads a limit from a number input. An empty field and 0 mean no limit, and
 * both give null. A value that is not a whole number of 0 or more is an
 * error: a dropped value would make a key with no limit and no message.
 * The browser gives an empty value for text that is not a number, thus the
 * caller passes the input element to find that case.
 */
export function readLimit(value: unknown, label: string, input?: HTMLInputElement | null): LimitResult {
  const error = `${label} must be a whole number, 0 or more. Leave it empty for no limit.`;
  if (input?.validity?.badInput) return { ok: false, error };
  if (value === null || value === undefined) return { ok: true, value: null };
  const text = String(value).trim();
  if (text === '') return { ok: true, value: null };
  const n = Number(text);
  if (!Number.isSafeInteger(n) || n < 0) return { ok: false, error };
  return { ok: true, value: n === 0 ? null : n };
}
