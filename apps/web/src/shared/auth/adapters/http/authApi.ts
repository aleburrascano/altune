import { createAccountCalls, keepSignedIn } from '@shared/auth/adapters/http/authApiAccount';
import { createAuthEvents } from '@shared/auth/adapters/http/authApiEvents';
import type { LogoutQuery } from '@shared/auth/adapters/http/authApiWire';
import type { SignOutReply } from '@shared/auth/core/authTypes';
import type { CreatePkcePair } from '@shared/auth/ports/pkce';
import { createSessionKeeper } from '@shared/auth/adapters/http/authApiSession';
import { createAuthApiSend } from '@shared/auth/adapters/http/authApiWire';
import type { SessionKeeper } from '@shared/auth/adapters/http/authApiSession';
import { signInReasonOf } from '@shared/auth/adapters/http/signInReason';
import type { FailureKind } from '@shared/failure';
import { HTTP_CLIENT_ERROR_STATUS, kindOfStatus } from '@shared/failure';
import type { AuthApiError } from '@shared/auth/core/authTypes';
import type { AuthFetch } from '@shared/auth/ports/authFetch';
import type { AuthSource } from '@shared/auth/ports/authSource';
import type { AuthStorage } from '@shared/auth/ports/authStorage';
import { warn } from '@shared/log';

const ALREADY_GONE: readonly FailureKind[] = ['unauthorized', 'not-found'];
const VERIFIER_KEY_SUFFIX = '-code-verifier';

type LogoutScope = NonNullable<LogoutQuery['scope']>;

export interface AuthApiConfig {
  url: string;
  storageKey: string;
}

export interface AuthApiParts {
  storage: AuthStorage;
  fetch: AuthFetch;
  createPkcePair: CreatePkcePair;
  navigate: (url: string) => void;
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

  const verifierKey = `${config.storageKey}${VERIFIER_KEY_SUFFIX}`;

  async function endSessions(scope: LogoutScope): Promise<SignOutReply> {
    const { session, error } = await keeper.current();
    if (error !== null) return { error };
    if (session === null) return { error: null };
    const outcome = await send({
      path: '/logout',
      query: { scope },
      accessToken: session.access_token,
    });
    if (!outcome.ok && !isAlreadyGone(outcome.error)) return { error: outcome.error };
    return { error: null };
  }

  return {
    async signInWithPassword({ email, password }) {
      const outcome = await send({
        path: '/token',
        query: { grant_type: 'password' },
        body: { email, password },
      });
      return keepSignedIn(keeper, outcome, signInReasonOf);
    },

    ...createAccountCalls({
      origin: config.url,
      storage: parts.storage,
      verifierKey,
      send,
      keeper,
      createPkcePair: parts.createPkcePair,
      navigate: parts.navigate,
    }),

    async signOut() {
      const reply = await endSessions('global');
      if (reply.error === null) {
        await parts.storage.removeItem(verifierKey);
        await keeper.drop();
      }
      return reply;
    },

    signOutOtherSessions: () => endSessions('others'),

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
