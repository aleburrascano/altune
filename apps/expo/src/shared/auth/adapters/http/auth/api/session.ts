import type { AuthStorage } from '@shared/auth/adapters/storage/authStorage';
import type { AuthEvents } from '@shared/auth/adapters/http/auth/api/events';
import type {
  AuthApiError,
  AuthApiSession,
  AuthChangeEvent,
  CurrentSession,
} from '@shared/auth/adapters/http/auth/api/types';
import {
  readSession,
  unreadableReply,
  type AuthApiOutcome,
  type AuthApiSend,
  type RefreshTokenHandling,
  type SessionTransport,
} from '@shared/auth/adapters/http/auth/api/wire';
import { kindOfStatus } from '@shared/failure';
import { warn } from '@shared/log';
import { wallNow } from '@shared/timing';

const EXPIRY_MARGIN_S = 90;
const MS_PER_SECOND = 1000;
const MIN_RENEWAL_DELAY_MS = 30_000;
const SIGNED_OUT_MARK = '1';
const KEEPS_SIGNED_OUT_MARK: ReadonlySet<AuthChangeEvent> = new Set([
  'TOKEN_REFRESHED',
  'USER_UPDATED',
]);
const KEPT_ON_REFRESH_FAILURE: ReadonlySet<string> = new Set(['server', 'rate-limited', 'timeout']);

export interface SessionKeeper {
  current(): Promise<CurrentSession>;
  keep(session: AuthApiSession, event: AuthChangeEvent): Promise<void>;
  drop(): Promise<void>;
  forget(): Promise<void>;
  isRenewing(): boolean;
}

interface KeeperParts {
  storage: AuthStorage;
  key: string;
  send: AuthApiSend;
  events: AuthEvents;
  transport?: SessionTransport;
}

interface Holder {
  read(): Promise<AuthApiSession | null>;
  write(session: AuthApiSession): Promise<void>;
  clear(): Promise<void>;
}

function withoutRefreshToken(session: AuthApiSession): AuthApiSession {
  return {
    access_token: session.access_token,
    expires_in: session.expires_in,
    expires_at: session.expires_at,
    token_type: session.token_type,
    user: session.user,
  };
}

