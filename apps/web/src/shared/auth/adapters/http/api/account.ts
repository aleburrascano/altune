import { route } from '@shared/apiClient';
import type { SessionKeeper } from '@shared/auth/adapters/http/api/session';
import type { AuthApiOutcome, AuthApiSend } from '@shared/auth/adapters/http/api/wire';
import {
  signUpReasonOf,
  transientReasonOf,
  updatePasswordReasonOf,
} from '@shared/auth/adapters/http/signInReason';
import type {
  AuthApiError,
  AuthSession,
  Credentials,
  LinkReply,
  LinkRequest,
  SignUpReply,
} from '@shared/auth/core/authTypes';
import { landingUrl } from '@shared/auth/core/landing';
import { isWeakPasswordSession, readSession } from '@shared/auth/core/session';
import { signedUpUserOf, verifierOf } from '@shared/auth/core/signUp';
import type { AuthSource } from '@shared/auth/ports/authSource';
import type { AuthStorage } from '@shared/auth/ports/authStorage';
import type { CreatePkcePair } from '@shared/auth/ports/pkce';
import { wallNow } from '@shared/timing';

const CHALLENGE_METHOD = 'S256';

export interface AccountParts {
  readonly origin: string;
  readonly storage: AuthStorage;
  readonly verifierKey: string;
  readonly send: AuthApiSend;
  readonly keeper: SessionKeeper;
  readonly createPkcePair: CreatePkcePair;
  readonly navigate: (url: string) => void;
}

type AccountCalls = Pick<
  AuthSource,
  | 'signUp'
  | 'requestPasswordReset'
  | 'updatePassword'
  | 'startOAuth'
  | 'exchangeCode'
  | 'verifyLink'
>;

type KeptSignIn<Reason> =
  | { readonly ok: true; readonly session: AuthSession; readonly weakPassword: boolean }
  | { readonly ok: false; readonly reason: Reason | 'unknown' };

export async function keepSignedIn<Reason extends string>(
  keeper: SessionKeeper,
  outcome: AuthApiOutcome,
  reasonOf: (error: AuthApiError) => Reason,
): Promise<KeptSignIn<Reason>> {
  if (!outcome.ok) return { ok: false, reason: reasonOf(outcome.error) };
  const session = readSession(outcome.json, wallNow());
  if (session === null) return { ok: false, reason: 'unknown' };
  await keeper.keep(session, 'SIGNED_IN');
  return { ok: true, session, weakPassword: isWeakPasswordSession(outcome.json) };
}

function refused<Reason extends string>(reason: Reason, error: AuthApiError) {
  return error.weakReasons.length === 0
    ? ({ ok: false, reason } as const)
    : ({ ok: false, reason, weakReasons: error.weakReasons } as const);
}

export function createAccountCalls(parts: AccountParts): AccountCalls {
  const { origin, storage, verifierKey, send, keeper } = parts;

  async function startChallenge() {
    const { verifier, challenge } = await parts.createPkcePair();
    await storage.setItem(verifierKey, verifier);
    return { code_challenge: challenge, code_challenge_method: CHALLENGE_METHOD };
  }

  function signedIn(outcome: AuthApiOutcome): Promise<LinkReply> {
    return keepSignedIn(keeper, outcome, transientReasonOf);
  }

  async function signUp({ email, password }: Credentials): Promise<SignUpReply> {
    const outcome = await send({
      path: '/signup',
      query: { redirect_to: landingUrl(origin, 'confirm') },
      body: { email, password, ...(await startChallenge()) },
    });
    if (!outcome.ok) return refused(signUpReasonOf(outcome.error), outcome.error);
    const session = readSession(outcome.json, wallNow());
    if (session !== null) {
      await keeper.keep(session, 'SIGNED_IN');
      return { ok: true, outcome: 'signed-in' };
    }
    const user = signedUpUserOf(outcome.json);
    if (user === 'awaiting-confirmation') return { ok: true, outcome: 'awaiting-confirmation' };
    return { ok: false, reason: user === 'already-registered' ? 'already_registered' : 'unknown' };
  }

  return {
    signUp,

    async requestPasswordReset(email) {
      const outcome = await send({
        path: '/recover',
        query: { redirect_to: landingUrl(origin, 'recovery') },
        body: { email, ...(await startChallenge()) },
      });
      return outcome.ok ? { ok: true } : { ok: false, reason: transientReasonOf(outcome.error) };
    },

    async updatePassword(password) {
      const { session, error } = await keeper.current();
      if (session === null) {
        return { ok: false, reason: error === null ? 'unknown' : updatePasswordReasonOf(error) };
      }
      const outcome = await send({
        path: '/user',
        accessToken: session.access_token,
        body: { password },
      });
      if (outcome.ok) return { ok: true };
      return refused(updatePasswordReasonOf(outcome.error), outcome.error);
    },

    async startOAuth(provider) {
      const query = new URLSearchParams({
        provider,
        redirect_to: landingUrl(origin, 'callback'),
        ...(await startChallenge()),
      });
      parts.navigate(`${origin}${route('/auth/v1/authorize')}?${query.toString()}`);
      return { ok: true };
    },

    async exchangeCode(code) {
      const stored = await storage.getItem(verifierKey);
      if (stored === null) return { ok: false, reason: 'unknown' };
      const outcome = await send({
        path: '/token',
        query: { grant_type: 'pkce' },
        body: { auth_code: code, code_verifier: verifierOf(stored) },
      });
      const reply = await signedIn(outcome);
      const codeStillUnspent = !reply.ok && reply.reason === 'network';
      if (!codeStillUnspent) await storage.removeItem(verifierKey);
      return reply;
    },

    async verifyLink({ type, tokenHash }: LinkRequest) {
      return signedIn(await send({ path: '/verify', body: { type, token_hash: tokenHash } }));
    },
  };
}
