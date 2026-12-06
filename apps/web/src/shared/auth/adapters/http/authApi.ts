import { createAuthEvents } from '@shared/auth/adapters/http/authApiEvents';
import { createSessionKeeper } from '@shared/auth/adapters/http/authApiSession';
import { createAuthApiSend } from '@shared/auth/adapters/http/authApiWire';
import type { SessionKeeper } from '@shared/auth/adapters/http/authApiSession';
import { signInReasonOf } from '@shared/auth/adapters/http/signInReason';
import type { FailureKind } from '@shared/failure';
import { HTTP_CLIENT_ERROR_STATUS, kindOfStatus } from '@shared/failure';
import { readSession } from '@shared/auth/core/session';
import type { AuthApiError } from '@shared/auth/core/authTypes';
import type { AuthFetch } from '@shared/auth/ports/authFetch';
import type { AuthSource } from '@shared/auth/ports/authSource';
import type { AuthStorage } from '@shared/auth/ports/authStorage';
import { warn } from '@shared/log';
import { wallNow } from '@shared/timing';

const ALREADY_GONE: readonly FailureKind[] = ['unauthorized', 'not-found'];

export interface AuthApiConfig {
  url: string;
  storageKey: string;
}

export interface AuthApiParts {
  storage: AuthStorage;
  fetch: AuthFetch;
}

function isAlreadyGone(error: AuthApiError): boolean {
  return ALREADY_GONE.includes(kindOfStatus(error.status ?? HTTP_CLIENT_ERROR_STATUS));
}

export function createAuthApi(config: AuthApiConfig, parts: AuthApiParts): AuthSource {
  const send = createAuthApiSend(config.url, parts.fetch);
  const events = createAuthEvents();
  const keeper: SessionKeeper = createSessionKeeper({
    storage: parts.storage,
    key: config.storageKey,
    send,
    events,
  });

  return {
    async signInWithPassword({ email, password }) {
      const outcome = await send({
        path: '/token',
        query: { grant_type: 'password' },
        body: { email, password },
      });
      if (!outcome.ok) return { ok: false, reason: signInReasonOf(outcome.error) };
      const session = readSession(outcome.json, wallNow());
      if (session === null) return { ok: false, reason: 'unknown' };
      await keeper.keep(session, 'SIGNED_IN');
      return { ok: true, session };
    },

    async signOut() {
      const { session, error } = await keeper.current();
      if (error !== null) return { error };
      if (session !== null) {
        const outcome = await send({
          path: '/logout',
          query: { scope: 'global' },
          accessToken: session.access_token,
        });
        if (!outcome.ok && !isAlreadyGone(outcome.error)) return { error: outcome.error };
      }
      await keeper.drop();
      return { error: null };
    },

    getSession: () => keeper.current(),

    onAuthStateChange(listener) {
      const unsubscribe = events.subscribe(listener);
      let live = true;
      keeper
        .current()
        .then((read) => {
          if (live && read.error === null) events.notify(listener, 'INITIAL_SESSION', read.session);
        })
        .catch((cause: unknown) => warn('[auth] the first session read failed', cause));
      return () => {
        live = false;
        unsubscribe();
      };
    },
  };
}
