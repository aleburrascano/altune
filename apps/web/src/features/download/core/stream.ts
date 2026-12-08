export type StreamState = 'connecting' | 'live' | 'down';

const BASE_RECONNECT_MS = 1_000;
const MAX_RECONNECT_MS = 30_000;
const BACKOFF_FACTOR = 2;
const JITTER_SHARE = 0.25;
const MAX_RETRY_AFTER_MS = 300_000;
const MS_PER_SECOND = 1_000;
const DIGITS_ONLY = /^\d+$/;

export function reconnectDelayMs(attempt: number, minimumMs: number, random: number): number {
  const base = Math.min(BASE_RECONNECT_MS * BACKOFF_FACTOR ** attempt, MAX_RECONNECT_MS);
  return Math.max(base + base * JITTER_SHARE * random, minimumMs);
}

export function retryAfterMs(header: string | null, now: number): number {
  if (header === null) return 0;
  const text = header.trim();
  const wait = DIGITS_ONLY.test(text) ? Number(text) * MS_PER_SECOND : Date.parse(text) - now;
  if (Number.isNaN(wait)) return 0;
  return Math.min(Math.max(wait, 0), MAX_RETRY_AFTER_MS);
}
