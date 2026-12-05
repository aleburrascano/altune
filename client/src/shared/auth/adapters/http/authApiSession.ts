import type { AuthStorage } from '@shared/auth/adapters/storage/authStorage';
import type { AuthEvents } from '@shared/auth/adapters/http/authApiEvents';
import type {
  AuthApiError,
  AuthApiSession,
  AuthChangeEvent,
  CurrentSession,
} from '@shared/auth/adapters/http/authApiTypes';
import {
  readSession,
  unreadableReply,
  type AuthApiOutcome,
  type AuthApiSend,
} from '@shared/auth/adapters/http/authApiWire';
import { kindOfStatus } from '@shared/failure';
import { warn } from '@shared/log';
import { wallNow } from '@shared/timing';

const EXPIRY_MARGIN_S = 90;
const MS_PER_SECOND = 1000;
const MIN_RENEWAL_DELAY_MS = 30_000;
const KEPT_ON_REFRESH_FAILURE: ReadonlySet<string> = new Set(['server', 'rate-limited', 'timeout']);

export interface SessionKeeper {
  current(): Promise<CurrentSession>;
  keep(session: AuthApiSession, event: AuthChangeEvent): Promise<void>;
  drop(): Promise<void>;
  refresh(refreshToken: string): Promise<CurrentSession>;
}

interface KeeperParts {
  storage: AuthStorage;
  key: string;
  send: AuthApiSend;
  events: AuthEvents;
}

function nowSeconds(): number {
  return Math.floor(wallNow() / MS_PER_SECOND);
}

function isFresh(session: AuthApiSession): boolean {
  return (session.expires_at ?? 0) - EXPIRY_MARGIN_S > nowSeconds();
}

function isDefinitiveRefusal(error: AuthApiError): boolean {
  if (error.name !== 'AuthApiError' || error.status === undefined) return false;
  return !KEPT_ON_REFRESH_FAILURE.has(kindOfStatus(error.status));
}

async function readStored(storage: AuthStorage, key: string): Promise<AuthApiSession | null> {
  const text = await storage.getItem(key);
  if (text === null) return null;
  try {
    const parsed: unknown = JSON.parse(text);
    return readSession(parsed);
  } catch (error) {
    warn(
      '[auth] the stored session is not readable',
      error instanceof Error ? error.name : 'unknown',
    );
    return null;
  }
}

export function createSessionKeeper(parts: KeeperParts): SessionKeeper {
  const { storage, key, send, events } = parts;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let inflight: Promise<CurrentSession> | null = null;

  function disarm(): void {
    if (timer !== undefined) clearTimeout(timer);
    timer = undefined;
  }

  function schedule(delayMs: number): void {
    disarm();
    const armed = setTimeout(wakeUp, Math.max(MIN_RENEWAL_DELAY_MS, delayMs));
    if (typeof armed === 'object' && 'unref' in armed) armed.unref();
    timer = armed;
  }

  function arm(session: AuthApiSession): void {
    schedule(((session.expires_at ?? 0) - EXPIRY_MARGIN_S) * MS_PER_SECOND - wallNow());
  }

  function retryLater(): void {
    schedule(MIN_RENEWAL_DELAY_MS);
  }

  function wakeUp(): void {
    timer = undefined;
    current().catch((error: unknown) => warn('[auth] the scheduled renewal failed', error));
  }

  async function keep(session: AuthApiSession, event: AuthChangeEvent): Promise<void> {
    await storage.setItem(key, JSON.stringify(session));
    arm(session);
    events.emit(event, session);
  }

  async function drop(): Promise<void> {
    disarm();
    await storage.removeItem(key);
    events.emit('SIGNED_OUT', null);
  }

  async function exchange(refreshToken: string): Promise<CurrentSession> {
    const outcome = await send({
      method: 'POST',
      path: '/token',
      query: { grant_type: 'refresh_token' },
      body: { refresh_token: refreshToken },
    });
    return applyReply(refreshToken, outcome);
  }

  async function applyReply(
    refreshToken: string,
    outcome: AuthApiOutcome,
  ): Promise<CurrentSession> {
    const held = await readStored(storage, key);
    const stillHeld = held?.refresh_token === refreshToken;
    if (!outcome.ok) {
      if (!stillHeld) return { data: { session: held }, error: outcome.error };
      if (isDefinitiveRefusal(outcome.error)) await drop();
      else retryLater();
      return { data: { session: null }, error: outcome.error };
    }
    const session = readSession(outcome.json);
    if (session === null) return { data: { session: null }, error: unreadableReply() };
    if (!stillHeld) return { data: { session: held }, error: null };
    await keep(session, 'TOKEN_REFRESHED');
    return { data: { session }, error: null };
  }

  function refresh(refreshToken: string): Promise<CurrentSession> {
    inflight ??= exchange(refreshToken).finally(() => {
      inflight = null;
    });
    return inflight;
  }

  async function current(): Promise<CurrentSession> {
    const stored = await readStored(storage, key);
    if (stored === null) return { data: { session: null }, error: null };
    if (!isFresh(stored)) return refresh(stored.refresh_token);
    if (timer === undefined) arm(stored);
    return { data: { session: stored }, error: null };
  }

  return { current, keep, drop, refresh };
}
