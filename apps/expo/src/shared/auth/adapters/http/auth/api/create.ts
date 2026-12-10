import { createAuthEvents } from '@shared/auth/adapters/http/auth/api/events';
import { createPkcePair } from '@shared/auth/adapters/http/auth/api/pkce';
import { createSessionKeeper } from '@shared/auth/adapters/http/auth/api/session';
import type { SessionKeeper } from '@shared/auth/adapters/http/auth/api/session';
import { AuthApiError } from '@shared/auth/adapters/http/auth/api/types';
import type {
  AuthApi,
  AuthChangeEvent,
  SessionReply,
  SignOutScope,
} from '@shared/auth/adapters/http/auth/api/types';
import {
  createAuthApiSend,
  queryString,
  readSession,
  readUser,
  sessionMissing,
  unreadableReply,
} from '@shared/auth/adapters/http/auth/api/wire';
import type {
  AuthApiOutcome,
  AuthApiSend,
  RefreshTokenHandling,
  SessionTransport,
} from '@shared/auth/adapters/http/auth/api/wire';
import type { AuthFetch } from '@shared/auth/adapters/http/auth/fetch';
import type { AuthStorage } from '@shared/auth/adapters/storage/authStorage';
import { kindOfStatus } from '@shared/failure';
import type { FailureKind } from '@shared/failure';
import { warn } from '@shared/log';

const CHALLENGE_METHOD = 's256';
const RECOVERY_MARK = 'PASSWORD_RECOVERY';
const VERIFIER_SUFFIX = '-code-verifier';
const ALREADY_GONE: readonly FailureKind[] = ['unauthorized', 'not-found'];
const BAD_REQUEST = 400;

export interface AuthApiConfig {
  url: string;
  storageKey: string;
  transport?: SessionTransport;
}

export interface AuthApiParts {
  storage: AuthStorage;
  fetch: AuthFetch;
  navigate: (url: string) => void;
}

function failed(error: AuthApiError): SessionReply {
  return { data: { session: null, user: null }, error };
}

function verifierMissing(): AuthApiError {
  return new AuthApiError(
    'AuthApiError',
    'the sign-in link was not started on this device',
    BAD_REQUEST,
    'pkce_code_verifier_not_found',
  );
}

function redirectQuery(redirectTo: string | undefined): Record<string, string> | undefined {
  return redirectTo === undefined ? undefined : { redirect_to: redirectTo };
}

export interface AuthApiHandle {
  auth: AuthApi;
  forgetSession: () => Promise<void>;
  isRenewing: () => boolean;
}

