import type { AuthEvents } from '@shared/auth/adapters/http/api/events';
import type { AuthApiOutcome, AuthApiSend } from '@shared/auth/adapters/http/api/wire';
import { unreadableReply } from '@shared/auth/adapters/http/api/wire';
import type {
  AuthApiError,
  AuthChangeEvent,
  AuthSession,
  CurrentSession,
} from '@shared/auth/core/authTypes';
import {
  isDefinitiveRefusal,
  isFresh,
  isSameSession,
  MIN_RENEWAL_DELAY_MS,
  readSession,
  renewalDelayMs,
  SIGNED_OUT_MARK,
} from '@shared/auth/core/session';
import type { AuthStorage } from '@shared/auth/ports/authStorage';
import type {
  RefreshTrigger,
  RefreshWatch,
  SessionObserver,
} from '@shared/auth/ports/sessionObserver';
import { warn } from '@shared/log';
import { wallNow } from '@shared/timing';

const KEEPS_SIGNED_OUT_MARK: ReadonlySet<AuthChangeEvent> = new Set(['TOKEN_REFRESHED']);

export interface SessionKeeper {
  current(trigger?: RefreshTrigger): Promise<CurrentSession>;
  keep(session: AuthSession, event: AuthChangeEvent): Promise<void>;
  drop(): Promise<void>;
}

interface KeeperParts {
  storage: AuthStorage;
  key: string;
  send: AuthApiSend;
  events: AuthEvents;
  observer: SessionObserver;
}

function signedOutRead(error: AuthApiError | null): CurrentSession {
  return { session: null, error };
}

export function createSessionKeeper(parts: KeeperParts): SessionKeeper {
  const { storage, key, send, events, observer } = parts;
  const signedOutKey = `${key}-signed-out`;
  let held: AuthSession | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let inflight: Promise<CurrentSession> | null = null;
  let restoreClaimed = false;
  let lastRequestMs: number | undefined;
  let lastPersistMs: number | undefined;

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
    current('timer').catch((error: unknown) => warn('[auth] the scheduled renewal failed', error));
  }

  async function keep(session: AuthSession, event: AuthChangeEvent): Promise<void> {
    const persistStartedAt = observer.nowMs();
    held = session;
    await storage.removeItem(key);
    if (!KEEPS_SIGNED_OUT_MARK.has(event)) await storage.removeItem(signedOutKey);
    lastPersistMs = observer.nowMs() - persistStartedAt;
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

  function reportRefresh(
    watch: RefreshWatch | null,
    outcome: AuthApiOutcome,
    read: CurrentSession,
  ): void {
    if (watch === null) return;
    if (outcome.ok && read.error === null && read.session !== null) {
      watch.succeeded({ requestMs: lastRequestMs ?? 0, persistMs: lastPersistMs ?? 0 });
    } else {
      watch.failed(outcome.ok || !isDefinitiveRefusal(outcome.error), read.session !== null);
    }
  }

  async function exchange(
    sent: AuthSession | null,
    trigger: RefreshTrigger,
  ): Promise<CurrentSession> {
    const watch = sent === null ? null : observer.refreshing(trigger);
    lastRequestMs = undefined;
    lastPersistMs = undefined;
    const requestStartedAt = observer.nowMs();
    const outcome = await send({
      path: '/token',
      query: { grant_type: 'refresh_token' },
      body: {},
    });
    lastRequestMs = observer.nowMs() - requestStartedAt;
    const read = await applyReply(sent, outcome);
    reportRefresh(watch, outcome, read);
    return read;
  }

  function refresh(sent: AuthSession | null, trigger: RefreshTrigger): Promise<CurrentSession> {
    inflight ??= exchange(sent, trigger).finally(() => {
      inflight = null;
    });
    return inflight;
  }

  async function endMarkedSession(): Promise<CurrentSession> {
    if (held !== null) await drop();
    return signedOutRead(null);
  }

  async function resolve(trigger: RefreshTrigger): Promise<CurrentSession> {
    if (held === null) return refresh(null, trigger);
    if (!isFresh(held, wallNow())) return refresh(held, trigger);
    if (timer === undefined) arm(held);
    return { session: held, error: null };
  }

  async function current(trigger: RefreshTrigger = 'resume'): Promise<CurrentSession> {
    const first = !restoreClaimed;
    restoreClaimed = true;
    const readStartedAt = observer.nowMs();
    const marked = (await storage.getItem(signedOutKey)) !== null;
    const readStoredMs = observer.nowMs() - readStartedAt;
    const read = marked ? await endMarkedSession() : await resolve(trigger);
    if (first) {
      observer.restored(read.session !== null, {
        readStoredMs,
        refreshRequestMs: lastRequestMs,
        persistMs: lastPersistMs,
      });
    }
    return read;
  }

  return { current, keep, drop };
}
