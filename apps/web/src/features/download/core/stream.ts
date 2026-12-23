import { waitMsOf } from '@shared/failure';

export type Connection =
  | { readonly phase: 'opening' | 'waiting'; readonly errors: number }
  | { readonly phase: 'live' | 'stopped' };

export type ConnectionEvent = 'heard' | 'broke' | 'due' | 'stopped';

export const FIRST_CONNECTION: Connection = { phase: 'opening', errors: 0 };

export function errorsOf(connection: Connection): number {
  return 'errors' in connection ? connection.errors : 0;
}

export function nextConnection(connection: Connection, event: ConnectionEvent): Connection {
  if (connection.phase === 'stopped') return connection;
  switch (event) {
    case 'heard':
      return { phase: 'live' };
    case 'broke':
      return { phase: 'waiting', errors: errorsOf(connection) + 1 };
    case 'due':
      return { phase: 'opening', errors: errorsOf(connection) };
    case 'stopped':
      return { phase: 'stopped' };
  }
}

const BASE_RECONNECT_MS = 1_000;
const MAX_RECONNECT_MS = 30_000;
const BACKOFF_FACTOR = 2;
const JITTER_SHARE = 0.25;
const MAX_RETRY_AFTER_MS = 300_000;

export function reconnectDelayMs(attempt: number, minimumMs: number, random: number): number {
  const base = Math.min(BASE_RECONNECT_MS * BACKOFF_FACTOR ** attempt, MAX_RECONNECT_MS);
  return Math.max(base + base * JITTER_SHARE * random, minimumMs);
}

export function retryAfterMs(header: string | null, now: number): number {
  return Math.min(waitMsOf(header, now) ?? 0, MAX_RETRY_AFTER_MS);
}