export function createAuthApi(config: AuthApiConfig, parts: AuthApiParts): AuthApiHandle {
  const { storage, navigate } = parts;
  const transport = config.transport ?? 'body';
  const replyHandling: RefreshTokenHandling = transport === 'cookie' ? 'drop' : 'require';
  const send: AuthApiSend = createAuthApiSend(config.url, parts.fetch, transport);
  const events = createAuthEvents();
  const keeper: SessionKeeper = createSessionKeeper({
    storage,
    key: config.storageKey,
    send,
    events,
    transport,
  });
  const verifierKey = `${config.storageKey}${VERIFIER_SUFFIX}`;

  async function startChallenge(mark?: string): Promise<Record<string, string>> {
    const { verifier, challenge } = await createPkcePair();
    await storage.setItem(verifierKey, mark === undefined ? verifier : `${verifier}/${mark}`);
    return { code_challenge: challenge, code_challenge_method: CHALLENGE_METHOD };
  }

  async function settle(outcome: AuthApiOutcome, event: AuthChangeEvent): Promise<SessionReply> {
    if (!outcome.ok) return failed(outcome.error);
    const session = readSession(outcome.json, replyHandling);
    if (session === null) return failed(unreadableReply());
    await keeper.keep(session, event);
    return { data: { session, user: session.user }, error: null };
  }

  const api: AuthApi = {
    async signInWithPassword({ email, password }) {
      const outcome = await send({
        method: 'POST',
        path: '/token',
        query: { grant_type: 'password' },
        body: { email, password },
      });
      return settle(outcome, 'SIGNED_IN');
    },

    async signUp({ email, password, options }) {
      const challenge = await startChallenge();
      const outcome = await send({
        method: 'POST',
        path: '/signup',
        query: redirectQuery(options?.emailRedirectTo),
        body: { email, password, data: {}, ...challenge },
      });
      if (!outcome.ok) return { data: { session: null, user: null }, error: outcome.error };
      const session = readSession(outcome.json, replyHandling);
      if (session !== null) {
        await keeper.keep(session, 'SIGNED_IN');
        return { data: { session, user: session.user }, error: null };
      }
      const user = readUser(outcome.json);
      if (user === null) return { data: { session: null, user: null }, error: unreadableReply() };
      return { data: { session: null, user }, error: null };
    },

    async resetPasswordForEmail(email, options) {
      const challenge = await startChallenge(RECOVERY_MARK);
      const outcome = await send({
        method: 'POST',
        path: '/recover',
        query: redirectQuery(options?.redirectTo),
        body: { email, ...challenge },
      });
      return { error: outcome.ok ? null : outcome.error };
    },

    async updateUser(attributes) {
      const { data: held, error } = await keeper.current();
      if (held.session === null) return { error: error ?? sessionMissing() };
      const outcome = await send({
        method: 'PUT',
        path: '/user',
        accessToken: held.session.access_token,
        body: attributes,
      });
      if (!outcome.ok) return { error: outcome.error };
      const user = readUser(outcome.json);
      if (user === null) return { error: unreadableReply() };
      await keeper.keep({ ...held.session, user }, 'USER_UPDATED');
      return { error: null };
    },

    async signOut(options) {
      const scope: SignOutScope = options?.scope ?? 'global';
      const { data: held, error } = await keeper.current();
      if (error !== null) return { error };
      if (held.session !== null) {
        const outcome = await send({
          method: 'POST',
          path: '/logout',
          query: { scope },
          accessToken: held.session.access_token,
        });
        if (
          !outcome.ok &&
          !ALREADY_GONE.includes(kindOfStatus(outcome.error.status ?? BAD_REQUEST))
        ) {
          return { error: outcome.error };
        }
      }
      if (scope !== 'others') {
        await storage.removeItem(verifierKey);
        await keeper.drop();
      }
      return { error: null };
    },

    async signInWithOAuth({ provider, options }) {
      const challenge = await startChallenge();
      const query = { provider, ...redirectQuery(options?.redirectTo), ...challenge };
      const url = `${config.url}/auth/v1/authorize${queryString(query)}`;
      if (options?.skipBrowserRedirect !== true) navigate(url);
      return { data: { provider, url }, error: null };
    },

    async exchangeCodeForSession(code) {
      const stored = await storage.getItem(verifierKey);
      if (stored === null) return failed(verifierMissing());
      const [verifier, mark] = stored.split('/');
      const outcome = await send({
        method: 'POST',
        path: '/token',
        query: { grant_type: 'pkce' },
        body: { auth_code: code, code_verifier: verifier },
      });
      await storage.removeItem(verifierKey);
      return settle(outcome, mark === RECOVERY_MARK ? 'PASSWORD_RECOVERY' : 'SIGNED_IN');
    },

    async verifyOtp({ type, token_hash }) {
      const outcome = await send({
        method: 'POST',
        path: '/verify',
        body: { type, token_hash },
      });
      return settle(outcome, type === 'recovery' ? 'PASSWORD_RECOVERY' : 'SIGNED_IN');
    },

    getSession: () => keeper.current(),

    onAuthStateChange(listener) {
      const { data: handle } = events.subscribe(listener);
      let live = true;
      keeper
        .current()
        .then(({ data: read, error }) => {
          if (live && error === null) events.notify(listener, 'INITIAL_SESSION', read.session);
        })
        .catch((cause: unknown) => warn('[auth] the first session read failed', cause));
      return {
        data: {
          subscription: {
            unsubscribe: () => {
              live = false;
              handle.subscription.unsubscribe();
            },
          },
        },
      };
    },
  };
  return { auth: api, forgetSession: () => keeper.forget(), isRenewing: () => keeper.isRenewing() };
}
