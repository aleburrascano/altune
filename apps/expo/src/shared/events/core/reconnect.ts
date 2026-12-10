import { HTTP_REDIRECT_STATUS } from '@shared/failure';

const BASE_RECONNECT_MS = 1_000;
const MAX_RECONNECT_MS = 30_000;
const MS_PER_MINUTE = 60_000;
const MAX_RETRY_AFTER_MINUTES = 5;
const MAX_RETRY_AFTER_MS = MAX_RETRY_AFTER_MINUTES * MS_PER_MINUTE;
const MS_PER_SECOND = 1_000;
const BACKOFF_FACTOR = 2;
const DIGITS_ONLY_PATTERN = /^\d+$/;

export function reconnectDelayMs(attempt: number, minimumDelayMs: number, jitter: number): number {
  const base = Math.min(BASE_RECONNECT_MS * BACKOFF_FACTOR ** attempt, MAX_RECONNECT_MS);
  return Math.max(base + jitter * base, minimumDelayMs);
}

export function isRefusal(status: number): boolean {
  return status >= HTTP_REDIRECT_STATUS;
}

export function retryAfterMs(header: string | null, now: number): number {
  if (header === null) return 0;
  const value = header.trim();
  const wait = DIGITS_ONLY_PATTERN.test(value)
    ? Number(value) * MS_PER_SECOND
    : Date.parse(value) - now;
  if (Number.isNaN(wait)) return 0;
  return Math.min(Math.max(wait, 0), MAX_RETRY_AFTER_MS);
}
