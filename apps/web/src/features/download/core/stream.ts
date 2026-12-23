export type Connection =
  | { readonly phase: 'opening' | 'waiting'; readonly failures: number }
  | { readonly phase: 'live' | 'stopped' };

export type ConnectionEvent = 'heard' | 'broke' | 'due' | 'stopped';

export const FIRST_CONNECTION: Connection = { phase: 'opening', failures: 0 };

export function failuresOf(connection: Connection): number {
  return 'failures' in connection ? connection.failures : 0;
}

export function nextConnection(connection: Connection, event: ConnectionEvent): Connection {
  if (connection.phase === 'stopped') return connection;
  switch (event) {
    case 'heard':
      return { phase: 'live' };
    case 'broke':
      return { phase: 'waiting', failures: failuresOf(connection) + 1 };
    case 'due':
      return { phase: 'opening', failures: failuresOf(connection) };
    case 'stopped':
      return { phase: 'stopped' };
  }
}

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
