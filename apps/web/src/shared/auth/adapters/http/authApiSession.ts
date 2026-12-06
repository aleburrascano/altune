import type { AuthEvents } from '@shared/auth/adapters/http/authApiEvents';
import { unreadableReply } from '@shared/auth/adapters/http/authApiWire';
import type { AuthApiOutcome, AuthApiSend } from '@shared/auth/adapters/http/authApiWire';
import type {
  AuthApiError,
  AuthChangeEvent,
  AuthSession,
  CurrentSession,
} from '@shared/auth/core/authTypes';
import {
  MIN_RENEWAL_DELAY_MS,
  SIGNED_OUT_MARK,
  isDefinitiveRefusal,
  isFresh,
  isSameSession,
  readSession,
  renewalDelayMs,
} from '@shared/auth/core/session';
import type { AuthStorage } from '@shared/auth/ports/authStorage';
import { warn } from '@shared/log';
import { wallNow } from '@shared/timing';

const KEEPS_SIGNED_OUT_MARK: ReadonlySet<AuthChangeEvent> = new Set(['TOKEN_REFRESHED']);

export interface SessionKeeper {
  current(): Promise<CurrentSession>;
  keep(session: AuthSession, event: AuthChangeEvent): Promise<void>;
  drop(): Promise<void>;
}

interface KeeperParts {
  storage: AuthStorage;
  key: string;
  send: AuthApiSend;
  events: AuthEvents;
}

function signedOutRead(error: AuthApiError | null): CurrentSession {
  return { session: null, error };
}

export function createSessionKeeper(parts: KeeperParts): SessionKeeper {
  const { storage, key, send, events } = parts;
  const signedOutKey = `${key}-signed-out`;
  let held: AuthSession | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let inflight: Promise<CurrentSession> | null = null;

  function disarm(): void {
    if (timer !== undefined) clearTimeout(timer);
    timer = undefined;
  }

  function schedule(delayMs: number): void {
    disarm();
    timer = setTimeout(wakeUp, delayMs);
  }

  function arm(session: AuthSession): void {
    schedule(renewalDelayMs(session, wallNow()));
  }

  function wakeUp(): void {
    timer = undefined;
    current().catch((error: unknown) => warn('[auth] the scheduled renewal failed', error));
  }

  async function keep(session: AuthSession, event: AuthChangeEvent): Promise<void> {
    held = session;
    await storage.removeItem(key);
    if (!KEEPS_SIGNED_OUT_MARK.has(event)) await storage.removeItem(signedOutKey);
    arm(session);
    events.emit(event, session);
  }

  async function forget(): Promise<void> {
    disarm();
    held = null;
    await storage.removeItem(key);
    await storage.setItem(signedOutKey, SIGNED_OUT_MARK);
  }

  async function drop(): Promise<void> {
    await forget();
    events.emit('SIGNED_OUT', null);
  }

  async function applyRefusal(
    sent: AuthSession | null,
    error: AuthApiError,
  ): Promise<CurrentSession> {
    if (!isDefinitiveRefusal(error)) {
      schedule(MIN_RENEWAL_DELAY_MS);
      return signedOutRead(error);
    }
    if (sent === null) {
      await storage.setItem(signedOutKey, SIGNED_OUT_MARK);
      return signedOutRead(null);
    }
    await drop();
    return signedOutRead(error);
  }

  async function applyReply(
    sent: AuthSession | null,
    outcome: AuthApiOutcome,
  ): Promise<CurrentSession> {
    const stillHeld = isSameSession(held, sent);
    if (!outcome.ok) {
      return stillHeld
        ? applyRefusal(sent, outcome.error)
        : { session: held, error: outcome.error };
    }
    const session = readSession(outcome.json, wallNow());
    if (session === null) return signedOutRead(unreadableReply(0));
    if (!stillHeld) return { session: held, error: null };
    await keep(session, 'TOKEN_REFRESHED');
    return { session, error: null };
  }

  async function exchange(sent: AuthSession | null): Promise<CurrentSession> {
    const outcome = await send({
      path: '/token',
      query: { grant_type: 'refresh_token' },
      body: {},
    });
    return applyReply(sent, outcome);
  }

  function refresh(sent: AuthSession | null): Promise<CurrentSession> {
    inflight ??= exchange(sent).finally(() => {
      inflight = null;
    });
    return inflight;
  }

  async function endMarkedSession(): Promise<CurrentSession> {
    if (held !== null) await drop();
    return signedOutRead(null);
  }

  async function current(): Promise<CurrentSession> {
    if ((await storage.getItem(signedOutKey)) !== null) return endMarkedSession();
    if (held === null) return refresh(null);
    if (!isFresh(held, wallNow())) return refresh(held);
    if (timer === undefined) arm(held);
    return { session: held, error: null };
  }

  return { current, keep, drop };
}