function isSameSession(held: AuthApiSession | null, sent: AuthApiSession | null): boolean {
  if (sent === null || held === null) return held === sent;
  return held.access_token === sent.access_token && held.refresh_token === sent.refresh_token;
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

async function readStored(
  storage: AuthStorage,
  key: string,
  handling: RefreshTokenHandling,
): Promise<AuthApiSession | null> {
  const text = await storage.getItem(key);
  if (text === null) return null;
  try {
    const parsed: unknown = JSON.parse(text);
    return readSession(parsed, handling);
  } catch (error) {
    warn(
      '[auth] the stored session is not readable',
      error instanceof Error ? error.name : 'unknown',
    );
    return null;
  }
}

function storageHolder(storage: AuthStorage, key: string): Holder {
  return {
    read: () => readStored(storage, key, 'require'),
    write: (session) => storage.setItem(key, JSON.stringify(session)),
    clear: () => storage.removeItem(key),
  };
}

function memoryHolder(): Holder {
  let held: AuthApiSession | null = null;
  return {
    read: () => Promise.resolve(held),
    write: (session) => {
      held = session;
      return Promise.resolve();
    },
    clear: () => {
      held = null;
      return Promise.resolve();
    },
  };
}

export function createSessionKeeper(parts: KeeperParts): SessionKeeper {
  const { storage, key, send, events } = parts;
  const viaCookie = parts.transport === 'cookie';
  const holder = viaCookie ? memoryHolder() : storageHolder(storage, key);
  const signedOutKey = `${key}-signed-out`;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let inflight: Promise<CurrentSession> | null = null;
  let restoring: Promise<CurrentSession> | null = null;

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

  async function removeStoredCopy(): Promise<void> {
    if (viaCookie) await storage.removeItem(key);
  }

  async function markSignedOut(): Promise<void> {
    if (viaCookie) await storage.setItem(signedOutKey, SIGNED_OUT_MARK);
  }

  async function isMarkedSignedOut(): Promise<boolean> {
    return viaCookie && (await storage.getItem(signedOutKey)) !== null;
  }

  async function keep(session: AuthApiSession, event: AuthChangeEvent): Promise<void> {
    await holder.write(viaCookie ? withoutRefreshToken(session) : session);
    await removeStoredCopy();
    if (viaCookie && !KEEPS_SIGNED_OUT_MARK.has(event)) await storage.removeItem(signedOutKey);
    arm(session);
    events.emit(event, session);
  }

  async function forget(): Promise<void> {
    disarm();
    await holder.clear();
    await removeStoredCopy();
    await markSignedOut();
  }

  async function drop(): Promise<void> {
    await forget();
    events.emit('SIGNED_OUT', null);
  }

  async function exchange(sent: AuthApiSession | null): Promise<CurrentSession> {
    const outcome = await send({
      method: 'POST',
      path: '/token',
      query: { grant_type: 'refresh_token' },
      body: { refresh_token: sent?.refresh_token },
    });
    return applyReply(sent, outcome);
  }

  async function applyRefusal(
    sent: AuthApiSession | null,
    error: AuthApiError,
  ): Promise<CurrentSession> {
    if (!isDefinitiveRefusal(error)) {
      retryLater();
      return { data: { session: null }, error };
    }
    if (sent === null) {
      await markSignedOut();
      return { data: { session: null }, error: null };
    }
    await drop();
    return { data: { session: null }, error };
  }

  async function applyReply(
    sent: AuthApiSession | null,
    outcome: AuthApiOutcome,
  ): Promise<CurrentSession> {
    const held = await holder.read();
    const stillHeld = isSameSession(held, sent);
    if (!outcome.ok) {
      if (!stillHeld) return { data: { session: held }, error: outcome.error };
      return applyRefusal(sent, outcome.error);
    }
    const session = readSession(outcome.json, viaCookie ? 'drop' : 'require');
    if (session === null) return { data: { session: null }, error: unreadableReply() };
    if (!stillHeld) return { data: { session: held }, error: null };
    await keep(session, 'TOKEN_REFRESHED');
    return { data: { session }, error: null };
  }

  function refresh(held: AuthApiSession | null): Promise<CurrentSession> {
    inflight ??= exchange(held).finally(() => {
      inflight = null;
    });
    return inflight;
  }

  async function moveStoredToken(held: AuthApiSession): Promise<CurrentSession> {
    const moved = await refresh(held);
    if (moved.error === null || isDefinitiveRefusal(moved.error)) return moved;
    return { data: { session: held }, error: null };
  }

  async function restoreOnce(): Promise<CurrentSession> {
    const legacy = await readStored(storage, key, 'keep-if-present');
    if (legacy === null) return refresh(null);
    await holder.write(legacy);
    return isFresh(legacy) ? moveStoredToken(legacy) : refresh(legacy);
  }

  function restore(): Promise<CurrentSession> {
    restoring ??= restoreOnce().finally(() => {
      restoring = null;
    });
    return restoring;
  }

  async function endMarkedSession(held: AuthApiSession | null): Promise<CurrentSession> {
    if (held !== null) await drop();
    return { data: { session: null }, error: null };
  }

  async function current(): Promise<CurrentSession> {
    const held = await holder.read();
    if (await isMarkedSignedOut()) return endMarkedSession(held);
    if (held === null) {
      return viaCookie ? restore() : { data: { session: null }, error: null };
    }
    if (!isFresh(held)) return refresh(held);
    if (viaCookie && held.refresh_token !== undefined) return moveStoredToken(held);
    if (timer === undefined) arm(held);
    return { data: { session: held }, error: null };
  }

  function isRenewing(): boolean {
    return inflight !== null || restoring !== null;
  }

  return { current, keep, drop, forget, isRenewing };
}
